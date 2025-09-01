package graph

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vektah/gqlparser/v2/ast"

	"durak-server/internal/infrastructure/graph/mw"
	"durak-server/internal/infrastructure/graph/schema"
)

func graphqlHandler() http.HandlerFunc {
	resolver := Resolver{}
	h := handler.New(schema.NewExecutableSchema(schema.Config{Resolvers: &resolver}))

	h.AddTransport(transport.Options{})
	h.AddTransport(transport.GET{})
	h.AddTransport(transport.POST{})

	h.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	h.Use(extension.Introspection{})
	h.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}

func playgroundHandler() http.HandlerFunc {
	h := playground.Handler("GraphQL", "/query")

	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}

func BuildServer(ctx context.Context) *http.Server {
	r := chi.NewMux()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Group(func(r chi.Router) {
		r.Use(mw.Auth)
		r.Post("/auth", schema.Auth())
	})
	r.Post("/query", graphqlHandler())
	r.Get("/", playgroundHandler())

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		<-ctx.Done()
		slog.Info("Shutting down server")
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Error shutting down server gracefully", "err", err)
		}
	}()

	return server
}
