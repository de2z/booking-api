package response

const (
	CodeBadRequest       = "bad_request"
	CodeNotFound         = "not_found"
	CodeInternal         = "internal_error"
	CodeUnavailable      = "service_unavailable"
	CodeMethodNotAllowed = "method_not_allowed"
)

type Error struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

type Body struct {
	Data  any    `json:"data,omitempty"`
	Error *Error `json:"error,omitempty"`
}

func OK(data any) Body {
	return Body{
		Data: data,
	}
}

func Fail(code, message, requestID string) Body {
	return Body{
		Error: &Error{
			Code:      code,
			Message:   message,
			RequestID: requestID,
		},
	}
}
