package httpapi

import (
  "encoding/json"
  "io"
  "log"
  "net/http"

  "github.com/gorilla/mux"

  "main/internal/replication"
  "main/internal/store"
)

type PutRequest struct {
  Key   string          `json:"key"`
  Value json.RawMessage `json:"value"`
}

type MasterAPI struct {
  st       *store.Store
  replicas []*replication.Client
}

func NewMasterAPI(st *store.Store, replicas []*replication.Client) *MasterAPI {
  return &MasterAPI{st: st, replicas: replicas}
}

func (m *MasterAPI) PutHandler(w http.ResponseWriter, r *http.Request) {
  if r.Header.Get("Content-Type") != "application/json" {
    http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
    return
  }

  body, err := io.ReadAll(r.Body)
  if err != nil {
    http.Error(w, "Failed to read request body", http.StatusBadRequest)
    return
  }
  defer r.Body.Close()

  var req PutRequest
  if err := json.Unmarshal(body, &req); err != nil {
    http.Error(w, "Invalid JSON format", http.StatusBadRequest)
    return
  }
  if req.Key == "" {
    http.Error(w, "Key is required", http.StatusBadRequest)
    return
  }

  // 1) اول روی خود Master ذخیره کن
  if err := m.st.Put(req.Key, req.Value); err != nil {
    log.Printf("master store error: %v", err)
    http.Error(w, "Internal server error", http.StatusInternalServerError)
    return
  }

  // 2) بعد روی Replicaها replicate کن (best-effort ساده)
  for _, rc := range m.replicas {
    ok, err := rc.ReplicatePut(req.Key, []byte(req.Value))
    if err != nil || !ok {
      log.Printf("replication failed to %v: ok=%v err=%v", rc, ok, err)
      // فعلاً طبق فاز ساده: خطا را لاگ می‌کنیم ولی PUT را fail نمی‌کنیم
    }
  }

  w.WriteHeader(http.StatusOK)
}

func (m *MasterAPI) GetHandler(w http.ResponseWriter, r *http.Request) {
  key := mux.Vars(r)["key"]

  value, ok := m.st.Get(key)
  if !ok {
    w.WriteHeader(http.StatusNotFound)
    return
  }

  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(http.StatusOK)
  w.Write(value)
}

func Router(api *MasterAPI) http.Handler {
  r := mux.NewRouter()
  r.HandleFunc("/objects", api.PutHandler).Methods("PUT")
  r.HandleFunc("/objects/{key}", api.GetHandler).Methods("GET")
  return r
}
