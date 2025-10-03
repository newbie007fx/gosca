package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// Router represents the minimal capabilities handlers rely on, keeping the underlying router swappable.
type Router interface {
	http.Handler
	Method(method, pattern string, handler http.Handler)
	Get(pattern string, handler http.HandlerFunc)
	Use(middlewares ...func(http.Handler) http.Handler)
	Route(pattern string, fn func(Router))
	Param(r *http.Request, name string) string
}

// Server abstracts the lifecycle of an HTTP server.
type Server interface {
	Serve(ctx context.Context, addr string, register func(Router) error) error
}

// ChiServerOption customises the chi-backed server implementation.
type ChiServerOption func(*chiServer)

// WithMiddlewares adds global middlewares to the chi router.
func WithMiddlewares(middlewares ...func(http.Handler) http.Handler) ChiServerOption {
	return func(s *chiServer) {
		s.middlewares = append(s.middlewares, middlewares...)
	}
}

// WithHTTPServer applies custom configuration to the underlying http.Server instance.
func WithHTTPServer(fn func(*http.Server)) ChiServerOption {
	return func(s *chiServer) {
		s.serverConfigurator = append(s.serverConfigurator, fn)
	}
}

// WithShutdownGracePeriod sets the graceful shutdown timeout when the context is cancelled.
func WithShutdownGracePeriod(d time.Duration) ChiServerOption {
	return func(s *chiServer) {
		s.shutdownGracePeriod = d
	}
}

// NewChiServer creates a chi-based HTTP Server that satisfies the Server interface.
func NewChiServer(opts ...ChiServerOption) Server {
	srv := &chiServer{
		shutdownGracePeriod: 5 * time.Second,
	}

	for _, opt := range opts {
		opt(srv)
	}

	return srv
}

type chiServer struct {
	middlewares         []func(http.Handler) http.Handler
	serverConfigurator  []func(*http.Server)
	shutdownGracePeriod time.Duration
}

func (s *chiServer) Serve(ctx context.Context, addr string, register func(Router) error) error {
	mux := chi.NewRouter()

	if len(s.middlewares) > 0 {
		mux.Use(s.middlewares...)
	}

	router := &chiAdapter{mux: mux}

	if err := register(router); err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	for _, cfg := range s.serverConfigurator {
		cfg(httpServer)
	}

	errCh := make(chan error, 1)

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownGracePeriod)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
			return err
		}

		return nil
	case err, ok := <-errCh:
		if !ok {
			return nil
		}
		return err
	}
}

type chiAdapter struct {
	mux *chi.Mux
}

func (c *chiAdapter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mux.ServeHTTP(w, r)
}

func (c *chiAdapter) Method(method, pattern string, handler http.Handler) {
	c.mux.Method(method, pattern, handler)
}

func (c *chiAdapter) Get(pattern string, handler http.HandlerFunc) {
	c.mux.Get(pattern, handler)
}

func (c *chiAdapter) Route(pattern string, fn func(Router)) {
	c.mux.Route(pattern, func(r chi.Router) {
		fn(&chiRouteAdapter{router: r})
	})
}

func (c *chiAdapter) Use(middlewares ...func(http.Handler) http.Handler) {
	c.mux.Use(middlewares...)
}

func (c *chiAdapter) Param(r *http.Request, name string) string {
	return chi.URLParam(r, name)
}

type chiRouteAdapter struct {
	router chi.Router
}

func (c *chiRouteAdapter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.router.(http.Handler).ServeHTTP(w, r)
}

func (c *chiRouteAdapter) Method(method, pattern string, handler http.Handler) {
	c.router.Method(method, pattern, handler)
}

func (c *chiRouteAdapter) Get(pattern string, handler http.HandlerFunc) {
	c.router.Get(pattern, handler)
}

func (c *chiRouteAdapter) Route(pattern string, fn func(Router)) {
	c.router.Route(pattern, func(r chi.Router) {
		fn(&chiRouteAdapter{router: r})
	})
}

func (c *chiRouteAdapter) Use(middlewares ...func(http.Handler) http.Handler) {
	c.router.Use(middlewares...)
}

func (c *chiRouteAdapter) Param(r *http.Request, name string) string {
	return chi.URLParam(r, name)
}

var _ Router = (*chiAdapter)(nil)
var _ Router = (*chiRouteAdapter)(nil)
