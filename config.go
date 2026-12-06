package fileserver

import (
	"fmt"

	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/tcplisten"
)

type Config struct {
	// Address to serve
	Address    tcplisten.Addresses          `mapstructure:"address"`
	UnixSocket *tcplisten.UnixSocketOptions `mapstructure:"unix_socket"`
	// CalculateEtag can be true/false and used to calculate etag for the static
	CalculateEtag bool `mapstructure:"calculate_etag"`
	// Weak etag `W/`
	Weak bool `mapstructure:"weak"`
	// per-root configuration
	Configuration []*Cfg `mapstructure:"serve"`
	// StreamRequestBody ...
	StreamRequestBody bool `mapstructure:"stream_request_body"`
}

type Cfg struct {
	// Prefix HTTP
	Prefix string `mapstructure:"prefix"`

	// Dir contains name of directory to control access to.
	// Default - "."
	Root string `mapstructure:"root"`

	BytesRange    bool `mapstructure:"bytes_range"`
	Compress      bool `mapstructure:"compress"`
	CacheDuration int  `mapstructure:"cache_duration"`
	MaxAge        int  `mapstructure:"max_age"`
}

func (c *Config) Valid() error {
	const op = errors.Op("static_validation")
	if c.Address.IsEmpty() {
		return errors.E(op, errors.Str("empty address"))
	}

	if err := tcplisten.ValidateAddresses(c.Address.Slice()); err != nil {
		return errors.E(op, err)
	}

	if err := c.UnixSocket.ValidateAddresses(c.Address.Slice()); err != nil {
		return errors.E(op, fmt.Errorf("fileserver.unix_socket: %w", err))
	}

	if len(c.Configuration) == 0 {
		return errors.E(op, errors.Str("no configuration to serve"))
	}

	for _, cfg := range c.Configuration {
		if cfg.Prefix == "" {
			return errors.E(op, errors.Str("empty prefix"))
		}

		if cfg.Prefix[0] != '/' {
			return errors.E(op, errors.Str("prefix must begin with a forward slash"))
		}

		if cfg.Root == "" {
			cfg.Root = "."
		}

		if cfg.CacheDuration == 0 {
			cfg.CacheDuration = 10
		}
	}

	return nil
}
