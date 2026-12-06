package fileserver

import (
	"context"
	stderr "errors"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/tcplisten"
)

const pluginName string = "fileserver"

type Configurer interface {
	// UnmarshalKey takes a single key and unmarshal it into a Struct.
	UnmarshalKey(name string, out any) error
	// Has checks if a config section exists.
	Has(name string) bool
}

type Logger interface {
	NamedLogger(name string) *slog.Logger
}

type Plugin struct {
	sync.Mutex
	config *Config

	log       *slog.Logger
	app       *fiber.App
	listeners []net.Listener
	stopped   bool
}

func (p *Plugin) Init(cfg Configurer, log Logger) error {
	const op = errors.Op("file_server_init")

	if !cfg.Has(pluginName) {
		return errors.E(op, errors.Disabled)
	}

	err := cfg.UnmarshalKey(pluginName, &p.config)
	if err != nil {
		return errors.E(op, err)
	}

	if err = p.config.Valid(); err != nil {
		return errors.E(op, err)
	}

	p.log = log.NamedLogger(pluginName)

	return nil
}

func (p *Plugin) Serve() chan error {
	errCh := make(chan error, 1)

	p.Lock()
	if p.stopped {
		p.Unlock()
		return errCh
	}
	p.app = fiber.New(fiber.Config{
		ReadBufferSize:    1 * 1024 * 1024,
		WriteBufferSize:   1 * 1024 * 1024,
		BodyLimit:         10 * 1024 * 1024,
		ReadTimeout:       time.Second * 10,
		WriteTimeout:      time.Second * 10,
		UnescapePath:      true,
		StreamRequestBody: p.config.StreamRequestBody,
	})

	if p.config.CalculateEtag {
		p.app.Use(etag.New(etag.Config{
			Weak: p.config.Weak,
		}))
	}

	for _, cfg := range p.config.Configuration {
		p.app.Use(cfg.Prefix, static.New(cfg.Root, static.Config{
			Compress:      cfg.Compress,
			ByteRange:     cfg.BytesRange,
			Browse:        false,
			CacheDuration: time.Second * time.Duration(cfg.CacheDuration),
			MaxAge:        cfg.MaxAge,
		}))
	}

	listeners, err := tcplisten.CreateListenersWithOptions(p.config.Address.Slice(), p.config.UnixSocket)
	if err != nil {
		p.Unlock()
		errCh <- err
		return errCh
	}
	p.listeners = listeners
	app := p.app
	p.Unlock()

	go p.serveListeners(app, listeners, errCh)

	return errCh
}

func (p *Plugin) serveListeners(app *fiber.App, listeners []net.Listener, errCh chan<- error) {
	p.log.Info("file server started", "address", p.config.Address)

	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)
	for _, ln := range listeners {
		wg.Go(func() {
			if errL := app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); errL != nil && !p.isStopped() && !stderr.Is(errL, net.ErrClosed) {
				errMu.Lock()
				if firstErr == nil {
					firstErr = errL
				}
				errMu.Unlock()
				_ = app.Shutdown()
				for _, l := range listeners {
					_ = l.Close()
				}
			}
		})
	}
	wg.Wait()

	if firstErr != nil {
		errCh <- firstErr
	}
}

func (p *Plugin) Stop(ctx context.Context) error {
	p.Lock()
	p.stopped = true
	app := p.app
	listeners := p.listeners
	p.listeners = nil
	p.Unlock()

	doneCh := make(chan error, 1)
	go func() {
		var errs []error
		if app != nil {
			if err := app.ShutdownWithContext(ctx); err != nil {
				errs = append(errs, err)
			}
		}
		for _, ln := range listeners {
			if err := ln.Close(); err != nil && !stderr.Is(err, net.ErrClosed) {
				errs = append(errs, err)
			}
		}
		doneCh <- stderr.Join(errs...)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-doneCh:
		return err
	}
}

func (p *Plugin) isStopped() bool {
	p.Lock()
	stopped := p.stopped
	p.Unlock()
	return stopped
}

func (p *Plugin) Name() string {
	return pluginName
}
