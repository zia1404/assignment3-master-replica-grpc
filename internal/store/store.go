package store

import (
  "encoding/json"
  "fmt"
  "io"
  "os"
  "sync"
)

type Store struct {
  data map[string]json.RawMessage
  mu   sync.RWMutex
  file string
}

func New(filename string) (*Store, error) {
  s := &Store{
    data: make(map[string]json.RawMessage),
    file: filename,
  }
  if err := s.load(); err != nil {
    return nil, err
  }
  return s, nil
}

func (s *Store) load() error {
  s.mu.Lock()
  defer s.mu.Unlock()

  if _, err := os.Stat(s.file); os.IsNotExist(err) {
    return nil
  }

  f, err := os.Open(s.file)
  if err != nil {
    return fmt.Errorf("open store file: %w", err)
  }
  defer f.Close()

  b, err := io.ReadAll(f)
  if err != nil {
    return fmt.Errorf("read store file: %w", err)
  }
  if len(b) == 0 {
    return nil
  }

  if err := json.Unmarshal(b, &s.data); err != nil {
    return fmt.Errorf("unmarshal store data: %w", err)
  }
  return nil
}

func (s *Store) saveLocked() error {
  b, err := json.MarshalIndent(s.data, "", "  ")
  if err != nil {
    return fmt.Errorf("marshal store data: %w", err)
  }
  if err := os.WriteFile(s.file, b, 0644); err != nil {
    return fmt.Errorf("write store file: %w", err)
  }
  return nil
}

func (s *Store) Put(key string, value json.RawMessage) error {
  s.mu.Lock()
  defer s.mu.Unlock()

  s.data[key] = value
  return s.saveLocked()
}

func (s *Store) Get(key string) (json.RawMessage, bool) {
  s.mu.RLock()
  defer s.mu.RUnlock()

  v, ok := s.data[key]
  return v, ok
}

func (s *Store) ApplyReplicaPut(key string, valueJSON []byte) error {
  return s.Put(key, json.RawMessage(valueJSON))
}
