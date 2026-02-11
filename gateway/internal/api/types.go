package api

// SuccessResponse wraps successful API responses in a data field
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// ErrorResponse represents an error response following RFC 7807 style
type ErrorResponse struct {
	Error struct {
		Code    string                 `json:"code"`
		Message string                 `json:"message"`
		Details map[string]interface{} `json:"details,omitempty"`
	} `json:"error"`
}

// PaginationParams represents pagination query parameters
type PaginationParams struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// PaginationInfo contains metadata for paginated responses
type PaginationInfo struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// PaginatedResponse wraps a data slice with pagination metadata
type PaginatedResponse struct {
	Data       interface{}      `json:"data"`
	Pagination *PaginationInfo `json:"pagination,omitempty"`
}

// NewErrorResponse creates a new ErrorResponse with the given code and message
func NewErrorResponse(code, message string) ErrorResponse {
	return ErrorResponse{
		Error: struct {
			Code    string                 `json:"code"`
			Message string                 `json:"message"`
			Details map[string]interface{} `json:"details,omitempty"`
		}{
			Code:    code,
			Message: message,
		},
	}
}

// NewErrorResponseWithDetails creates a new ErrorResponse with code, message, and details
func NewErrorResponseWithDetails(code, message string, details map[string]interface{}) ErrorResponse {
	return ErrorResponse{
		Error: struct {
			Code    string                 `json:"code"`
			Message string                 `json:"message"`
			Details map[string]interface{} `json:"details,omitempty"`
		}{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}
