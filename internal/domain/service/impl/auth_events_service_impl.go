package impl

import (
	"context"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/request"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
)

// eventingAuthService adds application events to an AuthService.
type eventingAuthService struct {
	service.AuthService
	events service.EventPublisher
}

// NewEventingAuthService wraps an AuthService so that successful registrations
// and logins are published as events.
func NewEventingAuthService(auth service.AuthService, events service.EventPublisher) service.AuthService {
	return &eventingAuthService{AuthService: auth, events: events}
}

func (s *eventingAuthService) Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error) {
	resp, err := s.AuthService.Register(ctx, req)
	return s.announce(service.EventUserRegistered, resp, err)
}

func (s *eventingAuthService) Login(ctx context.Context, req *request.LoginRequest) (*response.AuthResponse, error) {
	resp, err := s.AuthService.Login(ctx, req)
	return s.announce(service.EventUserLoggedIn, resp, err)
}

func (s *eventingAuthService) announce(event string, resp *response.AuthResponse, err error) (*response.AuthResponse, error) {
	if err == nil {
		s.events.Publish(event, map[string]any{"user_id": resp.User.ID, "username": resp.User.Username})
	}
	return resp, err
}
