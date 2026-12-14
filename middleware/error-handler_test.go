package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/is-equal/ehttp"
	"github.com/is-equal/ehttp/internal/ehttptest"
	"github.com/is-equal/ehttp/internal/fixtures"
	"github.com/is-equal/ehttp/middleware"
)

// bProblem is an error handler that answers with an RFC 9457 problem details
// document.
func bProblem(res *ehttp.ResponseWriter, _ *ehttp.Request, status int) {
	res.Set(ehttp.HeaderContentType, "application/problem+json")
	res.JSON(map[string]any{"status": status, "title": http.StatusText(status)})
}

// bProblemHandler is fixtures.Handler on a server with the bProblem error
// handler, for GET and POST /x.
func bProblemHandler(h ehttp.HandlerFunc, mws ...ehttp.MiddlewareHandlerFunc) http.Handler {
	s := ehttp.NewServer(ehttp.WithErrorHandler(bProblem))
	s.GET("/x", h, mws...)
	s.POST("/x", h, mws...)

	return s
}

// bProblemStatus decodes the "status" member of a problem details body, or
// returns 0 when the body is not one.
func bProblemStatus(rec *httptest.ResponseRecorder) int {
	var p struct {
		Status int `json:"status"`
	}

	if rec.Header().Get(ehttp.HeaderContentType) != "application/problem+json" || json.Unmarshal(rec.Body.Bytes(), &p) != nil {
		return 0
	}

	return p.Status
}

func TestBodyLimitSendsThe413ThroughTheErrorHandler(t *testing.T) {
	t.Parallel()

	rec := ehttptest.Do(bProblemHandler(fixtures.OK, middleware.BodyLimit("4")), bPost(strings.NewReader("12345"), 5))

	ehttptest.Eq(t, "RFC 9110 §15.5.14", rec.Code, 413)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", bProblemStatus(rec), 413)
}

func TestTimeoutSendsThe503ThroughTheErrorHandler(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var ctxErr error

		s := ehttp.NewServer(ehttp.WithErrorHandler(func(res *ehttp.ResponseWriter, req *ehttp.Request, status int) {
			ctxErr = req.Context().Err()
			bProblem(res, req, status)
		}))
		s.GET("/x", func(_ *ehttp.ResponseWriter, req *ehttp.Request) { <-req.Context().Done() }, middleware.Timeout(time.Second))

		rec := ehttptest.Do(s, fixtures.Req("GET", "/x"))

		ehttptest.Eq(t, "RFC 9110 §15.6.4", rec.Code, 503)
		ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", bProblemStatus(rec), 503)
		ehttptest.True(t, "the error handler gets the request context, not the expired one", ctxErr == nil, "context error %v", ctxErr)
	})
}

func TestRecoverSendsThe500ThroughTheErrorHandler(t *testing.T) {
	t.Parallel()

	failing := func(res *ehttp.ResponseWriter, _ *ehttp.Request) {
		res.Set(ehttp.HeaderContentType, "text/csv")
		panic("boom")
	}

	rec := ehttptest.Do(bProblemHandler(failing, middleware.Recover()), fixtures.Req("GET", "/x"))

	ehttptest.Eq(t, "RFC 9110 §15.6.1", rec.Code, 500)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", bProblemStatus(rec), 500)
}

func TestWeakEtagSendsThe400ThroughTheErrorHandler(t *testing.T) {
	t.Parallel()

	rec := ehttptest.Do(bProblemHandler(fixtures.OK, middleware.WeakEtag()), fixtures.Req("GET", "/x", "If-None-Match", "nope"))

	ehttptest.Eq(t, "RFC 9110 §13.1.2 (invalid If-None-Match)", rec.Code, 400)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", bProblemStatus(rec), 400)
}

// An outer middleware sees the error answer, so ErrorCache still sets its
// policy on a body that the error handler wrote.
func TestErrorCacheCoversTheErrorHandlerAnswer(t *testing.T) {
	t.Parallel()

	rec := ehttptest.Do(bProblemHandler(fixtures.OK, middleware.ErrorCache(time.Minute), middleware.BodyLimit("4")), bPost(strings.NewReader("12345"), 5))

	ehttptest.Eq(t, "RFC 9110 §15.5.14", rec.Code, 413)
	ehttptest.Eq(t, "RFC 9457 §3: the body is the problem of the status", bProblemStatus(rec), 413)
	ehttptest.True(t, "ErrorCache sets the policy of an error answer", rec.Header().Get(ehttp.HeaderCacheControl) != "", "no Cache-Control on the 413")
}

// bRecoverBody decodes the JSON body of Recover, or returns 0.
func bRecoverBody(rec *httptest.ResponseRecorder) int {
	var body struct {
		Code int `json:"code"`
	}

	if !strings.HasPrefix(rec.Header().Get(ehttp.HeaderContentType), "application/json") || json.Unmarshal(rec.Body.Bytes(), &body) != nil {
		return 0
	}

	return body.Code
}

// A panic in the error handler must not reach net/http, because net/http logs
// the panic value and drops the connection.
func TestRecoverSendsItsBodyWhenTheErrorHandlerPanics(t *testing.T) {
	t.Parallel()

	logger, logs := fixtures.ObservedLogger()
	s := ehttp.NewServer(ehttp.WithLogger(logger), ehttp.WithErrorHandler(func(*ehttp.ResponseWriter, *ehttp.Request, int) {
		panic("secret=hunter2")
	}))
	s.Use(middleware.Recover())
	s.GET("/x", bPanic("boom"))

	for _, target := range []string{"/x", "/nope"} {
		rec := ehttptest.Do(s, fixtures.Req("GET", target))

		ehttptest.Eq(t, "RFC 9110 §15.6.1", rec.Code, 500)
		ehttptest.Eq(t, "Recover falls back to its JSON body", bRecoverBody(rec), 500)
	}

	got := logs.FilterMessage("panic recovered in the error handler").All()
	ehttptest.Eq(t, "one log line for each panic of the error handler", len(got), 2)

	_, hasValue := got[0].ContextMap()["panic"]
	ehttptest.True(t, "the log has no panic value", !hasValue, "panic value logged: %v", got[0].ContextMap()["panic"])
}

func TestRecoverSendsItsBodyWhenTheErrorHandlerSendsNothing(t *testing.T) {
	t.Parallel()

	s := ehttp.NewServer(ehttp.WithErrorHandler(func(res *ehttp.ResponseWriter, _ *ehttp.Request, _ int) {
		res.Set(ehttp.HeaderContentType, "application/problem+json")
	}))
	s.GET("/x", bPanic("boom"), middleware.Recover())

	rec := ehttptest.Do(s, fixtures.Req("GET", "/x"))

	ehttptest.Eq(t, "RFC 9110 §15.6.1", rec.Code, 500)
	ehttptest.Eq(t, "Recover sends its JSON body with the JSON type (RFC 9110 §8.3)", bRecoverBody(rec), 500)
}

// The JSON body of Recover says 500, so the status line must say 500 too,
// whatever status the error handler set before it failed.
func TestRecoverSendsItsBodyWithStatus500(t *testing.T) {
	t.Parallel()

	for name, onError := range map[string]ehttp.ErrorHandler{
		"the error handler sets 503 and panics": func(res *ehttp.ResponseWriter, _ *ehttp.Request, _ int) {
			res.Status(ehttp.StatusServiceUnavailable)
			panic("boom")
		},
		"the error handler sets 404 and sends nothing": func(res *ehttp.ResponseWriter, _ *ehttp.Request, _ int) {
			res.Status(ehttp.StatusNotFound)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := ehttp.NewServer(ehttp.WithErrorHandler(onError))
			s.GET("/x", bPanic("boom"), middleware.Recover())

			rec := ehttptest.Do(s, fixtures.Req("GET", "/x"))

			ehttptest.Eq(t, "RFC 9110 §15.6.1", rec.Code, 500)
			ehttptest.Eq(t, "Recover falls back to its JSON body", bRecoverBody(rec), 500)
		})
	}
}

// http.ErrAbortHandler aborts the response on purpose, also when the error
// handler panics with it.
func TestRecoverRethrowsAbortHandlerOfTheErrorHandler(t *testing.T) {
	t.Parallel()

	s := ehttp.NewServer(ehttp.WithErrorHandler(func(*ehttp.ResponseWriter, *ehttp.Request, int) {
		panic(http.ErrAbortHandler)
	}))
	s.GET("/x", bPanic("boom"), middleware.Recover())

	var got any

	func() {
		defer func() { got = recover() }()
		ehttptest.Do(s, fixtures.Req("GET", "/x"))
	}()

	ehttptest.True(t, "net/http ErrAbortHandler doc", got == http.ErrAbortHandler, "recovered value = %v, want http.ErrAbortHandler re-panicked", got) //nolint:errorlint // got is a recover() value (any); net/http compares it by identity
}

// An error handler that panics after it sent the header leaves a body that is
// not complete. Recover aborts the connection, as for a route handler, so the
// client does not read the cut body as a complete answer.
func TestRecoverAbortsWhenTheErrorHandlerPanicsAfterTheHeader(t *testing.T) {
	t.Parallel()

	s := ehttp.NewServer(ehttp.WithErrorHandler(func(res *ehttp.ResponseWriter, _ *ehttp.Request, _ int) {
		_, _ = res.Write([]byte(`{"title":"Inter`))

		panic("boom in the error handler")
	}))
	s.GET("/x", bPanic("boom"), middleware.Recover())

	var got any

	func() {
		defer func() { got = recover() }()
		ehttptest.Do(s, fixtures.Req("GET", "/x"))
	}()

	ehttptest.True(t, "net/http ErrAbortHandler doc: abort a response that cannot be completed", got == http.ErrAbortHandler, "recovered value = %v, want http.ErrAbortHandler", got) //nolint:errorlint // got is a recover() value (any); net/http compares it by identity
}

// bStaleHeaders sets the representation headers of a body that the failed
// handler never sent.
func bStaleHeaders(res *ehttp.ResponseWriter) {
	res.Set(ehttp.HeaderContentType, "text/csv")
	res.Set(ehttp.HeaderContentLength, "1024")
	res.Set(ehttp.HeaderContentEncoding, "gzip")
	res.Set(ehttp.HeaderEtag, `"v1"`)
	res.Set(ehttp.HeaderLastModified, "Mon, 07 Dec 2026 10:00:00 GMT")
}

// bNoStaleHeaders checks that the error answer does not describe the body of
// the failed handler (RFC 9110 §8: the representation headers describe the
// body that is sent).
func bNoStaleHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()

	ehttptest.Eq(t, "RFC 9110 §8.6: Content-Length is the length of the sent body", rec.Header().Get(ehttp.HeaderContentLength), lengthOrEmpty(rec))
	ehttptest.Eq(t, "RFC 9110 §8.4: the sent body has no content coding", rec.Header().Get(ehttp.HeaderContentEncoding), "")
	ehttptest.Eq(t, "RFC 9110 §8.8.3: the ETag of another body is wrong", rec.Header().Get(ehttp.HeaderEtag), "")
	ehttptest.Eq(t, "RFC 9110 §8.8.2: the Last-Modified of another body is wrong", rec.Header().Get(ehttp.HeaderLastModified), "")
	ehttptest.True(t, "RFC 9110 §8.3: the type of another body is wrong", rec.Header().Get(ehttp.HeaderContentType) != "text/csv", "Content-Type = text/csv")
}

// lengthOrEmpty is the Content-Length that a body of rec has: "" for no body.
func lengthOrEmpty(rec *httptest.ResponseRecorder) string {
	if rec.Body.Len() == 0 {
		return ""
	}

	return strconv.Itoa(rec.Body.Len())
}

func TestErrorAnswersDropTheHeadersOfTheFailedHandler(t *testing.T) {
	t.Parallel()

	panicking := func(res *ehttp.ResponseWriter, _ *ehttp.Request) {
		bStaleHeaders(res)
		panic("boom")
	}

	blocking := func(res *ehttp.ResponseWriter, req *ehttp.Request) {
		bStaleHeaders(res)
		<-req.Context().Done()
	}

	routes := map[string]func(s *ehttp.Server){
		"Recover": func(s *ehttp.Server) { s.GET("/x", panicking, middleware.Recover()) },
		"Timeout": func(s *ehttp.Server) { s.GET("/x", blocking, middleware.Timeout(time.Second)) },
	}

	for name, route := range routes {
		for handler, server := range map[string]func() *ehttp.Server{
			"with an error handler":    func() *ehttp.Server { return ehttp.NewServer(ehttp.WithErrorHandler(bProblem)) },
			"without an error handler": func() *ehttp.Server { return ehttp.NewServer() },
		} {
			t.Run(name+" "+handler, func(t *testing.T) {
				t.Parallel()

				synctest.Test(t, func(t *testing.T) {
					s := server()
					route(s)

					rec := ehttptest.Do(s, fixtures.Req("GET", "/x"))

					ehttptest.True(t, "an error answer", rec.Code >= 500, "status = %d", rec.Code)
					bNoStaleHeaders(t, rec)
				})
			})
		}
	}
}
