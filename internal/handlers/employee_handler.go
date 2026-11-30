package handlers

import (
	"net/http"

	"employee-management-system/internal/models"
	"employee-management-system/internal/services"
	"employee-management-system/internal/utils"
)

type EmployeeHandler struct {
	employeeService *services.EmployeeService
	exportService   *services.ExportService
}

func NewEmployeeHandler(employeeService *services.EmployeeService, exportService *services.ExportService) *EmployeeHandler {
	return &EmployeeHandler{
		employeeService: employeeService,
		exportService:   exportService,
	}
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var employee models.Employee
	if err := utils.DecodeJSON(r, &employee); err != nil {
		utils.WriteError(w, err)
		return
	}

	created, err := h.employeeService.Create(r.Context(), &employee)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, created)
}

func (h *EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := utils.ParseQueryInt(r, "limit", 10)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	offset, err := utils.ParseQueryInt(r, "offset", 0)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	departmentID, err := utils.ParseQueryInt(r, "departmentId", 0)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	result, err := h.employeeService.List(r.Context(), departmentID, limit, offset)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, result)
}

func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	employee, err := h.employeeService.GetByID(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, employee)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	var req models.UpdateEmployeeRequest
	if err := utils.DecodeJSON(r, &req); err != nil {
		utils.WriteError(w, err)
		return
	}

	employee, err := h.employeeService.Update(r.Context(), id, req)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, employee)
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	if err := h.employeeService.Delete(r.Context(), id); err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "Employee deleted successfully"})
}

func (h *EmployeeHandler) Search(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")

	result, err := h.employeeService.Search(r.Context(), keyword)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, result)
}

func (h *EmployeeHandler) Export(w http.ResponseWriter, r *http.Request) {
	result, err := h.exportService.ExportEmployees(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, result)
}
