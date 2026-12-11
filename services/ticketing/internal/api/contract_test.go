package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/golang-jwt/jwt/v5"
)

func TestContractCompliance(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "..", "contracts", "openapi", "ticketing.yaml")
	loader := &openapi3.Loader{IsExternalRefsAllowed: true}
	doc, err := loader.LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("failed to load OpenAPI spec: %v", err)
	}

	env := newEnv(t)

	kinRouter, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("failed to create kin-openapi router: %v", err)
	}

	assertEndpoint := func(method, path string, expectedStatus int, headers map[string]string) {
		t.Helper()
		req := httptest.NewRequest(method, "http://localhost:5001"+path, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)

		if rec.Code != expectedStatus {
			t.Errorf("%s %s: expected status %d, got %d. Body: %s", method, path, expectedStatus, rec.Code, rec.Body.String())
			return
		}

		route, pathParams, err := kinRouter.FindRoute(req)
		if err != nil {
			t.Fatalf("%s %s: route not found in OpenAPI spec. The contract must be updated: %v", method, path, err)
		}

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

	// 1. Public endpoints
	assertEndpoint("GET", "/api/ticket-types", http.StatusOK, nil)
	assertEndpoint("GET", "/api/occupancy?trip_instance_id=00000000-0000-0000-0000-000000000000", http.StatusOK, nil)
	assertEndpoint("GET", "/api/occupancy/00000000-0000-0000-0000-000000000000", http.StatusOK, nil)

	// 2. Unauthenticated protected endpoints
	assertEndpoint("POST", "/api/tickets", http.StatusUnauthorized, nil)
	assertEndpoint("GET", "/api/tickets/me", http.StatusUnauthorized, nil)
	assertEndpoint("POST", "/api/validations", http.StatusUnauthorized, nil)
	assertEndpoint("GET", "/api/validations", http.StatusUnauthorized, nil)

	// 3. Authenticated endpoints
	passengerToken := token(t, "passenger-123", "PASSENGER", testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256)
	staffToken := token(t, "staff-123", "STAFF", testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256)

	// Passenger wallet
	assertEndpoint("GET", "/api/tickets/me", http.StatusOK, map[string]string{
		"Authorization": "Bearer " + passengerToken,
	})

	// Staff validations (needs a query param)
	assertEndpoint("GET", "/api/validations?ticket_id=00000000-0000-0000-0000-000000000000", http.StatusOK, map[string]string{
		"Authorization": "Bearer " + staffToken,
	})
}
