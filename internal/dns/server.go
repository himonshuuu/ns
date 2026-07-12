package dns

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/miekg/dns"
)

type ServerSet struct {
	UDP *dns.Server
	TCP *dns.Server
}

func StartServers(addr string, handler dns.Handler) *ServerSet {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", handler.ServeDNS)

	udp := &dns.Server{
		Addr:         addr,
		Net:          "udp",
		Handler:      mux,
		UDPSize:      4096,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	tcp := &dns.Server{
		Addr:         addr,
		Net:          "tcp",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", addr, "proto", "udp")
		if err := udp.ListenAndServe(); err != nil {
			slog.Error("udp server error", "error", err)
		}
	}()
	go func() {
		slog.Info("listening", "addr", addr, "proto", "tcp")
		if err := tcp.ListenAndServe(); err != nil {
			slog.Error("tcp server error", "error", err)
		}
	}()

	return &ServerSet{UDP: udp, TCP: tcp}
}

func WaitForShutdown(ss *ServerSet) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	s := <-sig
	slog.Info("shutting down", "signal", s)

	if ss.UDP != nil {
		ss.UDP.Shutdown()
	}
	if ss.TCP != nil {
		ss.TCP.Shutdown()
	}
}
