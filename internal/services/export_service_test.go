package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"employee-management-system/internal/models"
)

func TestExportEmployees(t *testing.T) {
	employeeRepo := newMockEmployeeRepo()
	employeeRepo.Create(context.Background(), &models.Employee{Name: "A", Age: 20, Position: "Dev", DepartmentID: 1, Salary: 1000})
	employeeRepo.Create(context.Background(), &models.Employee{Name: "B", Age: 30, Position: "QA", DepartmentID: 1, Salary: 1500})

	outputDir := t.TempDir()
	service := NewExportService(employeeRepo, outputDir)

	result, err := service.ExportEmployees(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalEmployees != 2 || len(result.Files) != 2 {
		t.Fatalf("wrong result: %+v", result)
	}

	for _, name := range []string{"employees.json", "employees.csv"} {
		if _, err := os.Stat(filepath.Join(outputDir, name)); err != nil {
			t.Fatalf("file %s not created: %v", name, err)
		}
	}
}
