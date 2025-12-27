package replication

import (
  "context"
  "time"

  "google.golang.org/grpc"
  "google.golang.org/grpc/credentials/insecure"

  pb "main/proto/replicationpb"
)

type Client struct {
  conn   *grpc.ClientConn
  client pb.ReplicationServiceClient
  addr   string
}

func NewClient(addr string) (*Client, error) {
  conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
  if err != nil {
    return nil, err
  }

  return &Client{
    conn:   conn,
    client: pb.NewReplicationServiceClient(conn),
    addr:   addr,
  }, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) ReplicatePut(key string, valueJSON []byte) (bool, error) {
  ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
  defer cancel()

  resp, err := c.client.ReplicatePut(ctx, &pb.ReplicatePutRequest{
    Key:       key,
    ValueJson: valueJSON, // ✅ matches proto: value_json -> ValueJson
  })
  if err != nil {
    return false, err
  }

  return resp.GetOk(), nil
}
