package fileserver

import (
	"strings"
	"testing"

	"github.com/roadrunner-server/tcplisten"
)

func TestConfigUnixSocketInvalid(t *testing.T) {
	for _, tc := range []struct {
		name      string
		addresses []string
		options   *tcplisten.UnixSocketOptions
		wantErr   string
	}{
		{name: "empty address", options: &tcplisten.UnixSocketOptions{}, wantErr: "empty address"},
		{name: "TCP options", addresses: []string{"127.0.0.1:0"}, options: &tcplisten.UnixSocketOptions{}, wantErr: "fileserver.unix_socket"},
		{name: "TCP scheme", addresses: []string{"tcp://127.0.0.1:0"}, options: &tcplisten.UnixSocketOptions{Mode: "0600"}, wantErr: "fileserver.unix_socket"},
		{name: "empty UNIX path", addresses: []string{"unix://"}, options: &tcplisten.UnixSocketOptions{}, wantErr: "fileserver.unix_socket"},
		{name: "invalid mode", addresses: []string{"unix://test.sock"}, options: &tcplisten.UnixSocketOptions{Mode: "600"}, wantErr: "fileserver.unix_socket"},
		{name: "duplicate addresses", addresses: []string{"127.0.0.1:10101", "tcp://127.0.0.1:10101"}, wantErr: "duplicate listen address"},
		{name: "mixed tcp and unix valid", addresses: []string{"127.0.0.1:0", "unix://test.sock"}, options: &tcplisten.UnixSocketOptions{Mode: "0660"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{
				Address:       tcplisten.NewAddresses(tc.addresses...),
				UnixSocket:    tc.options,
				Configuration: []*Cfg{{Prefix: "/"}},
			}
			err := cfg.Valid()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected %q, got %v", tc.wantErr, err)
			}
		})
	}
}
