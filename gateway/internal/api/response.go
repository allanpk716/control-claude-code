package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// respondJSON sends a JSON response with the given status code and data
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(SuccessResponse{Data: data}); err != nil {
		// Log the error but don't call log.Fatal (pitfall #2)
		// The response has already been partially written
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// respondError sends an error response in RFC 7807 format
func respondError(w http.ResponseWriter, statusCode int, code, message string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(NewErrorResponse(code, message)); err != nil {
		// Log the error but don't call log.Fatal (pitfall #2)
		// The response has already been partially written
		http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
	}
}

// respondErrorWithDetails sends an error response in RFC 7807 format with additional details
func respondErrorWithDetails(w http.ResponseWriter, statusCode int, code, message string, details map[string]interface{}) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(NewErrorResponseWithDetails(code, message, details)); err != nil {
		// Log the error but don't call log.Fatal (pitfall #2)
		// The response has already been partially written
		http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
	}
}

// parsePagination extracts pagination parameters from the request
// Defaults: page=1, limit=20
// Clamps: page >= 1, limit between 1-100
func parsePagination(r *http.Request) PaginationParams {
	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 20)

	// Clamp values
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return PaginationParams{
		Page:  page,
		Limit: limit,
	}
}

// parseIntQuery parses an integer query parameter with a default value
func parseIntQuery(r *http.Request, key string, defaultValue int) int {
	if value := r.URL.Query().Get(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
