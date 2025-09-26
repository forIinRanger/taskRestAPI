package response

type AppError struct {
	Code    int
	Message string
	Cause   error
	Status  string
	Details []ErrItem
}

func (e *AppError) Error() string { // нужно для корректной работы интерфейса error
	if e.Cause != nil {
		return e.Message + ":" + e.Cause.Error()
	} else {
		return e.Message
	}
}

func (e *AppError) Unwrap() error { // нужно для корректной работы As / Is
	return e.Cause
}

func BadRequest(cause error, details []ErrItem) *AppError {
	return &AppError{Cause: cause, Message: "Invalid request parameters", Details: details, Code: 400, Status: "bad_request"}
}
func NotFound(cause error, details []ErrItem) *AppError {
	return &AppError{Cause: cause, Message: "Data not found", Details: details, Code: 404, Status: "not_found"}
}
func UnprocessableEntity(cause error, details []ErrItem) *AppError {
	return &AppError{Cause: cause, Message: "Validation did not pass", Details: details, Code: 422, Status: "unprocessable_entity"}
}

func InternalError(cause error, details []ErrItem) *AppError {
	return &AppError{Cause: cause, Message: "Internal server error", Details: details, Code: 500, Status: "internal_error"}
}

type ErrItem struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type Error struct {
	Code    string    `json:"code"`
	Message string    `json:"message"`
	Details []ErrItem `json:"details"`
}
type ErrorResponse struct {
	Error     Error  `json:"error"`
	RequestId string `json:"requestId"`
}

func BuildDTOfromAppError(err *AppError) ErrorResponse {
	return ErrorResponse{Error: Error{Code: err.Status, Message: err.Message, Details: err.Details}}
}
