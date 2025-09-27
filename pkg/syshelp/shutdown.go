package syshelp

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// WaitForShutdown blocks until SIGINT or SIGTERM then calls cancel().
func WaitForShutdown(cancel context.CancelFunc) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	cancel()
}

// TimeoutCtx returns a context with timeout, using def if d<=0.
func TimeoutCtx(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 { d = 10 * time.Second }
	return context.WithTimeout(parent, d)
}
