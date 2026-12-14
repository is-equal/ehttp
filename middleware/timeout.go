package middleware

import (
	"context"
	"errors"
	"time"

	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/hook"
)

// Timeout sets a deadline on the request context. It is cooperative: the
// handler runs in the same goroutine and must respect the context. If the
// deadline passed and no header was sent, it sends 503 through the error
// handler of the server (ehttp.WithErrorHandler). Before the 503, it removes
// the headers that describe the body of the handler: Content-Type,
// Content-Length, Content-Encoding, ETag and Last-Modified. It sets no
// Cache-Control: a 503 is not heuristically cacheable (RFC 9110 §15.6.4), so
// without an explicit lifetime, a cache does not store it; use ErrorCache for
// the error cache policy.
func Timeout(timeout time.Duration) ehttp.MiddlewareHandlerFunc {
	if timeout <= 0 {
		hook.BootPanic("Timeout", "duration "+timeout.String(), "a deadline of zero or less is already past, so each request would get 503 (context.WithTimeout)",
			"pass a positive duration, for example Timeout(30 * time.Second), or remove the middleware for no limit")
	}

	return func(next ehttp.Handler) ehttp.HandlerFunc {
		return func(res *ehttp.ResponseWriter, req *ehttp.Request) {
			orig := req.Request
			ctx, cancel := context.WithTimeout(req.Context(), timeout)

			// WithContext changes the request in place: restore it for the outer middleware.
			defer func() {
				cancel()

				req.Request = orig
			}()

			next.ServeHTTP(res, req.WithContext(ctx))

			// The error handler gets the request with its own context, not the expired one.
			req.Request = orig

			if errors.Is(ctx.Err(), context.DeadlineExceeded) && !res.HeadersSent() {
				removeStaleHeaders(res)
				res.SendErrorStatus(ehttp.StatusServiceUnavailable)
			}
		}
	}
}
