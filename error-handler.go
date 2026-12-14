package ehttp

// ErrorHandler writes the answer for an error status that ehttp makes itself
// (see WithErrorHandler). The status is already set on res, so a call such as
// res.JSON(v) sends it. Headers that the framework set before, such as Allow
// on a 405, stay unless the handler removes them. If the handler sends
// nothing, the status goes out with no body; the 500 of Recover then gets the
// JSON body of Recover. A handler that sends nothing must set no header of a
// body, such as Content-Type, because the header stays on the answer. A call
// of res.SendErrorStatus inside the handler is SendStatus. A panic in the
// handler is a panic of the request; Recover catches it on its own 500 and
// sends its JSON body.
type ErrorHandler func(res *ResponseWriter, req *Request, status int)

// SendErrorStatus sends an error status, 400 to 599, through the error handler
// of the server (WithErrorHandler). Without a handler it is SendStatus: a
// status line and no body. A middleware uses it for an error answer that it
// makes itself, so that every error answer of the server has the same form.
// A code below 400 is SendStatus.
func (res *ResponseWriter) SendErrorStatus(code int) {
	if res.sendErrorBody(code) {
		return
	}

	res.SendStatus(code)
}

// sendErrorBody runs the error handler for code. It reports whether the
// handler sent the answer.
func (res *ResponseWriter) sendErrorBody(code int) bool {
	if res.onError == nil || res.inError || res.req == nil || code < 400 || code > 599 || res.sent || res.finished() {
		return false
	}

	res.code = code
	res.inError = true

	defer func() { res.inError = false }()

	res.onError(res, res.req, code)

	return res.sent
}
