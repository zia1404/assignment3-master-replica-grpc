package replication

import (
  "context"
  "log"
  "net"

  "google.golang.org/grpc"

  pb "main/proto/replicationpb"
)

type PutApplier interface {
  ApplyReplicaPut(key string, valueJSON []byte) error
}

type Server struct {
  pb.UnimplementedReplicationServiceServer
  applier PutApplier
}

func NewServer(applier PutApplier) *Server {
  return &Server{applier: applier}
}

func (s *Server) ReplicatePut(ctx context.Context, req *pb.ReplicatePutRequest) (*pb.ReplicatePutResponse, error) {
  key := req.GetKey()
  val := req.GetValueJson() // ✅ matches proto

  if err := s.applier.ApplyReplicaPut(key, val); err != nil {
    return &pb.ReplicatePutResponse{
      Ok:    false,
      Error: err.Error(),
    }, nil
  }

  return &pb.ReplicatePutResponse{Ok: true}, nil
}

func RunGRPCServer(listenAddr string, applier PutApplier) error {
  lis, err := net.Listen("tcp", listenAddr)
  if err != nil {
    return err
  }

  grpcServer := grpc.NewServer()
  pb.RegisterReplicationServiceServer(grpcServer, NewServer(applier))

  log.Printf("gRPC replication server listening on %s", listenAddr)
  return grpcServer.Serve(lis)
}
