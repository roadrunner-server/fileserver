package fileserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/roadrunner-server/tcplisten"
)

type serveConfigurer struct {
	cfg *Config
}

func (c *serveConfigurer) Has(name string) bool { return name == pluginName }

func (c *serveConfigurer) UnmarshalKey(_ string, out any) error {
	dst, ok := out.(**Config)
	if !ok {
		return errors.New("unexpected destination")
	}
	*dst = c.cfg
	return nil
}

type serveLogger struct{}

func (serveLogger) NamedLogger(string) *slog.Logger { return slog.New(slog.DiscardHandler) }

type errAcceptListener struct {
	err    error
	closed bool
}

func (l *errAcceptListener) Accept() (net.Conn, error) { return nil, l.err }
func (l *errAcceptListener) Close() error              { l.closed = true; return nil }
func (l *errAcceptListener) Addr() net.Addr            { return &net.TCPAddr{} }

type errCloseListener struct {
	net.Listener
	err error
}

func (l errCloseListener) Close() error { return l.err }

func newStaticFileserverPlugin(t *testing.T, addrs ...string) *Plugin {
	t.Helper()
	t.Chdir(t.TempDir())
	p := &Plugin{}
	err := p.Init(&serveConfigurer{
		cfg: &Config{
			Address:       tcplisten.NewAddresses(addrs...),
			Configuration: []*Cfg{{Prefix: "/", Root: "."}},
		},
	}, serveLogger{})
	if err != nil {
		t.Fatalf("Init() = %v", err)
	}
	return p
}

func TestMultiAddressImmediateStop(t *testing.T) {
	p := newStaticFileserverPlugin(t, "127.0.0.1:0", "127.0.0.1:0")

	errCh := p.Serve()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := p.Stop(ctx); err != nil {
		t.Fatalf("Stop() = %v", err)
	}

	select {
	case serveErr := <-errCh:
		t.Fatalf("unexpected Serve error: %v", serveErr)
	default:
	}
}

func TestServeAfterStopReturnsImmediately(t *testing.T) {
	p := newStaticFileserverPlugin(t, "127.0.0.1:0")

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := p.Stop(ctx); err != nil {
		t.Fatalf("Stop() = %v", err)
	}

	errCh := p.Serve()
	select {
	case serveErr := <-errCh:
		t.Fatalf("unexpected Serve error: %v", serveErr)
	default:
	}

	p.Lock()
	listeners := p.listeners
	p.Unlock()
	if len(listeners) != 0 {
		t.Fatalf("expected no listeners, got %d", len(listeners))
	}
}

func TestServeListenerErrorClosesSiblings(t *testing.T) {
	realLn, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = realLn.Close() })

	failErr := errors.New("accept failure")
	failLn := &errAcceptListener{err: failErr}
	p := &Plugin{
		log:    slog.New(slog.DiscardHandler),
		config: &Config{},
	}
	errCh := make(chan error, 1)

	p.serveListeners(fiber.New(), []net.Listener{failLn, realLn}, errCh)

	select {
	case gotErr := <-errCh:
		if !errors.Is(gotErr, failErr) {
			t.Fatalf("expected %v, got %v", failErr, gotErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("expected Serve error from serveListeners")
	}

	if !failLn.closed {
		t.Fatal("expected failed listener to be closed")
	}
	if _, acceptErr := realLn.Accept(); acceptErr == nil {
		t.Fatal("expected sibling listener to be closed")
	}
}

func TestStopReturnsListenerCloseError(t *testing.T) {
	p := &Plugin{
		log:       slog.New(slog.DiscardHandler),
		listeners: []net.Listener{errCloseListener{err: errors.New("close boom")}},
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := p.Stop(ctx)
	if err == nil || !strings.Contains(err.Error(), "close boom") {
		t.Fatalf("expected close boom error, got %v", err)
	}
}
