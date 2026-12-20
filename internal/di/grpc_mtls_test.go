package di

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	cryptotls "crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"github.com/jrjohn/arcana-cloud-go/api/proto/pb"
	"github.com/jrjohn/arcana-cloud-go/internal/config"
	grpcclient "github.com/jrjohn/arcana-cloud-go/internal/grpc/client"
	"github.com/jrjohn/arcana-cloud-go/internal/grpc/interlayer"
)

// testCA is a throwaway certificate authority generated per test run; no key
// material is ever written outside t.TempDir().
type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	pem  []byte
}

func newTestCA(t *testing.T, cn string) *testCA {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: cn},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return &testCA{cert: cert, key: key, pem: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

// issue writes a leaf cert+key signed by ca into dir and returns their paths.
func (ca *testCA) issue(t *testing.T, dir, name string, usage x509.ExtKeyUsage) (certPath, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath = filepath.Join(dir, name+".crt")
	keyPath = filepath.Join(dir, name+".key")
	writeFile(t, certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	writeFile(t, keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	return certPath, keyPath
}

func (ca *testCA) write(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name+".pem")
	writeFile(t, p, ca.pem)
	return p
}

func writeFile(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// startMTLSServer starts the production inter-layer gRPC server
// (provideGRPCServer) with mTLS on, and returns its port.
func startMTLSServer(t *testing.T, cfg *config.GRPCConfig) int {
	t.Helper()
	deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC, Layer: config.LayerRepository}
	srv, err := provideGRPCServer(cfg, deploy, &config.AppConfig{Name: "mtls-test"}, nil, zap.NewNop())
	if err != nil {
		t.Fatalf("provideGRPCServer: %v", err)
	}
	pb.RegisterUserServiceServer(srv.GetServer(), pb.UnimplementedUserServiceServer{})
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.GetServer().Serve(lis) }()
	t.Cleanup(srv.GetServer().Stop)
	return lis.Addr().(*net.TCPAddr).Port
}

// call issues one RPC. Reaching the (unimplemented) handler — code
// Unimplemented — proves the TLS handshake AND the shared-secret check passed.
func call(t *testing.T, c *grpcclient.GRPCClient) codes.Code {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := c.UserServiceClient().GetUser(ctx, &pb.GetUserRequest{Id: 1})
	return status.Code(err)
}

func assertRejected(t *testing.T, got codes.Code) {
	t.Helper()
	if got != codes.Unavailable && got != codes.DeadlineExceeded {
		t.Fatalf("expected the connection to be refused (Unavailable/DeadlineExceeded), got %v", got)
	}
}

type mtlsFixture struct {
	dir                   string
	ca, otherCA           *testCA
	caFile, otherCAFile   string
	serverCert, serverKey string
	clientCert, clientKey string
	rogueCert, rogueKey   string
	port                  int
	secret                string
}

func newMTLSFixture(t *testing.T) *mtlsFixture {
	t.Helper()
	f := &mtlsFixture{dir: t.TempDir(), secret: strings.Repeat("s", 32)}
	t.Setenv(interlayer.SecretEnv, f.secret)
	f.ca = newTestCA(t, "arcana-test-ca")
	f.otherCA = newTestCA(t, "rogue-ca")
	f.caFile = f.ca.write(t, f.dir, "ca")
	f.otherCAFile = f.otherCA.write(t, f.dir, "other-ca")
	f.serverCert, f.serverKey = f.ca.issue(t, f.dir, "server", x509.ExtKeyUsageServerAuth)
	f.clientCert, f.clientKey = f.ca.issue(t, f.dir, "client", x509.ExtKeyUsageClientAuth)
	f.rogueCert, f.rogueKey = f.otherCA.issue(t, f.dir, "rogue-client", x509.ExtKeyUsageClientAuth)
	f.port = startMTLSServer(t, &config.GRPCConfig{
		MTLSEnabled: true, CertFile: f.serverCert, KeyFile: f.serverKey, CAFile: f.caFile,
	})
	return f
}

// diClient builds an inter-layer client through the production DI provider.
func (f *mtlsFixture) diClient(t *testing.T, cert, key, caFile string) *grpcclient.GRPCClient {
	t.Helper()
	cfgs := &GRPCClientConfigs{RepositoryHost: "127.0.0.1", RepositoryPort: f.port}
	deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC, Layer: config.LayerService}
	grpcCfg := &config.GRPCConfig{MTLSEnabled: true, CertFile: cert, KeyFile: key, CAFile: caFile, ServerName: "localhost"}
	c, err := provideRepositoryGRPCClient(cfgs, grpcCfg, deploy, nil, zap.NewNop())
	if err != nil {
		t.Fatalf("provideRepositoryGRPCClient: %v", err)
	}
	t.Cleanup(func() { _ = c.Client.Close() })
	return c.Client
}

func TestInterLayerMTLS_ValidClientCertConnects(t *testing.T) {
	f := newMTLSFixture(t)
	if got := call(t, f.diClient(t, f.clientCert, f.clientKey, f.caFile)); got != codes.Unimplemented {
		t.Fatalf("valid client cert: expected to reach the handler (Unimplemented), got %v", got)
	}
}

func TestInterLayerMTLS_NoClientCertRejected(t *testing.T) {
	f := newMTLSFixture(t)
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(f.ca.pem)
	dial := func(certs []cryptotls.Certificate) *grpcclient.GRPCClient {
		cfg := grpcclient.DefaultClientConfig("127.0.0.1", f.port)
		cfg.SharedSecret = f.secret
		cfg.TransportCredentials = credentials.NewTLS(&cryptotls.Config{
			RootCAs: pool, ServerName: "localhost", Certificates: certs, MinVersion: cryptotls.VersionTLS13,
		})
		c, err := grpcclient.NewGRPCClient(cfg, zap.NewNop())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	// Control: the same hand-built client WITH the client cert gets through,
	// so the rejection below is caused by the missing cert alone.
	pair, err := cryptotls.LoadX509KeyPair(f.clientCert, f.clientKey)
	if err != nil {
		t.Fatal(err)
	}
	if got := call(t, dial([]cryptotls.Certificate{pair})); got != codes.Unimplemented {
		t.Fatalf("control (with cert): expected Unimplemented, got %v", got)
	}
	assertRejected(t, call(t, dial(nil)))
}

func TestInterLayerMTLS_ClientCertFromOtherCARejected(t *testing.T) {
	f := newMTLSFixture(t)
	// Trusts the right server CA, but presents a cert signed by a rogue CA.
	assertRejected(t, call(t, f.diClient(t, f.rogueCert, f.rogueKey, f.caFile)))
}

func TestInterLayerMTLS_UntrustedServerRejectedByClient(t *testing.T) {
	f := newMTLSFixture(t)
	// Valid client cert, but the client only trusts the rogue CA, so the
	// server's certificate must fail verification on the client side.
	assertRejected(t, call(t, f.diClient(t, f.clientCert, f.clientKey, f.otherCAFile)))
}

func TestInterLayerMTLS_SharedSecretStillEnforced(t *testing.T) {
	f := newMTLSFixture(t)
	// Server now expects a different secret: mTLS alone must not be enough.
	t.Setenv(interlayer.SecretEnv, strings.Repeat("z", 32))
	f2port := startMTLSServer(t, &config.GRPCConfig{
		MTLSEnabled: true, CertFile: f.serverCert, KeyFile: f.serverKey, CAFile: f.caFile,
	})
	cfgs := &GRPCClientConfigs{RepositoryHost: "127.0.0.1", RepositoryPort: f2port}
	t.Setenv(interlayer.SecretEnv, f.secret)
	deploy := &config.DeploymentConfig{Protocol: config.ProtocolGRPC, Layer: config.LayerService}
	grpcCfg := &config.GRPCConfig{MTLSEnabled: true, CertFile: f.clientCert, KeyFile: f.clientKey, CAFile: f.caFile, ServerName: "localhost"}
	rc, err := provideRepositoryGRPCClient(cfgs, grpcCfg, deploy, nil, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rc.Client.Close() })
	if got := call(t, rc.Client); got != codes.Unauthenticated {
		t.Fatalf("valid cert + wrong secret: expected Unauthenticated, got %v", got)
	}
}

func TestInterLayerMTLS_DisabledByDefaultKeepsPlaintext(t *testing.T) {
	cfg := grpcclient.DefaultClientConfig("127.0.0.1", 1)
	if err := attachMTLS(cfg, &config.GRPCConfig{}); err != nil || cfg.TransportCredentials != nil {
		t.Fatalf("mTLS off must leave the client untouched: creds=%v err=%v", cfg.TransportCredentials, err)
	}
	if err := attachMTLS(cfg, &config.GRPCConfig{MTLSEnabled: true, CertFile: "/nonexistent"}); err == nil {
		t.Fatal("mTLS on with missing cert files must fail startup, not fall back to plaintext")
	}
}
