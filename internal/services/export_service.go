package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"employee-management-system/internal/models"
	"employee-management-system/internal/repositories"
)

type ExportService struct {
	exportMu     sync.Mutex
	employeeRepo repositories.EmployeeRepository
	outputDir    string
}

func NewExportService(employeeRepo repositories.EmployeeRepository, outputDir string) *ExportService {
	return &ExportService{
		employeeRepo: employeeRepo,
		outputDir:    outputDir,
	}
}

func (s *ExportService) ExportEmployees(ctx context.Context) (*models.ExportResult, error) {
	s.exportMu.Lock()
	defer s.exportMu.Unlock()

	employees, err := s.employeeRepo.FindAll(ctx, 0)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(s.outputDir, 0755); err != nil {
		return nil, err
	}

	jsonPath := filepath.Join(s.outputDir, "employees.json")
	csvPath := filepath.Join(s.outputDir, "employees.csv")

	result := &models.ExportResult{
		TotalEmployees: len(employees),
		Files:          []string{},
	}
	var errs []error
	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		err := writeJSONFile(jsonPath, employees)

		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, err)
			return
		}
		result.Files = append(result.Files, jsonPath)
	}()

	go func() {
		defer wg.Done()
		err := writeCSVFile(csvPath, employees)

		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, err)
			return
		}
		result.Files = append(result.Files, csvPath)
	}()

	wg.Wait()

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return result, nil
}

func writeJSONFile(filePath string, employees []models.Employee) error {
	content, err := json.MarshalIndent(employees, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, content, 0644)
}

func writeCSVFile(filePath string, employees []models.Employee) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)

	if err := writer.Write([]string{"id", "name", "age", "position", "departmentId", "salary"}); err != nil {
		return err
	}

	for _, employee := range employees {
		row := []string{
			strconv.Itoa(employee.ID),
			employee.Name,
			strconv.Itoa(employee.Age),
			employee.Position,
			strconv.Itoa(employee.DepartmentID),
			strconv.FormatFloat(employee.Salary, 'f', 2, 64),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}
