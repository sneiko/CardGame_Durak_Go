package rest

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	gameRest "durak-server/internal/modules/game/infrastructure/rest"
	"durak-server/pkg/eventbus"
)

func BuildAndRun(ctx context.Context, eb *eventbus.InMemory) error {
	mux := chi.NewRouter()
	mux.Use(middleware.RequestID)
	mux.Use(middleware.RealIP)
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)

	mux.Route("/rooms", func(r chi.Router) { gameRest.BuildRoutes(r, eb) })

	server := http.Server{Handler: mux}

	go func() {
		<-ctx.Done()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Failed shutdown http server", "err", err)
		}
	}()

	return server.ListenAndServe()
}
