package grpc

import (
	"context"
	"log/slog"
	"sync"
	"time"

	grpclib "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AEEFUnaryInterceptor returns a gRPC unary server interceptor that
// performs AEEF-specific governance checks on every RPC:
//   - Logs agent identity from x-aeef-agent-id metadata
//   - Enforces per-method rate limiting
func AEEFUnaryInterceptor() grpclib.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpclib.UnaryServerInfo,
		handler grpclib.UnaryHandler,
	) (interface{}, error) {
		// Extract AEEF agent metadata
		md, _ := metadata.FromIncomingContext(ctx)
		if agentID := md.Get("x-aeef-agent-id"); len(agentID) > 0 {
			slog.Info("agent rpc", "agent", agentID[0], "method", info.FullMethod)
		}

		// Enforce rate limiting
		if err := rateLimit(ctx, info.FullMethod); err != nil {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(ctx, req)
	}
}

// --------------------------------------------------------------------------
// Rate Limiter (token-bucket per method)
// --------------------------------------------------------------------------

var (
	rateLimitMu sync.Mutex
	buckets     = make(map[string]*tokenBucket)
)

const (
	defaultRate     = 100 // requests per window
	defaultWindowMs = 1000
)

type tokenBucket struct {
	tokens     int
	maxTokens  int
	lastRefill time.Time
	windowMs   int64
}

// rateLimit checks whether the given method has exceeded its rate limit.
// Returns an error if the request should be rejected.
func rateLimit(_ context.Context, method string) error {
	rateLimitMu.Lock()
	defer rateLimitMu.Unlock()

	bucket, exists := buckets[method]
	if !exists {
		bucket = &tokenBucket{
			tokens:     defaultRate,
			maxTokens:  defaultRate,
			lastRefill: time.Now(),
			windowMs:   defaultWindowMs,
		}
		buckets[method] = bucket
	}

	// Refill tokens if the window has elapsed
	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill).Milliseconds()
	if elapsed >= bucket.windowMs {
		bucket.tokens = bucket.maxTokens
		bucket.lastRefill = now
	}

	if bucket.tokens <= 0 {
		return status.Error(codes.ResourceExhausted, "rate limit exceeded")
	}

	bucket.tokens--
	return nil
}
