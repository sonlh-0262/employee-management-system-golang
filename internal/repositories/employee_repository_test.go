package repositories

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"employee-management-system/internal/models"
)

func TestEmployeeRepositorySaveAndLoad(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "employees.json")
	ctx := context.Background()

	repo, err := NewEmployeeFileRepository(filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	repo.Create(ctx, &models.Employee{Name: "A", Age: 20, Position: "Dev", DepartmentID: 1, Salary: 1000})
	repo.Create(ctx, &models.Employee{Name: "B", Age: 25, Position: "QA", DepartmentID: 2, Salary: 1200})

	reloaded, err := NewEmployeeFileRepository(filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	employee, err := reloaded.FindByID(ctx, 2)
	if err != nil || employee.Name != "B" {
		t.Fatalf("expected employee B, got %+v, err %v", employee, err)
	}

	newEmployee := &models.Employee{Name: "C", Age: 30, Position: "PM", DepartmentID: 1, Salary: 2000}
	reloaded.Create(ctx, newEmployee)
	if newEmployee.ID != 3 {
		t.Fatalf("expected id 3, got %d", newEmployee.ID)
	}

	if err := reloaded.Delete(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := reloaded.FindByID(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestEmployeeRepositoryConcurrentCreate(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "employees.json")
	ctx := context.Background()

	repo, err := NewEmployeeFileRepository(filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			repo.Create(ctx, &models.Employee{Name: "A", Age: 20, Position: "Dev", DepartmentID: 1, Salary: 1000})
		}()
	}
	wg.Wait()

	employees, err := repo.FindAll(ctx, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(employees) != 50 {
		t.Fatalf("expected 50 employees, got %d", len(employees))
	}

	ids := map[int]bool{}
	for _, employee := range employees {
		if ids[employee.ID] {
			t.Fatalf("duplicate id %d", employee.ID)
		}
		ids[employee.ID] = true
	}
}

func TestEmployeeRepositoryContextCanceled(t *testing.T) {
	repo, err := NewEmployeeFileRepository(filepath.Join(t.TempDir(), "employees.json"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repo.FindAll(ctx, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
