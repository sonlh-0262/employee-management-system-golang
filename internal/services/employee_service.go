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

const maxLimit = 100

type EmployeeService struct {
	employeeRepo   repositories.EmployeeRepository
	departmentRepo repositories.DepartmentRepository
}

func NewEmployeeService(employeeRepo repositories.EmployeeRepository, departmentRepo repositories.DepartmentRepository) *EmployeeService {
	return &EmployeeService{
		employeeRepo:   employeeRepo,
		departmentRepo: departmentRepo,
	}
}

func (s *EmployeeService) Create(ctx context.Context, employee *models.Employee) (*models.Employee, error) {
	employee.Name = strings.TrimSpace(employee.Name)
	employee.Position = strings.TrimSpace(employee.Position)

	if err := s.validate(ctx, employee); err != nil {
		return nil, err
	}

	if err := s.employeeRepo.Create(ctx, employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *EmployeeService) GetByID(ctx context.Context, id int) (*models.Employee, error) {
	employee, err := s.employeeRepo.FindByID(ctx, id)
	if err != nil {
		return nil, employeeError(err)
	}
	return employee, nil
}

func (s *EmployeeService) List(ctx context.Context, departmentID, limit, offset int) (*models.EmployeeListResponse, error) {
	if limit <= 0 || limit > maxLimit {
		return nil, utils.NewAppError(http.StatusBadRequest, "Limit must be between 1 and 100")
	}
	if offset < 0 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Offset must not be negative")
	}
	if departmentID < 0 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Invalid departmentId")
	}

	employees, err := s.employeeRepo.FindAll(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	total := len(employees)
	start := offset
	if start > total {
		start = total
	}
	end := offset + limit
	if end > total {
		end = total
	}

	return &models.EmployeeListResponse{
		TotalCount: total,
		Employees:  employees[start:end],
	}, nil
}

func (s *EmployeeService) Search(ctx context.Context, keyword string) (*models.EmployeeListResponse, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Keyword is required")
	}

	employees, err := s.employeeRepo.Search(ctx, keyword)
	if err != nil {
		return nil, err
	}

	return &models.EmployeeListResponse{
		TotalCount: len(employees),
		Employees:  employees,
	}, nil
}

func (s *EmployeeService) Update(ctx context.Context, id int, req models.UpdateEmployeeRequest) (*models.Employee, error) {
	employee, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		employee.Name = strings.TrimSpace(*req.Name)
	}
	if req.Age != nil {
		employee.Age = *req.Age
	}
	if req.Position != nil {
		employee.Position = strings.TrimSpace(*req.Position)
	}
	if req.DepartmentID != nil {
		employee.DepartmentID = *req.DepartmentID
	}
	if req.Salary != nil {
		employee.Salary = *req.Salary
	}

	if err := s.validate(ctx, employee); err != nil {
		return nil, err
	}

	if err := s.employeeRepo.Update(ctx, employee); err != nil {
		return nil, employeeError(err)
	}
	return employee, nil
}

func (s *EmployeeService) Delete(ctx context.Context, id int) error {
	if err := s.employeeRepo.Delete(ctx, id); err != nil {
		return employeeError(err)
	}
	return nil
}

func (s *EmployeeService) validate(ctx context.Context, employee *models.Employee) error {
	if employee.Name == "" {
		return utils.NewAppError(http.StatusBadRequest, "Name is required")
	}
	if employee.Age <= 0 {
		return utils.NewAppError(http.StatusBadRequest, "Age must be greater than 0")
	}
	if employee.Position == "" {
		return utils.NewAppError(http.StatusBadRequest, "Position is required")
	}
	if employee.Salary <= 0 {
		return utils.NewAppError(http.StatusBadRequest, "Salary must be greater than 0")
	}
	if employee.DepartmentID <= 0 {
		return utils.NewAppError(http.StatusBadRequest, "DepartmentId is required")
	}

	_, err := s.departmentRepo.FindByID(ctx, employee.DepartmentID)
	if errors.Is(err, repositories.ErrNotFound) {
		return utils.NewAppError(http.StatusUnprocessableEntity, "Department does not exist")
	}
	return err
}

func employeeError(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return utils.NewAppError(http.StatusNotFound, "Employee not found")
	}
	return err
}
