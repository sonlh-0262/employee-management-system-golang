package services

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"employee-management-system/internal/models"
	"employee-management-system/internal/utils"
)

func setupEmployeeService() *EmployeeService {
	departmentRepo := newMockDepartmentRepo()
	departmentRepo.Create(context.Background(), &models.Department{Name: "Engineering"})
	return NewEmployeeService(newMockEmployeeRepo(), departmentRepo)
}

func newEmployee(name string) *models.Employee {
	return &models.Employee{
		Name:         name,
		Age:          28,
		Position:     "Backend Engineer",
		DepartmentID: 1,
		Salary:       2000,
	}
}

func assertAppError(t *testing.T, err error, expectedCode int) {
	t.Helper()
	var appErr *utils.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	if appErr.Code != expectedCode {
		t.Fatalf("expected code %d, got %d", expectedCode, appErr.Code)
	}
}

func TestCreateEmployeeSuccess(t *testing.T) {
	service := setupEmployeeService()

	employee, err := service.Create(context.Background(), newEmployee("Nguyen Van A"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if employee.ID != 1 {
		t.Fatalf("expected id 1, got %d", employee.ID)
	}
}

func TestCreateEmployeeInvalidData(t *testing.T) {
	service := setupEmployeeService()

	invalidAge := newEmployee("Nguyen Van A")
	invalidAge.Age = 0
	_, err := service.Create(context.Background(), invalidAge)
	assertAppError(t, err, http.StatusBadRequest)

	invalidSalary := newEmployee("Nguyen Van A")
	invalidSalary.Salary = -1
	_, err = service.Create(context.Background(), invalidSalary)
	assertAppError(t, err, http.StatusBadRequest)
}

func TestCreateEmployeeDepartmentNotExist(t *testing.T) {
	service := setupEmployeeService()

	employee := newEmployee("Nguyen Van A")
	employee.DepartmentID = 99
	_, err := service.Create(context.Background(), employee)
	assertAppError(t, err, http.StatusUnprocessableEntity)
}

func TestGetEmployeeNotFound(t *testing.T) {
	service := setupEmployeeService()

	_, err := service.GetByID(context.Background(), 100)
	assertAppError(t, err, http.StatusNotFound)
}

func TestListEmployeesPagination(t *testing.T) {
	service := setupEmployeeService()
	for i := 0; i < 5; i++ {
		service.Create(context.Background(), newEmployee("Employee"))
	}

	result, err := service.List(context.Background(), 0, 2, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCount != 5 {
		t.Fatalf("expected total 5, got %d", result.TotalCount)
	}
	if len(result.Employees) != 2 || result.Employees[0].ID != 3 {
		t.Fatalf("wrong page data: %+v", result.Employees)
	}

	result, err = service.List(context.Background(), 0, 10, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Employees) != 0 {
		t.Fatalf("expected empty page, got %d", len(result.Employees))
	}

	_, err = service.List(context.Background(), 0, 0, 0)
	assertAppError(t, err, http.StatusBadRequest)
}

func TestUpdateEmployeePartial(t *testing.T) {
	service := setupEmployeeService()
	service.Create(context.Background(), newEmployee("Nguyen Van A"))

	newSalary := 3000.0
	updated, err := service.Update(context.Background(), 1, models.UpdateEmployeeRequest{Salary: &newSalary})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Salary != 3000 || updated.Name != "Nguyen Van A" {
		t.Fatalf("wrong updated data: %+v", updated)
	}
}

func TestDeleteEmployee(t *testing.T) {
	service := setupEmployeeService()
	service.Create(context.Background(), newEmployee("Nguyen Van A"))

	if err := service.Delete(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := service.Delete(context.Background(), 1)
	assertAppError(t, err, http.StatusNotFound)
}

func TestSearchEmployees(t *testing.T) {
	service := setupEmployeeService()
	service.Create(context.Background(), newEmployee("Nguyen Van An"))
	tester := newEmployee("Le Thi B")
	tester.Position = "Tester"
	service.Create(context.Background(), tester)

	result, err := service.Search(context.Background(), "an")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCount != 1 {
		t.Fatalf("expected 1 result, got %d", result.TotalCount)
	}

	result, err = service.Search(context.Background(), "tester")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCount != 1 {
		t.Fatalf("expected 1 result, got %d", result.TotalCount)
	}

	_, err = service.Search(context.Background(), "")
	assertAppError(t, err, http.StatusBadRequest)
}
