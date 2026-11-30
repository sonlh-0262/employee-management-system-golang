package utils

type AppError struct {
	Message string `json:"error"`
	Code    int    `json:"code"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}
