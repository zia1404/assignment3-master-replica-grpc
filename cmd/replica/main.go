package main

import (
  "flag"
  "log"

  "main/internal/config"
  "main/internal/replication"
  "main/internal/store"
)

func main() {
  cfgPath := flag.String("config", "config/replica1.json", "path to config json")
  flag.Parse()

  cfg, err := config.Load(*cfgPath)
  if err != nil {
    log.Fatalf("load config: %v", err)
  }
  if cfg.Role != "replica" {
    log.Fatalf("config role must be replica")
  }

  st, err := store.New(cfg.StoreFile)
  if err != nil {
    log.Fatalf("init store: %v", err)
  }

  if err := replication.RunGRPCServer(cfg.GRPCAddr, st); err != nil {
    log.Fatalf("grpc server error: %v", err)
  }
}
