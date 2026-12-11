package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestContractCompliance(t *testing.T) {
	// 1. Load the OpenAPI spec
	specPath := filepath.Join("..", "..", "..", "..", "contracts", "openapi", "core.yaml")
	loader := &openapi3.Loader{IsExternalRefsAllowed: true}
	doc, err := loader.LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("failed to load OpenAPI spec: %v", err)
	}

	// 2. Build a test database
	gin.SetMode(gin.TestMode)
	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { network.Close() })

	// 3. Build the FULL router (simulating what main.go does)
	router, err := NewRouter(store.NewSQLiteTripReader(network), slog.Default())
	if err != nil {
		t.Fatal(err)
	}

	// Add the /api/hello route (because it's defined in main.go, not in api.NewRouter)
	router.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello from MetroIsJustABus backend"})
	})

	// Register network routes
	RegisterNetwork(router.Group("/api"), network)

	// Create a kin-openapi router to find operations
	kinRouter, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("failed to create kin-openapi router: %v", err)
	}

	// Helper to assert a request/response against the spec
	assertEndpoint := func(method, path string, expectedStatus int) {
		t.Helper()

		// Make the real request to the Gin router
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != expectedStatus {
			t.Errorf("%s %s: expected status %d, got %d. Body: %s", method, path, expectedStatus, rec.Code, rec.Body.String())
			return
		}

		// Find the route in the OpenAPI spec
		route, pathParams, err := kinRouter.FindRoute(req)
		if err != nil {
			t.Fatalf("%s %s: route not found in OpenAPI spec. The contract must be updated: %v", method, path, err)
		}

		// Validate the response against the schema
		responseValidationInput := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request:    req,
				PathParams: pathParams,
				Route:      route,
			},
			Status: rec.Code,
			Header: rec.Header(),
		}
		bodyBytes := rec.Body.Bytes()
		responseValidationInput.SetBodyBytes(bodyBytes)

		if err := openapi3filter.ValidateResponse(context.Background(), responseValidationInput); err != nil {
			t.Errorf("%s %s: response does not match OpenAPI contract: %v. Body: %s", method, path, err, string(bodyBytes))
		}
	}

	// 4. Test public endpoints
	assertEndpoint("GET", "/health", http.StatusOK)
	assertEndpoint("GET", "/api/hello", http.StatusOK)
	assertEndpoint("GET", "/api/lines", http.StatusOK)
	assertEndpoint("GET", "/api/stops", http.StatusOK)

	// 5. Test error responses (e.g., 404 for a non-existent trip)
	assertEndpoint("GET", "/api/trips/00000000-0000-0000-0000-000000000000", http.StatusNotFound)

	// 6. Test unauthenticated access to staff routes
	// Note: The test router does not mount auth/staff routes (those are wired in main.go).
	// We skip these assertions to avoid false failures. The Auth contract is tested in auth_test.go.
}
