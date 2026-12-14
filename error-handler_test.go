package ehttp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/is-equal/ehttp/internal/ehttptest"
)

// aProblem is an error handler that answers with an RFC 9457 problem
// details document.
func aProblem(res *ResponseWriter, req *Request, status int) {
	res.Set(HeaderContentType, "application/problem+json")
	res.JSON(map[string]any{"status": status, "title": http.StatusText(status), "instance": req.Path()})
}

// aProblemStatus decodes the "status" member of a problem details body, or
// returns 0 when the body is not one.
func aProblemStatus(rec *httptest.ResponseRecorder) int {
	var p struct {
		Status int `json:"status"`
	}

	if rec.Header().Get(HeaderContentType) != "application/problem+json" || json.Unmarshal(rec.Body.Bytes(), &p) != nil {
		return 0
	}

	return p.Status
}

func aErrorServer(options ...serverOption) *Server {
	s := NewServer(options...)
	s.GET("/files/:name", aText("file"))
	s.GET("/x", aText("x"))

	return s
}

func TestErrorHandlerWritesTheRouterErrorAnswers(t *testing.T) {
	t.Parallel()

	s := aErrorServer(WithErrorHandler(aProblem))

	for _, tt := range []struct {
		name, method, target, basis string
		status                      int
	}{
		{"404 for an unknown path", "GET", "/nope", "RFC 9110 §15.5.5", 404},
		{"405 for a known path", "POST", "/x", "RFC 9110 §15.5.6", 405},
		{"400 for a NUL in a param", "GET", "/files/a%00b", "RFC 9110 §15.5.1", 400},
		{"403 for a dot-dot param", "GET", "/files/%2e%2e", "RFC 9110 §15.5.4", 403},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := aDo(s, tt.method, tt.target)

			ehttptest.Eq(t, tt.basis, rec.Code, tt.status)
			ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", aProblemStatus(rec), tt.status)
		})
	}
}

func TestErrorHandlerKeepsAllowOnThe405(t *testing.T) {
	t.Parallel()

	rec := aDo(aErrorServer(WithErrorHandler(aProblem)), "DELETE", "/x")

	ehttptest.Eq(t, "RFC 9110 §15.5.6", rec.Code, 405)
	ehttptest.Eq(t, "RFC 9110 §15.5.6 (405 MUST carry Allow)", aAllow(rec), "GET,HEAD,OPTIONS")
}

func TestErrorAnswersHaveNoBodyWithoutErrorHandler(t *testing.T) {
	t.Parallel()

	s := aErrorServer()

	for _, target := range []string{"/nope", "/files/%2e%2e"} {
		rec := aDo(s, "GET", target)

		ehttptest.Eq(t, "default: a status with no body", rec.Body.Len(), 0)
	}

	rec := aDo(s, "POST", "/x")
	ehttptest.Eq(t, "RFC 9110 §15.5.6", rec.Code, 405)
	ehttptest.Eq(t, "default: a status with no body", rec.Body.Len(), 0)
}

// A middleware of the application sends its own error answers through the
// same handler, so every error answer of the server has one form.
func TestSendErrorStatusRunsTheErrorHandler(t *testing.T) {
	t.Parallel()

	deny := func(Handler) HandlerFunc {
		return func(res *ResponseWriter, _ *Request) { res.SendErrorStatus(StatusUnauthorized) }
	}

	s := NewServer(WithErrorHandler(aProblem))
	s.GET("/x", aText("x"), deny)

	rec := aDo(s, "GET", "/x")

	ehttptest.Eq(t, "RFC 9110 §15.5.2", rec.Code, 401)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", aProblemStatus(rec), 401)
}

func TestErrorHandlerThatSendsNothingKeepsTheStatus(t *testing.T) {
	t.Parallel()

	silent := func(*ResponseWriter, *Request, int) {}

	rec := aDo(aErrorServer(WithErrorHandler(silent)), "GET", "/nope")

	ehttptest.Eq(t, "RFC 9110 §15.5.5", rec.Code, 404)
	ehttptest.Eq(t, "a handler that sends nothing leaves a status with no body", rec.Body.Len(), 0)
}

func TestSendErrorStatusBelow400SkipsTheErrorHandler(t *testing.T) {
	t.Parallel()

	called := false
	s := NewServer(WithErrorHandler(func(*ResponseWriter, *Request, int) { called = true }))
	s.GET("/x", func(res *ResponseWriter, _ *Request) { res.SendErrorStatus(StatusNoContent) })

	rec := aDo(s, "GET", "/x")

	ehttptest.Eq(t, "SendErrorStatus contract: a code below 400 is SendStatus", rec.Code, 204)
	ehttptest.True(t, "SendErrorStatus contract: the error handler is for 400 to 599", !called, "the error handler ran for 204")
}

func TestErrorHandlerWritesTheRefusedPreflight(t *testing.T) {
	t.Parallel()

	s := NewServer(WithErrorHandler(aProblem))
	s.Use(Cors(CorsOptions{Origin: []string{"https://a.example"}}))
	s.GET("/x", aText("x"))

	rec := aDo(s, "OPTIONS", "/x", HeaderOrigin, "https://evil.example", HeaderAccessControlRequestMethod, "GET")

	ehttptest.Eq(t, "Fetch §3.2.3 (refused preflight)", rec.Code, 403)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", aProblemStatus(rec), 403)
	ehttptest.Eq(t, "Fetch §3.2.3: a refused preflight has no CORS header", rec.Header().Get(HeaderAccessControlAllowOrigin), "")
}

func TestWithErrorHandlerNilPanicsAtBoot(t *testing.T) {
	t.Parallel()

	msg := aPanics(func() { WithErrorHandler(nil) })

	ehttptest.True(t, "boot error format", strings.HasPrefix(msg, "ehttp: a nil handler in WithErrorHandler: "), "message %q", msg)
	ehttptest.True(t, "boot error format: fix part", strings.Contains(msg, ". Fix: "), "message %q", msg)
}

// A handler that falls back to the default answer for some statuses calls
// SendErrorStatus again. That call must not run the handler again, because
// the recursion would overflow the stack and end the process.
func TestSendErrorStatusInsideTheErrorHandlerIsSendStatus(t *testing.T) {
	t.Parallel()

	calls := 0
	fallback := func(res *ResponseWriter, _ *Request, status int) {
		calls++
		res.SendErrorStatus(status)
	}

	rec := aDo(aErrorServer(WithErrorHandler(fallback)), "GET", "/nope")

	ehttptest.Eq(t, "RFC 9110 §15.5.5", rec.Code, 404)
	ehttptest.Eq(t, "the error handler runs once", calls, 1)
	ehttptest.Eq(t, "the inner call sends a status with no body", rec.Body.Len(), 0)
}
