package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"org-api/internal/handler"
	"org-api/internal/service"
	"org-api/internal/logger"

	"github.com/stretchr/testify/assert"
)

func setup() {
	logger.Init()
}

func TestHealthEndpoint(t *testing.T) {
	setup()
	deps := newFakeDepartmentRepo()
	employees := newFakeEmployeeRepo()
	svc := service.NewOrgService(deps, employees)
	h := handler.NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestCreateDepartmentEndpoint(t *testing.T) {
	setup()
	deps := newFakeDepartmentRepo()
	employees := newFakeEmployeeRepo()
	svc := service.NewOrgService(deps, employees)
	h := handler.NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/departments", bytes.NewBufferString(`{"name":"Backend"}`))
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}
