package interlayer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestLoadSecret(t *testing.T) {
	t.Setenv(SecretEnv, "")
	if _, err := LoadSecret(); !errors.Is(err, ErrSecretMissing) {
		t.Fatalf("unset secret: got %v", err)
	}
	t.Setenv(SecretEnv, strings.Repeat("a", 31))
	if _, err := LoadSecret(); !errors.Is(err, ErrSecretMissing) {
		t.Fatalf("short secret: got %v", err)
	}
	good := strings.Repeat("a", 32)
	t.Setenv(SecretEnv, good)
	if s, err := LoadSecret(); err != nil || s != good {
		t.Fatalf("valid secret: %q %v", s, err)
	}
}

func ok(context.Context, any) (any, error) { return "ok", nil }

func TestUnaryServerInterceptor(t *testing.T) {
	secret := strings.Repeat("k", 40)
	ic := UnaryServerInterceptor(secret)
	cases := []struct {
		name string
		md   metadata.MD
		want codes.Code
	}{
		{"none", nil, codes.Unauthenticated},
		{"wrong", metadata.Pairs(MetadataKey, "nope"), codes.Unauthenticated},
		{"duplicate", metadata.Pairs(MetadataKey, secret, MetadataKey, secret), codes.Unauthenticated},
		{"right", metadata.Pairs(MetadataKey, secret), codes.OK},
	}
	for _, c := range cases {
		ctx := context.Background()
		if c.md != nil {
			ctx = metadata.NewIncomingContext(ctx, c.md)
		}
		_, err := ic(ctx, nil, &grpc.UnaryServerInfo{}, ok)
		if status.Code(err) != c.want {
			t.Errorf("%s: got %v want %v", c.name, status.Code(err), c.want)
		}
	}
}

type fakeStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (f fakeStream) Context() context.Context { return f.ctx }

func TestStreamServerInterceptor(t *testing.T) {
	secret := strings.Repeat("k", 40)
	ic := StreamServerInterceptor(secret)
	h := func(any, grpc.ServerStream) error { return nil }
	if err := ic(nil, fakeStream{ctx: context.Background()}, &grpc.StreamServerInfo{}, h); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("missing: %v", err)
	}
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataKey, secret))
	if err := ic(nil, fakeStream{ctx: ctx}, &grpc.StreamServerInfo{}, h); err != nil {
		t.Fatalf("valid: %v", err)
	}
}

func TestClientInterceptorsAttachSecret(t *testing.T) {
	secret := strings.Repeat("k", 40)
	check := func(ctx context.Context) {
		md, _ := metadata.FromOutgoingContext(ctx)
		if v := md.Get(MetadataKey); len(v) != 1 || v[0] != secret {
			t.Fatalf("metadata = %v", v)
		}
	}
	err := UnaryClientInterceptor(secret)(context.Background(), "/m", nil, nil, nil,
		func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
			check(ctx)
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	_, err = StreamClientInterceptor(secret)(context.Background(), &grpc.StreamDesc{}, nil, "/m",
		func(ctx context.Context, _ *grpc.StreamDesc, _ *grpc.ClientConn, _ string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
			check(ctx)
			return nil, nil
		})
	if err != nil {
		t.Fatal(err)
	}
}
