package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/hook"
	"go.uber.org/zap"
)

// Recover turns a panic into a 500 response. The panic value goes to the log,
// never to the client.
//
// Before the 500, it removes the headers that describe the body of the failed
// handler: Content-Type, Content-Length, Content-Encoding, ETag and
// Last-Modified. The 500 goes through the error handler of the server
// (ehttp.WithErrorHandler). Without a handler, or when the handler sends
// nothing or panics, the answer is a 500 with the JSON body
// {"code":500,"message":"Internal Server Error"}. If a header was already
// sent, the response cannot be fixed: it aborts the connection with
// http.ErrAbortHandler.
func Recover() ehttp.MiddlewareHandlerFunc {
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

				req.Logger().Error("panic recovered", panicFields(r)...)

				if res.HeadersSent() {
					res.Flush() // what was already written reaches the client; a sized body stays complete

					panic(http.ErrAbortHandler)
				}

				removeStaleHeaders(res)

				if sendErrorBody(res, req) {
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
func sendErrorBody(res *ehttp.ResponseWriter, req *ehttp.Request) bool {
	defer func() {
		r := recover()
		if r == nil {
			return
		}

		if r == http.ErrAbortHandler { //nolint:errorlint // recover() value; net/http compares it by identity
			panic(r)
		}

		req.Logger().Error("panic recovered in the error handler", panicFields(r)...)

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
func panicFields(r any) []zap.Field {
	return []zap.Field{zap.Any("panic", r), zap.ByteString("stack", debug.Stack())}
}
