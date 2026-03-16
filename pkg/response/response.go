package response

// APIResponse is a generic structure for all API responses.
type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data,omitempty"`
	Error   *Error `json:"error,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int   `json:"page,omitempty"`
	PageSize   int   `json:"pageSize,omitempty"`
	TotalItems int64 `json:"totalItems,omitempty"`
}

func NewSuccessResponse[T any](data T) APIResponse[T] {
	return APIResponse[T]{
		Success: true,
		Data:    data,
	}
}

func NewErrorResponse(code string, message string) APIResponse[interface{}] {
	return APIResponse[interface{}]{
		Success: false,
		Error: &Error{
			Code:    code,
			Message: message,
		},
	}
}
