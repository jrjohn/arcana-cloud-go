package manager

import (
	"context"
	"fmt"
	"maps"
	"runtime/debug"
	"sync"
	"time"

	"go.uber.org/zap"

	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

const (
	eventQueueSize = 100
	allEvents      = "*"
)

// Publish delivers an application event to every running plugin that listens
// to it. It never blocks the caller: each plugin has its own bounded queue and
// an event that does not fit is dropped with a log entry.
func (m *Manager) Publish(eventType string, payload map[string]any) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, managed := range m.plugins {
		if managed.sub != nil {
			// Each plugin gets its own map so one cannot modify another's.
			managed.sub.offer(pluginapi.Event{Type: eventType, Payload: maps.Clone(payload)})
		}
	}
}

// subscription delivers events to one plugin, in order, on one goroutine.
type subscription struct {
	key      string
	listener pluginapi.EventListenerPlugin
	types    map[string]struct{}
	timeout  time.Duration
	logger   *zap.Logger

	mu     sync.Mutex
	closed bool
	queue  chan pluginapi.Event

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

// newSubscription returns nil when the plugin does not listen to events.
func newSubscription(managed *ManagedPlugin, timeout time.Duration, logger *zap.Logger) *subscription {
	listener, ok := managed.Plugin.(pluginapi.EventListenerPlugin)
	if !ok {
		return nil
	}
	types := make(map[string]struct{})
	for _, t := range listener.Events() {
		types[t] = struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &subscription{
		key: managed.Info.Key, listener: listener, types: types, timeout: timeout, logger: logger,
		queue: make(chan pluginapi.Event, eventQueueSize),
		ctx:   ctx, cancel: cancel, done: make(chan struct{}),
	}
}

func (s *subscription) offer(event pluginapi.Event) {
	_, exact := s.types[event.Type]
	_, all := s.types[allEvents]
	if !exact && !all {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.queue <- event:
	default:
		s.logger.Error("plugin event queue full, event dropped", zap.String("key", s.key), zap.String("event", event.Type))
	}
}

func (s *subscription) run() {
	defer close(s.done)
	for event := range s.queue {
		if err := s.deliver(event); err != nil {
			s.logger.Error("plugin event handler failed",
				zap.String("key", s.key), zap.String("event", event.Type), zap.Error(err))
		}
	}
}

func (s *subscription) deliver(event pluginapi.Event) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	ctx, cancel := context.WithTimeout(s.ctx, s.timeout)
	defer cancel()
	return s.listener.HandleEvent(ctx, event)
}

// close stops accepting events and waits for the queued ones to be handled.
func (s *subscription) close(ctx context.Context, timeout time.Duration) {
	s.mu.Lock()
	s.closed = true
	close(s.queue)
	s.mu.Unlock()

	defer s.cancel()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-s.done:
	case <-ctx.Done():
		s.logger.Error("plugin did not finish its queued events in time", zap.String("key", s.key))
	}
}
