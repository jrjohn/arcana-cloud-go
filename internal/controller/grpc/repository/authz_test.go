package repository

import (
	"context"
	"net"
	"strings"
	"sync/atomic"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/jrjohn/arcana-cloud-go/api/proto/pb"
	"github.com/jrjohn/arcana-cloud-go/internal/config"
	grpcctrl "github.com/jrjohn/arcana-cloud-go/internal/controller/grpc"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	grpcclient "github.com/jrjohn/arcana-cloud-go/internal/grpc/client"
	"github.com/jrjohn/arcana-cloud-go/internal/grpc/interlayer"
)

var testSecret = strings.Repeat("s", 40)

// startAuthzServer runs the real gRPC server (with its interceptors) over bufconn
// and returns a dialer plus counters of repository mutations reaching the DB layer.
func startAuthzServer(t *testing.T, secret string) (func(extra ...grpc.DialOption) pb.UserServiceClient, *int32) {
	t.Helper()
	var mutations int32
	repo := &mockUserRepository{
		updateFn: func(ctx context.Context, u *entity.User) error { atomic.AddInt32(&mutations, 1); return nil },
		deleteFn: func(ctx context.Context, id uint) error { atomic.AddInt32(&mutations, 1); return nil },
	}
	srv, err := grpcctrl.NewServer(&config.GRPCConfig{SharedSecret: secret}, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	pb.RegisterUserServiceServer(srv.GetServer(), NewUserServiceServer(repo, zap.NewNop()))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.GetServer().Serve(lis) }()
	t.Cleanup(srv.GetServer().Stop)

	dial := func(extra ...grpc.DialOption) pb.UserServiceClient {
		opts := append([]grpc.DialOption{
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		}, extra...)
		conn, err := grpc.NewClient("passthrough:///bufnet", opts...)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return pb.NewUserServiceClient(conn)
	}
	return dial, &mutations
}

func callMutations(c pb.UserServiceClient) []error {
	ctx := context.Background()
	email := "x@example.com"
	_, errU := c.UpdateUser(ctx, &pb.UpdateUserRequest{Id: 1, Email: &email})
	_, errD := c.DeleteUser(ctx, &pb.DeleteUserRequest{Id: 1})
	return []error{errU, errD}
}

func TestInterLayerAuth_RejectsMissingCredentials(t *testing.T) {
	dial, mutations := startAuthzServer(t, testSecret)
	for _, err := range callMutations(dial()) {
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("expected Unauthenticated, got %v", err)
		}
	}
	if *mutations != 0 {
		t.Fatalf("repository was mutated %d times without credentials", *mutations)
	}
}

func TestInterLayerAuth_RejectsWrongSecret(t *testing.T) {
	dial, mutations := startAuthzServer(t, testSecret)
	c := dial(grpc.WithUnaryInterceptor(interlayer.UnaryClientInterceptor(strings.Repeat("w", 40))))
	for _, err := range callMutations(c) {
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("expected Unauthenticated, got %v", err)
		}
	}
	if *mutations != 0 {
		t.Fatal("repository mutated with wrong secret")
	}
}

func TestInterLayerAuth_AcceptsCorrectSecret(t *testing.T) {
	dial, mutations := startAuthzServer(t, testSecret)
	c := dial(grpc.WithUnaryInterceptor(interlayer.UnaryClientInterceptor(testSecret)))
	for _, err := range callMutations(c) {
		if err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	}
	if *mutations != 2 {
		t.Fatalf("expected 2 mutations, got %d", *mutations)
	}
}

func TestInterLayerAuth_UnconfiguredServerRejectsAll(t *testing.T) {
	dial, mutations := startAuthzServer(t, "")
	c := dial(grpc.WithUnaryInterceptor(interlayer.UnaryClientInterceptor(testSecret)))
	for _, err := range callMutations(c) {
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("expected Unauthenticated, got %v", err)
		}
	}
	if *mutations != 0 {
		t.Fatal("repository mutated on server without secret")
	}
}

func TestInterLayerAuth_ProductionClientAttachesSecret(t *testing.T) {
	// The client used between layers must carry the secret on its own.
	var mutations int32
	repo := &mockUserRepository{
		deleteFn: func(ctx context.Context, id uint) error { atomic.AddInt32(&mutations, 1); return nil },
	}
	srv, err := grpcctrl.NewServer(&config.GRPCConfig{SharedSecret: testSecret}, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	pb.RegisterUserServiceServer(srv.GetServer(), NewUserServiceServer(repo, zap.NewNop()))
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.GetServer().Serve(lis) }()
	t.Cleanup(srv.GetServer().Stop)

	cfg := grpcclient.DefaultClientConfig("127.0.0.1", lis.Addr().(*net.TCPAddr).Port)
	cfg.SharedSecret = testSecret
	client, err := grpcclient.NewGRPCClient(cfg, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if _, err := client.UserServiceClient().DeleteUser(context.Background(), &pb.DeleteUserRequest{Id: 1}); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if mutations != 1 {
		t.Fatalf("expected 1 mutation, got %d", mutations)
	}
}
