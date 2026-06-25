package main

import (
	"context"
	"fmt"
)

// Context values — use typed keys to avoid collisions
type contextKey string

const (
	userIDKey  contextKey = "userID"
	requestKey contextKey = "requestID"
)

func withUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

func userIDFromCtx(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func handleRequest(ctx context.Context) {
	userID, ok := userIDFromCtx(ctx)
	if !ok {
		fmt.Println("no user ID in context")
		return
	}
	fmt.Printf("handling request for user %d\n", userID)
}

// Context values should be:
// - Request-scoped (not for optional parameters)
// - Process metadata: auth tokens, request IDs, trace IDs
// NOT for passing business logic dependencies

func middleware(ctx context.Context, next func(context.Context)) {
	// Add request ID
	ctx = context.WithValue(ctx, requestKey, "req-12345")
	next(ctx)
}

func main() {
	ctx := context.Background()
	ctx = withUserID(ctx, 42)

	handleRequest(ctx)

	middleware(ctx, func(ctx context.Context) {
		reqID := ctx.Value(requestKey)
		fmt.Println("request ID:", reqID)
		handleRequest(ctx)
	})
}
