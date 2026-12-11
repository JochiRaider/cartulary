package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/JochiRaider/cartulary/internal/app/operator"
)

func main() {
	// A reader that closes standard output or standard error must not end an
	// operation that is changing state. With SIGPIPE ignored, such a write
	// returns an error to its caller instead.
	signal.Ignore(syscall.SIGPIPE)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(operator.RunOperatorCLIContext(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
