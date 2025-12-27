package config

import (
  "encoding/json"
  "fmt"
  "os"
)

type ReplicaInfo struct {
  NodeID   string `json:"node_id"`
  GRPCAddr string `json:"grpc_addr"`
}

type NodeConfig struct {
  NodeID    string        `json:"node_id"`
  Role      string        `json:"role"`      // "master" or "replica"
  HTTPAddr  string        `json:"http_addr"` // master only
  GRPCAddr  string        `json:"grpc_addr"`
  Replicas  []ReplicaInfo `json:"replicas"` // master only
  StoreFile string        `json:"store_file"`
}

func Load(path string) (*NodeConfig, error) {
  b, err := os.ReadFile(path)
  if err != nil {
    return nil, fmt.Errorf("read config: %w", err)
  }
  var c NodeConfig
  if err := json.Unmarshal(b, &c); err != nil {
    return nil, fmt.Errorf("parse config: %w", err)
  }
  return &c, nil
}
