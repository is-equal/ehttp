package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/hook"
	"go.uber.org/zap"
)

// RecoverOption changes the behavior of Recover.
type RecoverOption func(*recoverConfig)

type recoverConfig struct {
	logValue bool
}

// RecoverWithValue logs the panic value too, as the field "panic". Use it in
// development only: a panic value can hold a secret or user data, for example
// a password in an error message, and the log keeps it.
func RecoverWithValue() RecoverOption {
	return func(cfg *recoverConfig) { cfg.logValue = true }
}

// Recover turns a panic into a 500 response. The log gets the type of the
// panic value (the field "panic_type") and the stack, never the value: the
// value can hold a secret or user data. RecoverWithValue adds the value. The
// client never gets the value.
//
// Before the 500, it removes the headers that describe the body of the failed
// handler: Content-Type, Content-Length, Content-Encoding, ETag and
// Last-Modified. The 500 goes through the error handler of the server
// (ehttp.WithErrorHandler). Without a handler, or when the handler sends
// nothing or panics, the answer is a 500 with the JSON body
// {"code":500,"message":"Internal Server Error"}. If a header was already
// sent, the response cannot be fixed: it aborts the connection with
// http.ErrAbortHandler.
func Recover(opts ...RecoverOption) ehttp.MiddlewareHandlerFunc {
	var cfg recoverConfig

	for _, apply := range opts {
		apply(&cfg)
	}

	return func(next ehttp.Handler) ehttp.HandlerFunc {
		return func(res *ehttp.ResponseWriter, req *ehttp.Request) {
			defer func() {
				r := recover()
				if r == nil {
					return
				}

				if r == http.ErrAbortHandler { //nolint:errorlint // recover() value; net/http compares it by identity
					panic(r)
				}

				req.Logger().Error("panic recovered", cfg.panicFields(r)...)

				if res.HeadersSent() {
					res.Flush() // what was already written reaches the client; a sized body stays complete

					panic(http.ErrAbortHandler)
				}

				removeStaleHeaders(res)

				if cfg.sendErrorBody(res, req) {
					return
				}

				sendJSON500(res)
			}()

			next.ServeHTTP(res, req)
		}
	}
}

// sendErrorBody runs the error handler of the server for the 500. A panic in
// the error handler is logged like the first one and gives false, so Recover
// sends its own body and the panic never reaches net/http. As in Recover, a
// panic with http.ErrAbortHandler goes on, and a panic after a header was sent
// aborts the connection.
func (cfg recoverConfig) sendErrorBody(res *ehttp.ResponseWriter, req *ehttp.Request) bool {
	defer func() {
		r := recover()
		if r == nil {
			return
		}

		if r == http.ErrAbortHandler { //nolint:errorlint // recover() value; net/http compares it by identity
			panic(r)
		}

		req.Logger().Error("panic recovered in the error handler", cfg.panicFields(r)...)

		if res.HeadersSent() {
			res.Flush()

			panic(http.ErrAbortHandler)
		}
	}()

	return hook.SendErrorBody(res, ehttp.StatusInternalServerError)
}

// sendJSON500 sends the JSON body of Recover with the status 500. An error
// handler that failed can have set another status or the headers of its own
// body, so it sets the status and removes those headers again.
func sendJSON500(res *ehttp.ResponseWriter) {
	removeStaleHeaders(res)
	res.Status(ehttp.StatusInternalServerError)
	res.JSON(map[string]interface{}{
		"code":    http.StatusInternalServerError,
		"message": http.StatusText(ehttp.StatusInternalServerError),
	})
}

// panicFields returns the log fields of a recovered panic value r.
func (cfg recoverConfig) panicFields(r any) []zap.Field {
	fields := []zap.Field{zap.String("panic_type", fmt.Sprintf("%T", r))}

	if cfg.logValue {
		fields = append(fields, zap.Any("panic", r))
	}

	return append(fields, zap.ByteString("stack", debug.Stack()))
}
