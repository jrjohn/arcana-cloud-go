package service

// Application events published by the services.
const (
	EventUserRegistered = "user.registered"
	EventUserLoggedIn   = "user.logged_in"
)

// EventPublisher announces that something happened. Publish must not block or
// fail the operation that is being announced.
type EventPublisher interface {
	Publish(eventType string, payload map[string]any)
}
