package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/himonshuuu/ns/internal/config"
	"github.com/himonshuuu/ns/internal/dns"
	"github.com/himonshuuu/ns/internal/storage"
)

func main() {
	cfgPath := flag.String("config", "ns.json", "config file path")
	zonesPath := flag.String("zones", "zones.json", "zone records file path")
	flag.Parse()

	cfg := config.Load(*cfgPath)

	logLevel := slog.LevelInfo
	if cfg.Verbose {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if *zonesPath != "" {
		err := dns.LoadZones(db, *zonesPath)
		if err != nil && !os.IsNotExist(err) {
			slog.Warn("could not load zones", "path", *zonesPath, "error", err)
		}
	}

	handler := dns.NewHandler(db, cfg.Verbose)

	ss := dns.StartServers(cfg.ListenAddr, handler)
	dns.WaitForShutdown(ss)
}
