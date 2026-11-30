package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"employee-management-system/internal/models"
	"employee-management-system/internal/repositories"
	"employee-management-system/internal/utils"
)

type DepartmentService struct {
	departmentRepo repositories.DepartmentRepository
	employeeRepo   repositories.EmployeeRepository
}

func NewDepartmentService(departmentRepo repositories.DepartmentRepository, employeeRepo repositories.EmployeeRepository) *DepartmentService {
	return &DepartmentService{
		departmentRepo: departmentRepo,
		employeeRepo:   employeeRepo,
	}
}

func (s *DepartmentService) Create(ctx context.Context, department *models.Department) (*models.Department, error) {
	department.Name = strings.TrimSpace(department.Name)
	if department.Name == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Department name is required")
	}

	_, err := s.departmentRepo.FindByName(ctx, department.Name)
	if err == nil {
		return nil, utils.NewAppError(http.StatusConflict, "Department name already exists")
	}
	if !errors.Is(err, repositories.ErrNotFound) {
		return nil, err
	}

	if err := s.departmentRepo.Create(ctx, department); err != nil {
		return nil, err
	}
	return department, nil
}

func (s *DepartmentService) GetAll(ctx context.Context) ([]models.Department, error) {
	return s.departmentRepo.FindAll(ctx)
}

func (s *DepartmentService) GetEmployees(ctx context.Context, departmentID int) (*models.DepartmentEmployeesResponse, error) {
	department, err := s.departmentRepo.FindByID(ctx, departmentID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, utils.NewAppError(http.StatusNotFound, "Department not found")
	}
	if err != nil {
		return nil, err
	}

	employees, err := s.employeeRepo.FindAll(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	return &models.DepartmentEmployeesResponse{
		Department: *department,
		TotalCount: len(employees),
		Employees:  employees,
	}, nil
}
