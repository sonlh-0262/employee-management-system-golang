package handlers

import (
	"net/http"

	"employee-management-system/internal/models"
	"employee-management-system/internal/services"
	"employee-management-system/internal/utils"
)

type DepartmentHandler struct {
	departmentService *services.DepartmentService
}

func NewDepartmentHandler(departmentService *services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{departmentService: departmentService}
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var department models.Department
	if err := utils.DecodeJSON(r, &department); err != nil {
		utils.WriteError(w, err)
		return
	}

	created, err := h.departmentService.Create(r.Context(), &department)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, created)
}

func (h *DepartmentHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	departments, err := h.departmentService.GetAll(r.Context())
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, departments)
}

func (h *DepartmentHandler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	id, err := utils.ParseID(r)
	if err != nil {
		utils.WriteError(w, err)
		return
	}

	result, err := h.departmentService.GetEmployees(r.Context(), id)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, result)
}
