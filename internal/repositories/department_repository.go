package repositories

import (
	"context"
	"strings"
	"sync"

	"employee-management-system/internal/models"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *models.Department) error
	FindAll(ctx context.Context) ([]models.Department, error)
	FindByID(ctx context.Context, id int) (*models.Department, error)
	FindByName(ctx context.Context, name string) (*models.Department, error)
}

type departmentFileRepository struct {
	mu          sync.RWMutex
	filePath    string
	departments []models.Department
	nextID      int
}

func NewDepartmentFileRepository(filePath string) (DepartmentRepository, error) {
	repo := &departmentFileRepository{
		filePath:    filePath,
		departments: []models.Department{},
		nextID:      1,
	}

	if err := loadFromFile(filePath, &repo.departments); err != nil {
		return nil, err
	}

	for _, department := range repo.departments {
		if department.ID >= repo.nextID {
			repo.nextID = department.ID + 1
		}
	}
	return repo, nil
}

func (r *departmentFileRepository) Create(ctx context.Context, department *models.Department) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	department.ID = r.nextID
	newList := append(r.departments, *department)
	if err := saveToFile(r.filePath, newList); err != nil {
		return err
	}

	r.departments = newList
	r.nextID++
	return nil
}

func (r *departmentFileRepository) FindAll(ctx context.Context) ([]models.Department, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Department, len(r.departments))
	copy(result, r.departments)
	return result, nil
}

func (r *departmentFileRepository) FindByID(ctx context.Context, id int) (*models.Department, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, department := range r.departments {
		if department.ID == id {
			return &department, nil
		}
	}
	return nil, ErrNotFound
}

func (r *departmentFileRepository) FindByName(ctx context.Context, name string) (*models.Department, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, department := range r.departments {
		if strings.EqualFold(department.Name, name) {
			return &department, nil
		}
	}
	return nil, ErrNotFound
}
