package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyLetsOneAddressThrough(t *testing.T) {
	up, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer up.Close()
	go func() {
		for {
			c, err := up.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(c, c); c.Close() }()
		}
	}()
	proxy := httptest.NewServer(connectOnly(up.Addr().String()))
	defer proxy.Close()

	connect := func(target string) (int, net.Conn, *bufio.Reader) {
		c, err := net.Dial("tcp", proxy.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target)
		r := bufio.NewReader(c)
		res, err := http.ReadResponse(r, &http.Request{Method: http.MethodConnect})
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, c, r
	}
	code, c, r := connect(up.Addr().String())
	defer c.Close()
	if code != http.StatusOK {
		t.Fatalf("allowed address: %d", code)
	}
	fmt.Fprintln(c, "ping")
	if got, _ := r.ReadString('\n'); got != "ping\n" {
		t.Errorf("tunnel returned %q", got)
	}
	code, c2, _ := connect("127.0.0.1:1")
	defer c2.Close()
	if code != http.StatusForbidden {
		t.Errorf("other address: %d, want 403", code)
	}
	res, err := http.Get(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("plain request: %d, want 403", res.StatusCode)
	}
}
