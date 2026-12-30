package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// runAgentProxy serves HTTP CONNECT to one address and refuses the rest. It
// is the only way out of the network suite E containers run in.
func runAgentProxy(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("cbench agent-proxy", flag.ContinueOnError)
	fs.SetOutput(stderr)
	listen := fs.String("listen", ":3128", "address to listen on")
	allow := fs.String("allow", "", "the one host:port to let through")
	if fs.Parse(args) != nil {
		return 2
	}
	if *allow == "" {
		fmt.Fprintln(stderr, "agent-proxy: --allow is required")
		return 2
	}
	srv := &http.Server{Addr: *listen, Handler: connectOnly(*allow), ReadHeaderTimeout: 10 * time.Second}
	return exitOn(srv.ListenAndServe(), stderr)
}

func connectOnly(allow string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != allow {
			http.Error(w, "refused by the benchmark's proxy", http.StatusForbidden)
			return
		}
		up, err := net.DialTimeout("tcp", allow, 15*time.Second)
		if err != nil {
			http.Error(w, "upstream unreachable", http.StatusBadGateway)
			return
		}
		defer up.Close()
		down, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer down.Close()
		if _, err := io.WriteString(down, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		done := make(chan struct{}, 2)
		go func() { io.Copy(up, buf); done <- struct{}{} }()
		go func() { io.Copy(down, up); done <- struct{}{} }()
		<-done
	})
}
