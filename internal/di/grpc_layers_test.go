package di

import (
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/grpc/interlayer"
)

// Both layers register arcana.cloud.UserService; grpc-go exits the process on a duplicate, so
// every layer must register it at most once, and a single process must still offer it.
func TestGRPCServices_PerLayer(t *testing.T) {
	t.Setenv(interlayer.SecretEnv, strings.Repeat("x", 32))
	const users, auth = "arcana.cloud.UserService", "arcana.cloud.AuthService"
	cases := map[config.DeploymentLayer][]string{
		config.LayerAll:        {users, auth},
		config.LayerService:    {users, auth},
		config.LayerRepository: {users},
		config.LayerController: {},
	}
	for layer, want := range cases {
		t.Run("layer="+string(layer), func(t *testing.T) {
			deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC, Layer: layer}
			server, err := provideGRPCServer(&config.GRPCConfig{}, deploy, &config.AppConfig{}, nil, zap.NewNop())
			if err != nil {
				t.Fatal(err)
			}
			registerRepositoryLayerGRPCServices(server, RepositoryLayerGRPCServices{Logger: zap.NewNop()}, deploy)
			registerServiceLayerGRPCServices(server, ServiceLayerGRPCServices{Logger: zap.NewNop()}, deploy)

			got := server.GetServer().GetServiceInfo()
			for _, name := range want {
				if _, ok := got[name]; !ok {
					t.Errorf("%s is not offered", name)
				}
			}
			if len(want) == 0 && len(got) != 0 {
				t.Errorf("unexpected services: %v", got)
			}
		})
	}
}
