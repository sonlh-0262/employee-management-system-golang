package services

import (
	"context"
	"strings"

	"employee-management-system/internal/models"
	"employee-management-system/internal/repositories"
)

type mockEmployeeRepo struct {
	employees []models.Employee
	nextID    int
}

func newMockEmployeeRepo() *mockEmployeeRepo {
	return &mockEmployeeRepo{employees: []models.Employee{}, nextID: 1}
}

func (m *mockEmployeeRepo) Create(ctx context.Context, employee *models.Employee) error {
	employee.ID = m.nextID
	m.nextID++
	m.employees = append(m.employees, *employee)
	return nil
}

func (m *mockEmployeeRepo) FindByID(ctx context.Context, id int) (*models.Employee, error) {
	for _, employee := range m.employees {
		if employee.ID == id {
			return &employee, nil
		}
	}
	return nil, repositories.ErrNotFound
}

func (m *mockEmployeeRepo) FindAll(ctx context.Context, departmentID int) ([]models.Employee, error) {
	result := []models.Employee{}
	for _, employee := range m.employees {
		if departmentID == 0 || employee.DepartmentID == departmentID {
			result = append(result, employee)
		}
	}
	return result, nil
}

func (m *mockEmployeeRepo) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	result := []models.Employee{}
	for _, employee := range m.employees {
		if strings.Contains(strings.ToLower(employee.Name), strings.ToLower(keyword)) ||
			strings.Contains(strings.ToLower(employee.Position), strings.ToLower(keyword)) {
			result = append(result, employee)
		}
	}
	return result, nil
}

func (m *mockEmployeeRepo) Update(ctx context.Context, employee *models.Employee) error {
	for i := range m.employees {
		if m.employees[i].ID == employee.ID {
			m.employees[i] = *employee
			return nil
		}
	}
	return repositories.ErrNotFound
}

func (m *mockEmployeeRepo) Delete(ctx context.Context, id int) error {
	for i := range m.employees {
		if m.employees[i].ID == id {
			m.employees = append(m.employees[:i], m.employees[i+1:]...)
			return nil
		}
	}
	return repositories.ErrNotFound
}

type mockDepartmentRepo struct {
	departments []models.Department
	nextID      int
}

func newMockDepartmentRepo() *mockDepartmentRepo {
	return &mockDepartmentRepo{departments: []models.Department{}, nextID: 1}
}

func (m *mockDepartmentRepo) Create(ctx context.Context, department *models.Department) error {
	department.ID = m.nextID
	m.nextID++
	m.departments = append(m.departments, *department)
	return nil
}

func (m *mockDepartmentRepo) FindAll(ctx context.Context) ([]models.Department, error) {
	return m.departments, nil
}

func (m *mockDepartmentRepo) FindByID(ctx context.Context, id int) (*models.Department, error) {
	for _, department := range m.departments {
		if department.ID == id {
			return &department, nil
		}
	}
	return nil, repositories.ErrNotFound
}

func (m *mockDepartmentRepo) FindByName(ctx context.Context, name string) (*models.Department, error) {
	for _, department := range m.departments {
		if strings.EqualFold(department.Name, name) {
			return &department, nil
		}
	}
	return nil, repositories.ErrNotFound
}
