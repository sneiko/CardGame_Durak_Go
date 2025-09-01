package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"durak-server/internal/infrastructure/graph"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	//cfg := config.MustParse()

	gqlServer := graph.BuildServer(ctx)
	gqlServer.ListenAndServe()

	return nil
}
