package services

import (
	"context"
	"net/http"
	"testing"

	"employee-management-system/internal/models"
)

func TestCreateDepartment(t *testing.T) {
	service := NewDepartmentService(newMockDepartmentRepo(), newMockEmployeeRepo())

	department, err := service.Create(context.Background(), &models.Department{Name: "Engineering"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if department.ID != 1 {
		t.Fatalf("expected id 1, got %d", department.ID)
	}

	_, err = service.Create(context.Background(), &models.Department{Name: "engineering"})
	assertAppError(t, err, http.StatusConflict)

	_, err = service.Create(context.Background(), &models.Department{Name: "  "})
	assertAppError(t, err, http.StatusBadRequest)
}

func TestGetDepartmentEmployees(t *testing.T) {
	departmentRepo := newMockDepartmentRepo()
	employeeRepo := newMockEmployeeRepo()
	departmentRepo.Create(context.Background(), &models.Department{Name: "Engineering"})
	departmentRepo.Create(context.Background(), &models.Department{Name: "HR"})
	employeeRepo.Create(context.Background(), &models.Employee{Name: "A", DepartmentID: 1})
	employeeRepo.Create(context.Background(), &models.Employee{Name: "B", DepartmentID: 2})

	service := NewDepartmentService(departmentRepo, employeeRepo)

	result, err := service.GetEmployees(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCount != 1 || result.Employees[0].Name != "A" {
		t.Fatalf("wrong result: %+v", result)
	}

	_, err = service.GetEmployees(context.Background(), 99)
	assertAppError(t, err, http.StatusNotFound)
}
