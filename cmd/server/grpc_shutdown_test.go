package main

import (
	"context"
	"net"
	"testing"
	"time"

	pb "github.com/tomkqwe/metrics/internal/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type blockingMetricsServer struct {
	pb.UnimplementedMetricsServer
	entered chan struct{}
}

func (s *blockingMetricsServer) UpdateMetrics(ctx context.Context, _ *pb.UpdateMetricsRequest) (*pb.UpdateMetricsResponse, error) {
	close(s.entered)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestStopGRPCCancelsActiveRPC(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	handler := &blockingMetricsServer{entered: make(chan struct{})}
	pb.RegisterMetricsServer(s, handler)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	conn, err := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := pb.NewMetricsClient(conn).UpdateMetrics(ctx, &pb.UpdateMetricsRequest{})
		result <- err
	}()
	select {
	case <-handler.entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	begin := time.Now()
	const grace = 40 * time.Millisecond
	stopGRPC(s, grace)
	if elapsed := time.Since(begin); elapsed < grace || ctx.Err() != nil {
		t.Fatalf("shutdown took %s", elapsed)
	}
	if err := <-result; err == nil {
		t.Fatal("expected interrupted RPC")
	}
}
