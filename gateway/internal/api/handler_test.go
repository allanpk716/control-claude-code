package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/allanpk716/control-claude-code/gateway/internal/config"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
	"github.com/allanpk716/control-claude-code/gateway/internal/store"
	"github.com/go-chi/chi/v5"
)

// setupTestHandler creates a test handler with a real session manager and in-memory store.
func setupTestHandler(t *testing.T) (*Handler, *session.SessionManager, func()) {
	t.Helper()

	// Create temp directory for test database
	tmpDir, err := os.MkdirTemp("", "cc-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// Create in-memory SQLite store
	dbPath := tmpDir + "/test.db"
	testStore, err := store.NewStore(dbPath)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("failed to create test store: %v", err)
	}

	// Create session manager config
	cfg := config.ProcessConfig{
		MaxSessions:    10,
		StartupTimeout: 5,
		StopTimeout:    5,
		IdleTimeout:    30,
		HealthCheckSec: 30,
	}

	// Create a no-op bridge config (we won't actually start processes in unit tests)
	// We'll use a mock approach for handler testing
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))

	// Create session manager (but we won't start actual sessions in handler tests)
	sm := session.NewSessionManager(cfg, "", testStore, logger)

	handler := NewHandler(sm, testStore, logger)

	cleanup := func() {
		sm.Shutdown()
		testStore.Close()
		os.RemoveAll(tmpDir)
	}

	return handler, sm, cleanup
}

// mockSessionInfo creates a mock SessionInfo for testing.
func mockSessionInfo(id string, workDir string) session.SessionInfo {
	return session.SessionInfo{
		ID:             id,
		State:           session.StateRunning,
		WorkDir:         workDir,
		PermissionMode:  string(protocol.PermissionDefault),
		SDKSessionID:   "sdk-" + id,
		CreatedAt:      session.SessionInfo{}.CreatedAt, // zero time is fine for testing
		Error:          "",
	}
}

func TestCreateSession(t *testing.T) {
	t.Parallel()

	handler, _, cleanup := setupTestHandler(t)
	defer cleanup()

	tests := []struct {
		name           string
		requestBody    string
		expectedStatus int
		expectedCode   string
		checkResponse  bool
	}{
		{
			name:           "valid request",
			requestBody:    `{"workingDirectory": "."}`,
			expectedStatus: http.StatusCreated,
			expectedCode:   "",
			checkResponse:  true,
		},
		{
			name:           "missing working directory",
			requestBody:    `{}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "MISSING_FIELD",
			checkResponse:  false,
		},
		{
			name:           "invalid JSON",
			requestBody:    `{bad json}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "INVALID_JSON",
			checkResponse:  false,
		},
		{
			name:           "with permission mode",
			requestBody:    `{"workingDirectory": ".", "permissionMode": "default"}`,
			expectedStatus: http.StatusCreated,
			expectedCode:   "",
			checkResponse:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Call handler
			handler.CreateSession(w, req)

			// Check status
			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// For error responses, check error code
			if tt.expectedCode != "" {
				var resp ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to unmarshal error response: %v", err)
				}
				if resp.Error.Code != tt.expectedCode {
					t.Errorf("expected error code %s, got %s", tt.expectedCode, resp.Error.Code)
				}
			}

			// For success responses, check data structure
			if tt.checkResponse && w.Code == http.StatusCreated {
				var successResp SuccessResponse
				if err := json.Unmarshal(w.Body.Bytes(), &successResp); err != nil {
					t.Fatalf("failed to unmarshal success response: %v", err)
				}

				// Extract the data field as sessionResponse
				dataBytes, _ := json.Marshal(successResp.Data)
				var sessionResp sessionResponse
				if err := json.Unmarshal(dataBytes, &sessionResp); err != nil {
					t.Fatalf("failed to unmarshal session data: %v", err)
				}

				if sessionResp.SessionID == "" {
					t.Error("expected session ID to be set")
				}
				// WorkDir will be the absolute path of "."
				if sessionResp.WorkDir == "" {
					t.Errorf("expected workDir to be set, got empty")
				}
			}
		})
	}
}

func TestListSessions(t *testing.T) {
	t.Parallel()

	handler, sm, cleanup := setupTestHandler(t)
	defer cleanup()

	// Note: We can't easily create actual sessions without starting bridge processes,
	// so we test the handler's response structure with empty sessions

	t.Run("empty sessions list", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions?page=1&limit=10", nil)
		w := httptest.NewRecorder()

		handler.ListSessions(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		// Unmarshal into SuccessResponse first, then extract data
		var successResp SuccessResponse
		if err := json.Unmarshal(w.Body.Bytes(), &successResp); err != nil {
			t.Fatalf("failed to unmarshal success response: %v", err)
		}

		// Marshal and unmarshal the data field to get PaginatedResponse
		dataBytes, _ := json.Marshal(successResp.Data)
		var resp PaginatedResponse
		if err := json.Unmarshal(dataBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal paginated response: %v", err)
		}

		if resp.Pagination == nil {
			t.Error("expected pagination info")
		} else {
			if resp.Pagination.Page != 1 {
				t.Errorf("expected page 1, got %d", resp.Pagination.Page)
			}
			if resp.Pagination.Limit != 10 {
				t.Errorf("expected limit 10, got %d", resp.Pagination.Limit)
			}
			if resp.Pagination.Total != 0 {
				t.Errorf("expected total 0, got %d", resp.Pagination.Total)
			}
		}

		// Check data is an array
		dataBytes2, _ := json.Marshal(resp.Data)
		var sessions []sessionResponse
		if err := json.Unmarshal(dataBytes2, &sessions); err != nil {
			t.Fatalf("failed to unmarshal sessions data: %v", err)
		}
		if len(sessions) != 0 {
			t.Errorf("expected 0 sessions, got %d", len(sessions))
		}
	})

	t.Run("default pagination", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions", nil)
		w := httptest.NewRecorder()

		handler.ListSessions(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		// Unmarshal into SuccessResponse first, then extract data
		var successResp SuccessResponse
		if err := json.Unmarshal(w.Body.Bytes(), &successResp); err != nil {
			t.Fatalf("failed to unmarshal success response: %v", err)
		}

		// Marshal and unmarshal the data field to get PaginatedResponse
		dataBytes, _ := json.Marshal(successResp.Data)
		var resp PaginatedResponse
		if err := json.Unmarshal(dataBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal paginated response: %v", err)
		}

		// Default page=1, limit=20
		if resp.Pagination.Page != 1 {
			t.Errorf("expected default page 1, got %d", resp.Pagination.Page)
		}
		if resp.Pagination.Limit != 20 {
			t.Errorf("expected default limit 20, got %d", resp.Pagination.Limit)
		}
	})

	// Test that we still get the expected session count when sessions exist
	// (without actually starting processes)
	t.Run("pagination structure", func(t *testing.T) {
		// Get current count
		initialCount := sm.SessionCount()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions?page=1&limit=5", nil)
		w := httptest.NewRecorder()

		handler.ListSessions(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		// Unmarshal into SuccessResponse first, then extract data
		var successResp SuccessResponse
		if err := json.Unmarshal(w.Body.Bytes(), &successResp); err != nil {
			t.Fatalf("failed to unmarshal success response: %v", err)
		}

		// Marshal and unmarshal the data field to get PaginatedResponse
		dataBytes, _ := json.Marshal(successResp.Data)
		var resp PaginatedResponse
		if err := json.Unmarshal(dataBytes, &resp); err != nil {
			t.Fatalf("failed to unmarshal paginated response: %v", err)
		}

		// Total should match actual session count
		if resp.Pagination.Total != initialCount {
			t.Errorf("expected total %d, got %d", initialCount, resp.Pagination.Total)
		}
	})
}

func TestGetSession(t *testing.T) {
	t.Parallel()

	handler, _, cleanup := setupTestHandler(t)
	defer cleanup()

	tests := []struct {
		name           string
		sessionID      string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "not found - random UUID",
			sessionID:      "00000000-0000-0000-0000-000000000000",
			expectedStatus: http.StatusNotFound,
			expectedCode:   "SESSION_NOT_FOUND",
		},
		{
			name:           "not found - empty ID",
			sessionID:      "",
			expectedStatus: http.StatusNotFound,
			expectedCode:   "SESSION_NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request with URL param using chi router
			r := chi.NewRouter()
			r.Get("/api/v1/sessions/{id}", func(w http.ResponseWriter, req *http.Request) {
				handler.GetSession(w, req)
			})

			url := "/api/v1/sessions/" + tt.sessionID
			req := httptest.NewRequest(http.MethodGet, url, nil)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// For error responses, check error code
			var errResp ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &errResp); err == nil {
				if errResp.Error.Code != tt.expectedCode {
					t.Errorf("expected error code %s, got %s", tt.expectedCode, errResp.Error.Code)
				}
			}
		})
	}
}

func TestDeleteSession(t *testing.T) {
	t.Parallel()

	handler, _, cleanup := setupTestHandler(t)
	defer cleanup()

	tests := []struct {
		name           string
		sessionID      string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "not found - random UUID",
			sessionID:      "00000000-0000-0000-0000-000000000000",
			expectedStatus: http.StatusNotFound,
			expectedCode:   "SESSION_NOT_FOUND",
		},
		{
			name:           "not found - empty ID",
			sessionID:      "",
			expectedStatus: http.StatusNotFound,
			expectedCode:   "SESSION_NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request with URL param using chi router
			r := chi.NewRouter()
			r.Delete("/api/v1/sessions/{id}", func(w http.ResponseWriter, req *http.Request) {
				handler.DeleteSession(w, req)
			})

			url := "/api/v1/sessions/" + tt.sessionID
			req := httptest.NewRequest(http.MethodDelete, url, nil)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// For error responses, check error code
			if tt.expectedCode != "" {
				var errResp ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &errResp); err == nil {
					if errResp.Error.Code != tt.expectedCode {
						t.Errorf("expected error code %s, got %s", tt.expectedCode, errResp.Error.Code)
					}
				}
			}
		})
	}
}

func TestToSessionResponse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		info     session.SessionInfo
		expected sessionResponse
	}{
		{
			name: "running session is active",
			info: session.SessionInfo{
				ID:             "test-id",
				State:          session.StateRunning,
				WorkDir:        "/tmp/test",
				PermissionMode:  string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test",
				CreatedAt:      session.SessionInfo{}.CreatedAt,
			},
			expected: sessionResponse{
				SessionID:      "test-id",
				State:          string(session.StateRunning),
				WorkDir:        "/tmp/test",
				PermissionMode: string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test",
				IsActive:       true,
			},
		},
		{
			name: "idle session is active",
			info: session.SessionInfo{
				ID:             "test-id-2",
				State:          session.StateIdle,
				WorkDir:        "/tmp/test2",
				PermissionMode:  string(protocol.PermissionAcceptEdits),
				SDKSessionID:   "sdk-test-2",
				CreatedAt:      session.SessionInfo{}.CreatedAt,
			},
			expected: sessionResponse{
				SessionID:      "test-id-2",
				State:          string(session.StateIdle),
				WorkDir:        "/tmp/test2",
				PermissionMode: string(protocol.PermissionAcceptEdits),
				SDKSessionID:   "sdk-test-2",
				IsActive:       true,
			},
		},
		{
			name: "stopped session is not active",
			info: session.SessionInfo{
				ID:             "test-id-3",
				State:          session.StateStopped,
				WorkDir:        "/tmp/test3",
				PermissionMode:  string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test-3",
				CreatedAt:      session.SessionInfo{}.CreatedAt,
			},
			expected: sessionResponse{
				SessionID:      "test-id-3",
				State:          string(session.StateStopped),
				WorkDir:        "/tmp/test3",
				PermissionMode: string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test-3",
				IsActive:       false,
			},
		},
		{
			name: "error session is not active",
			info: session.SessionInfo{
				ID:             "test-id-4",
				State:          session.StateError,
				WorkDir:        "/tmp/test4",
				PermissionMode:  string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test-4",
				CreatedAt:      session.SessionInfo{}.CreatedAt,
				Error:          "something went wrong",
			},
			expected: sessionResponse{
				SessionID:      "test-id-4",
				State:          string(session.StateError),
				WorkDir:        "/tmp/test4",
				PermissionMode:  string(protocol.PermissionDefault),
				SDKSessionID:   "sdk-test-4",
				IsActive:       false,
				Error:          "something went wrong",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toSessionResponse(tt.info)

			if result.SessionID != tt.expected.SessionID {
				t.Errorf("expected sessionId %s, got %s", tt.expected.SessionID, result.SessionID)
			}
			if result.State != tt.expected.State {
				t.Errorf("expected state %s, got %s", tt.expected.State, result.State)
			}
			if result.WorkDir != tt.expected.WorkDir {
				t.Errorf("expected workDir %s, got %s", tt.expected.WorkDir, result.WorkDir)
			}
			if result.PermissionMode != tt.expected.PermissionMode {
				t.Errorf("expected permissionMode %s, got %s", tt.expected.PermissionMode, result.PermissionMode)
			}
			if result.SDKSessionID != tt.expected.SDKSessionID {
				t.Errorf("expected sdkSessionId %s, got %s", tt.expected.SDKSessionID, result.SDKSessionID)
			}
			if result.IsActive != tt.expected.IsActive {
				t.Errorf("expected isActive %t, got %t", tt.expected.IsActive, result.IsActive)
			}
			if result.Error != tt.expected.Error {
				t.Errorf("expected error %s, got %s", tt.expected.Error, result.Error)
			}
		})
	}
}

func TestCreateSessionRequestToSessionConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		request  CreateSessionRequest
		expected protocol.SessionConfig
	}{
		{
			name: "default values",
			request: CreateSessionRequest{
				WorkingDirectory: "/tmp/test",
			},
			expected: protocol.SessionConfig{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   protocol.PermissionDefault,
			},
		},
		{
			name: "with permission mode",
			request: CreateSessionRequest{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   string(protocol.PermissionAcceptEdits),
			},
			expected: protocol.SessionConfig{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   protocol.PermissionAcceptEdits,
			},
		},
		{
			name: "with all fields",
			request: CreateSessionRequest{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   string(protocol.PermissionBypassPermissions),
				AllowedTools:     []string{"tool1", "tool2"},
				SystemPrompt:     "You are a helpful assistant",
				MaxTurns:         100,
				Model:            "claude-3",
			},
			expected: protocol.SessionConfig{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   protocol.PermissionBypassPermissions,
				AllowedTools:     []string{"tool1", "tool2"},
				SystemPrompt:     "You are a helpful assistant",
				MaxTurns:         100,
				Model:            "claude-3",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.request.toSessionConfig()

			if result.WorkingDirectory != tt.expected.WorkingDirectory {
				t.Errorf("expected workingDirectory %s, got %s", tt.expected.WorkingDirectory, result.WorkingDirectory)
			}
			if result.PermissionMode != tt.expected.PermissionMode {
				t.Errorf("expected permissionMode %s, got %s", tt.expected.PermissionMode, result.PermissionMode)
			}
			if tt.expected.AllowedTools != nil {
				if len(result.AllowedTools) != len(tt.expected.AllowedTools) {
					t.Errorf("expected %d allowedTools, got %d", len(tt.expected.AllowedTools), len(result.AllowedTools))
				}
			}
			if result.SystemPrompt != tt.expected.SystemPrompt {
				t.Errorf("expected systemPrompt %s, got %s", tt.expected.SystemPrompt, result.SystemPrompt)
			}
			if result.MaxTurns != tt.expected.MaxTurns {
				t.Errorf("expected maxTurns %d, got %d", tt.expected.MaxTurns, result.MaxTurns)
			}
			if result.Model != tt.expected.Model {
				t.Errorf("expected model %s, got %s", tt.expected.Model, result.Model)
			}
		})
	}
}

func TestRegisterRoutes(t *testing.T) {
	t.Parallel()

	handler, _, cleanup := setupTestHandler(t)
	defer cleanup()

	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	// Walk the chi router to find all routes
	foundMethods := make(map[string]bool)

	chi.Walk(r, func(method, route string, h http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		// Normalize route patterns (chi may use different wildcard format)
		switch {
		case strings.Contains(route, "/sessions") && !strings.Contains(route, "{id}"):
			if method == "GET" {
				foundMethods["GET /api/v1/sessions"] = true
			}
			if method == "POST" {
				foundMethods["POST /api/v1/sessions"] = true
			}
		case strings.Contains(route, "/sessions") && strings.Contains(route, "id"):
			if method == "GET" {
				foundMethods["GET /api/v1/sessions/{id}"] = true
			}
			if method == "DELETE" {
				foundMethods["DELETE /api/v1/sessions/{id}"] = true
			}
		}
		return nil
	})

	// Check that key routes exist
	requiredRoutes := []string{
		"GET /api/v1/sessions",
		"POST /api/v1/sessions",
		"GET /api/v1/sessions/{id}",
		"DELETE /api/v1/sessions/{id}",
	}

	for _, route := range requiredRoutes {
		if !foundMethods[route] {
			t.Errorf("missing %s route", route)
		}
	}
}

// TestPaginatedResponseStructure tests the pagination response structure.
func TestPaginatedResponseStructure(t *testing.T) {
	t.Parallel()

	response := PaginatedResponse{
		Data: []sessionResponse{
			{
				SessionID: "test-1",
				State:     "running",
				IsActive:  true,
			},
			{
				SessionID: "test-2",
				State:     "idle",
				IsActive:  true,
			},
		},
		Pagination: &PaginationInfo{
			Page:       1,
			Limit:      10,
			Total:      2,
			TotalPages: 1,
		},
	}

	// Marshal to JSON to verify structure
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	// Verify it's valid JSON
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	// Check top-level keys
	if _, ok := raw["data"]; !ok {
		t.Error("missing 'data' key in response")
	}
	if _, ok := raw["pagination"]; !ok {
		t.Error("missing 'pagination' key in response")
	}

	// Check pagination structure
	pagination, ok := raw["pagination"].(map[string]interface{})
	if !ok {
		t.Fatal("pagination is not an object")
	}

	checks := map[string]interface{}{
		"page":       float64(1),
		"limit":      float64(10),
		"total":      float64(2),
		"totalPages": float64(1),
	}

	for key, expected := range checks {
		actual, ok := pagination[key]
		if !ok {
			t.Errorf("missing '%s' in pagination", key)
			continue
		}
		if actual != expected {
			t.Errorf("expected %s %v, got %v", key, expected, actual)
		}
	}
}
