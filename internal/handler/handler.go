package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"org-api/internal/logger"
	"org-api/internal/service"
)

type Handler struct {
	svc *service.OrgService
}

func NewHandler(svc *service.OrgService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/departments", h.departmentsRoot)
	mux.HandleFunc("/departments/", h.departmentsWithID)

	return loggingMiddleware(mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) departmentsRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createDepartment(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *Handler) departmentsWithID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/departments/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	id64, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}
	id := uint(id64)

	if len(parts) == 2 && parts[1] == "employees" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.createEmployee(w, r, id)
		return
	}

	if len(parts) != 1 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getDepartment(w, r, id)
	case http.MethodPatch:
		h.updateDepartment(w, r, id)
	case http.MethodDelete:
		h.deleteDepartment(w, r, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) createDepartment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *uint  `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	dep, err := h.svc.CreateDepartment(req.Name, req.ParentID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dep)
}

func (h *Handler) createEmployee(w http.ResponseWriter, r *http.Request, departmentID uint) {
	var req struct {
		FullName string `json:"full_name"`
		Position string `json:"position"`
		HiredAt  *string `json:"hired_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	var hiredAt *time.Time
	if req.HiredAt != nil && strings.TrimSpace(*req.HiredAt) != "" {
		parsed, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "hired_at must be YYYY-MM-DD")
			return
		}
		hiredAt = &parsed
	}

	employee, err := h.svc.CreateEmployee(departmentID, req.FullName, req.Position, hiredAt)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, employee)
}

func (h *Handler) getDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	depth := service.DefaultDepth
	if raw := r.URL.Query().Get("depth"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid depth")
			return
		}
		depth = parsed
	}

	includeEmployees := true
	if raw := r.URL.Query().Get("include_employees"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid include_employees")
			return
		}
		includeEmployees = parsed
	}

	tree, err := h.svc.GetDepartmentTree(id, depth, includeEmployees)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

func (h *Handler) updateDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	var req struct {
		Name     *string `json:"name"`
		ParentID *uint   `json:"parent_id"`
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	body, _ := json.Marshal(raw)
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	_, parentProvided := raw["parent_id"]

	dep, err := h.svc.UpdateDepartment(id, req.Name, req.ParentID, parentProvided)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dep)
}

func (h *Handler) deleteDepartment(w http.ResponseWriter, r *http.Request, id uint) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "cascade"
	}

	var reassignTo *uint
	if raw := r.URL.Query().Get("reassign_to_department_id"); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid reassign_to_department_id")
			return
		}
		target := uint(parsed)
		reassignTo = &target
	}

	if err := h.svc.DeleteDepartment(id, mode, reassignTo); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrCycle), errors.Is(err, service.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrReassignTarget), errors.Is(err, service.ErrInvalidDeleteMode):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
