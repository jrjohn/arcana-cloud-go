package impl

import (
	"context"
	"slices"
	"testing"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/request"
)

type recordingPublisher struct{ events []string }

func (p *recordingPublisher) Publish(eventType string, payload map[string]any) {
	p.events = append(p.events, eventType+" "+payload["username"].(string))
}

func TestEventingAuthService_PublishesOnlySuccess(t *testing.T) {
	auth, _, _ := setupAuthService(t)
	pub := &recordingPublisher{}
	svc := NewEventingAuthService(auth, pub)
	ctx := context.Background()

	register := &request.RegisterRequest{Username: "ada", Email: "ada@example.com", Password: "password123"}
	if _, err := svc.Register(ctx, register); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(ctx, register); err == nil {
		t.Fatal("second registration accepted")
	}
	if _, err := svc.Login(ctx, &request.LoginRequest{UsernameOrEmail: "ada", Password: "password123"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, &request.LoginRequest{UsernameOrEmail: "ada", Password: "wrong"}); err == nil {
		t.Fatal("wrong password accepted")
	}

	want := []string{service.EventUserRegistered + " ada", service.EventUserLoggedIn + " ada"}
	if !slices.Equal(pub.events, want) {
		t.Errorf("events %v, want %v", pub.events, want)
	}
}
