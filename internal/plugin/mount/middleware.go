package mount

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	pluginapi "github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

type chainKey struct{}

// chainState tracks one request on its way through the plugin middleware.
type chainState struct {
	c      *gin.Context
	inCore bool // the core handlers are running: a panic is theirs, not a plugin's
	served bool // the core handlers were reached
}

type middlewareEntry struct {
	key      string
	priority int
	handler  http.Handler
	pos      int
}

// prepareMiddleware builds the plugin's middleware once; its next handler finds
// the current request through the request context.
func (m *Mounter) prepareMiddleware(key string, p pluginapi.MiddlewarePlugin) (*middlewareEntry, error) {
	wrap := p.Middleware()
	if wrap == nil {
		return nil, errors.New("Middleware() returned nil")
	}
	entry := &middlewareEntry{key: key, priority: p.Priority()}
	entry.handler = wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		st, ok := r.Context().Value(chainKey{}).(*chainState)
		if !ok {
			// recovered by runMiddleware, which names the plugin in the log
			panic("middleware passed on a request without its original context")
		}
		m.runFrom(entry.pos+1, st, w, r)
	}))
	if entry.handler == nil {
		return nil, errors.New("middleware returned a nil handler")
	}
	return entry, nil
}

func (m *Mounter) insert(entry *middlewareEntry) {
	m.chain = append(m.chain, entry)
	slices.SortFunc(m.chain, func(a, b *middlewareEntry) int {
		return cmp.Or(cmp.Compare(a.priority, b.priority), cmp.Compare(a.key, b.key))
	})
	for i, e := range m.chain {
		e.pos = i
	}
}

// Middleware runs the plugin middleware chain in front of the core handlers.
// Core authentication runs after it, so a plugin can reject a request or answer
// it itself, but skipping next never reaches a protected handler.
func (m *Mounter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(m.chain) == 0 {
			return
		}
		st := &chainState{c: c}
		m.runFrom(0, st, c.Writer, c.Request.WithContext(context.WithValue(c.Request.Context(), chainKey{}, st)))
		if !st.served {
			c.Abort()
		}
	}
}

func (m *Mounter) runFrom(i int, st *chainState, w http.ResponseWriter, r *http.Request) {
	for ; i < len(m.chain); i++ {
		if m.active(m.chain[i].key) {
			m.runMiddleware(m.chain[i], st, w, r)
			return
		}
	}
	st.serveCore(w, r)
}

// runMiddleware answers 500 when the plugin panics. It does not carry on
// without the plugin: the middleware may be the check that rejects the request.
func (m *Mounter) runMiddleware(entry *middlewareEntry, st *chainState, w http.ResponseWriter, r *http.Request) {
	defer func() {
		if st.inCore {
			return // not the plugin's panic: leave it to the server's Recovery
		}
		if p := recover(); p != nil {
			m.logPanic(st.c, entry.key, p)
		}
	}()
	entry.handler.ServeHTTP(w, r)
}

// serveCore continues with the server's own handlers, using the request and
// response writer the plugins passed on.
func (st *chainState) serveCore(w http.ResponseWriter, r *http.Request) {
	if st.served {
		return
	}
	st.served = true

	c := st.c
	origWriter, origRequest := c.Writer, c.Request
	if w != http.ResponseWriter(origWriter) {
		c.Writer = &responseWriter{ResponseWriter: origWriter, w: w}
	}
	c.Request = r

	// Also after a panic, so that the server's Recovery answers the client directly.
	// inCore stays set then: the panic is not the plugin's.
	defer func() { c.Writer, c.Request = origWriter, origRequest }()
	st.inCore = true
	c.Next()
	st.inCore = false
}

// responseWriter sends what Gin handlers write through a plugin's writer.
type responseWriter struct {
	gin.ResponseWriter
	w http.ResponseWriter
}

func (rw *responseWriter) Header() http.Header               { return rw.w.Header() }
func (rw *responseWriter) WriteHeader(code int)              { rw.w.WriteHeader(code) }
func (rw *responseWriter) Write(b []byte) (int, error)       { return rw.w.Write(b) }
func (rw *responseWriter) WriteString(s string) (int, error) { return rw.w.Write([]byte(s)) }
