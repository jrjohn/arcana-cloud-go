// Package interlayer implements shared-secret authentication for gRPC calls
// between deployment layers (controller -> service -> repository).
//
// The wire contract is shared with the other arcana-cloud-* implementations:
// the secret comes from GRPC_SHARED_SECRET (>= 32 chars, no default) and is
// sent in the "x-internal-auth" metadata key. The server compares SHA-256
// digests of both values in constant time.
package interlayer

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	// SecretEnv is the environment variable holding the shared secret.
	SecretEnv = "GRPC_SHARED_SECRET"
	// MetadataKey is the gRPC metadata key carrying the secret.
	MetadataKey = "x-internal-auth"
	// MinSecretLength is the minimum accepted secret length.
	MinSecretLength = 32
)

// ErrSecretMissing is returned when the secret is unset or too short.
var ErrSecretMissing = errors.New(SecretEnv + " must be set to at least 32 characters")

// ValidateSecret checks that a secret is acceptable.
func ValidateSecret(secret string) error {
	if len(secret) < MinSecretLength {
		return fmt.Errorf("%w (got %d)", ErrSecretMissing, len(secret))
	}
	return nil
}

// LoadSecret reads and validates the secret from the environment.
func LoadSecret() (string, error) {
	secret := os.Getenv(SecretEnv)
	if err := ValidateSecret(secret); err != nil {
		return "", err
	}
	return secret, nil
}

// verifier compares presented credentials with the expected secret.
type verifier struct {
	digest [sha256.Size]byte
	ok     bool
}

func newVerifier(secret string) *verifier {
	if ValidateSecret(secret) != nil {
		// No usable secret: every call is rejected.
		return &verifier{}
	}
	return &verifier{digest: sha256.Sum256([]byte(secret)), ok: true}
}

func (v *verifier) check(ctx context.Context) error {
	if !v.ok {
		return status.Error(codes.Unauthenticated, "inter-layer authentication not configured")
	}
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get(MetadataKey)
	if len(values) != 1 {
		return status.Error(codes.Unauthenticated, "missing inter-layer credentials")
	}
	got := sha256.Sum256([]byte(values[0]))
	if subtle.ConstantTimeCompare(got[:], v.digest[:]) != 1 {
		return status.Error(codes.Unauthenticated, "invalid inter-layer credentials")
	}
	return nil
}

// UnaryServerInterceptor rejects unary calls lacking the shared secret.
func UnaryServerInterceptor(secret string) grpc.UnaryServerInterceptor {
	v := newVerifier(secret)
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if err := v.check(ctx); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// StreamServerInterceptor rejects streaming calls lacking the shared secret.
func StreamServerInterceptor(secret string) grpc.StreamServerInterceptor {
	v := newVerifier(secret)
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := v.check(ss.Context()); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}

// UnaryClientInterceptor attaches the shared secret to outgoing unary calls.
func UnaryClientInterceptor(secret string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		return invoker(metadata.AppendToOutgoingContext(ctx, MetadataKey, secret), method, req, reply, cc, opts...)
	}
}

// StreamClientInterceptor attaches the shared secret to outgoing streaming calls.
func StreamClientInterceptor(secret string) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		return streamer(metadata.AppendToOutgoingContext(ctx, MetadataKey, secret), desc, cc, method, opts...)
	}
}
