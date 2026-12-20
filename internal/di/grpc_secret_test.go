package di

import (
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/grpc/interlayer"
)

func TestProvideGRPCServer_RefusesWithoutSecret(t *testing.T) {
	deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC}
	for _, v := range []string{"", strings.Repeat("x", 31)} {
		t.Setenv(interlayer.SecretEnv, v)
		if _, err := provideGRPCServer(&config.GRPCConfig{}, deploy, &config.AppConfig{}, nil, zap.NewNop()); !errors.Is(err, interlayer.ErrSecretMissing) {
			t.Fatalf("secret len %d: expected startup refusal, got %v", len(v), err)
		}
	}
	t.Setenv(interlayer.SecretEnv, strings.Repeat("x", 32))
	if _, err := provideGRPCServer(&config.GRPCConfig{}, deploy, &config.AppConfig{}, nil, zap.NewNop()); err != nil {
		t.Fatalf("valid secret: %v", err)
	}
}

func TestInterLayerClients_RefuseWithoutSecret(t *testing.T) {
	t.Setenv(interlayer.SecretEnv, "")
	cfgs := &GRPCClientConfigs{RepositoryHost: "localhost", RepositoryPort: 1, ServiceHost: "localhost", ServicePort: 2}
	deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC, Layer: config.LayerController}
	if _, err := provideRepositoryGRPCClient(cfgs, &config.GRPCConfig{}, deploy, nil, zap.NewNop()); !errors.Is(err, interlayer.ErrSecretMissing) {
		t.Fatalf("repository client: %v", err)
	}
	if _, err := provideServiceGRPCClient(cfgs, &config.GRPCConfig{}, deploy, nil, zap.NewNop()); !errors.Is(err, interlayer.ErrSecretMissing) {
		t.Fatalf("service client: %v", err)
	}
}
