package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/Josu04/lazaro/internal/cli"
)

func main() {
	// Ctrl+C cancels the context so the temporary container is still removed.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Execute(ctx)
	stop()
	os.Exit(code)
}
