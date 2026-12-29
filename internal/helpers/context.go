package helpers

import (
	"context"
	"time"
)

func Context() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return ctx
}
