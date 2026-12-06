//go:build linux || darwin || freebsd

package fileserver

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMultiAddressServeAndImmediateStop(t *testing.T) {
	t.Chdir(t.TempDir())
	const content = "multi fileserver ok\n"
	if err := os.WriteFile("hello.txt", []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	dir, err := os.MkdirTemp("/tmp", "rr-fs-multi-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	addr4 := freeTCPAddr(t, "tcp4", "127.0.0.1:0")
	sockPath := filepath.Join(dir, "files.sock")
	addrs := []string{addr4, "unix://" + sockPath}

	var addr6 string
	if ln6, err6 := new(net.ListenConfig).Listen(t.Context(), "tcp6", "[::1]:0"); err6 == nil {
		addr6 = ln6.Addr().String()
		_ = ln6.Close()
		addrs = append(addrs, addr6)
	}

	var addrYAML string
	for _, a := range addrs {
		addrYAML += fmt.Sprintf("    - %q\n", a)
	}

	errCh := serveFileserver(t, fmt.Sprintf(`version: "3"
fileserver:
  address:
%s  unix_socket: {mode: "0660"}
  serve: [{prefix: /, root: .}]
`, addrYAML))

	checkHTTP := func(client *http.Client, url string) {
		t.Helper()
		for range 50 {
			req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
			if reqErr != nil {
				t.Fatal(reqErr)
			}
			resp, doErr := client.Do(req)
			if doErr == nil {
				body, readErr := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if readErr == nil && resp.StatusCode == http.StatusOK && string(body) == content {
					return
				}
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("%s did not serve expected content", url)
	}

	checkHTTP(&http.Client{Timeout: 2 * time.Second}, "http://"+addr4+"/hello.txt")
	if addr6 != "" {
		checkHTTP(&http.Client{Timeout: 2 * time.Second}, "http://"+addr6+"/hello.txt")
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", sockPath)
		},
	}
	t.Cleanup(transport.CloseIdleConnections)
	checkHTTP(&http.Client{Transport: transport, Timeout: 2 * time.Second}, "http://localhost/hello.txt")

	select {
	case serveErr := <-errCh:
		t.Fatalf("unexpected Serve error: %v", serveErr)
	default:
	}
}

func TestMultiAddressImmediateStop(t *testing.T) {
	t.Chdir(t.TempDir())
	p := &Plugin{}
	err := p.Init(fileConfig(t, fmt.Sprintf(`version: "3"
fileserver:
  address:
    - %q
    - %q
  serve: [{prefix: /, root: .}]
`, freeTCPAddr(t, "tcp4", "127.0.0.1:0"), freeTCPAddr(t, "tcp4", "127.0.0.1:0"))), testLogger{})
	if err != nil {
		t.Fatal(err)
	}

	errCh := p.Serve()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err = p.Stop(ctx); err != nil {
		t.Fatalf("Stop() = %v", err)
	}

	select {
	case serveErr := <-errCh:
		t.Fatalf("unexpected Serve error: %v", serveErr)
	default:
	}
}

func freeTCPAddr(t *testing.T, network, address string) string {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), network, address)
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}
