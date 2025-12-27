package main

import (
  "flag"
  "log"
  "net/http"

  "main/internal/config"
  "main/internal/httpapi"
  "main/internal/replication"
  "main/internal/store"
)

func main() {
  cfgPath := flag.String("config", "config/master.json", "path to config json")
  flag.Parse()

  cfg, err := config.Load(*cfgPath)
  if err != nil {
    log.Fatalf("load config: %v", err)
  }
  if cfg.Role != "master" {
    log.Fatalf("config role must be master")
  }

  st, err := store.New(cfg.StoreFile)
  if err != nil {
    log.Fatalf("init store: %v", err)
  }

  // ساخت کلاینت‌های replica
  var reps []*replication.Client
  for _, r := range cfg.Replicas {
    c, err := replication.NewClient(r.GRPCAddr)
    if err != nil {
      log.Fatalf("connect replica %s (%s): %v", r.NodeID, r.GRPCAddr, err)
    }
    reps = append(reps, c)
  }
  defer func() {
    for _, c := range reps {
      _ = c.Close()
    }
  }()

  api := httpapi.NewMasterAPI(st, reps)
  handler := httpapi.Router(api)

  log.Printf("Master HTTP listening on %s", cfg.HTTPAddr)
  if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
    log.Fatalf("http server error: %v", err)
  }
}
