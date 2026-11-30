package repositories

import (
	"context"
	"strings"
	"sync"

	"employee-management-system/internal/models"
)

type EmployeeRepository interface {
	Create(ctx context.Context, employee *models.Employee) error
	FindByID(ctx context.Context, id int) (*models.Employee, error)
	FindAll(ctx context.Context, departmentID int) ([]models.Employee, error)
	Search(ctx context.Context, keyword string) ([]models.Employee, error)
	Update(ctx context.Context, employee *models.Employee) error
	Delete(ctx context.Context, id int) error
}

type employeeFileRepository struct {
	mu        sync.RWMutex
	filePath  string
	employees []models.Employee
	nextID    int
}

func NewEmployeeFileRepository(filePath string) (EmployeeRepository, error) {
	repo := &employeeFileRepository{
		filePath:  filePath,
		employees: []models.Employee{},
		nextID:    1,
	}

	if err := loadFromFile(filePath, &repo.employees); err != nil {
		return nil, err
	}

	for _, employee := range repo.employees {
		if employee.ID >= repo.nextID {
			repo.nextID = employee.ID + 1
		}
	}
	return repo, nil
}

func (r *employeeFileRepository) Create(ctx context.Context, employee *models.Employee) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	employee.ID = r.nextID
	newList := append(r.employees, *employee)
	if err := saveToFile(r.filePath, newList); err != nil {
		return err
	}

	r.employees = newList
	r.nextID++
	return nil
}

func (r *employeeFileRepository) FindByID(ctx context.Context, id int) (*models.Employee, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	index := r.findIndex(id)
	if index == -1 {
		return nil, ErrNotFound
	}

	employee := r.employees[index]
	return &employee, nil
}

func (r *employeeFileRepository) FindAll(ctx context.Context, departmentID int) ([]models.Employee, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := []models.Employee{}
	for _, employee := range r.employees {
		if departmentID == 0 || employee.DepartmentID == departmentID {
			result = append(result, employee)
		}
	}
	return result, nil
}

func (r *employeeFileRepository) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	keyword = strings.ToLower(keyword)
	result := []models.Employee{}
	for _, employee := range r.employees {
		name := strings.ToLower(employee.Name)
		position := strings.ToLower(employee.Position)
		if strings.Contains(name, keyword) || strings.Contains(position, keyword) {
			result = append(result, employee)
		}
	}
	return result, nil
}

func (r *employeeFileRepository) Update(ctx context.Context, employee *models.Employee) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	index := r.findIndex(employee.ID)
	if index == -1 {
		return ErrNotFound
	}

	newList := make([]models.Employee, len(r.employees))
	copy(newList, r.employees)
	newList[index] = *employee

	if err := saveToFile(r.filePath, newList); err != nil {
		return err
	}

	r.employees = newList
	return nil
}

func (r *employeeFileRepository) Delete(ctx context.Context, id int) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	index := r.findIndex(id)
	if index == -1 {
		return ErrNotFound
	}

	newList := make([]models.Employee, 0, len(r.employees)-1)
	newList = append(newList, r.employees[:index]...)
	newList = append(newList, r.employees[index+1:]...)

	if err := saveToFile(r.filePath, newList); err != nil {
		return err
	}

	r.employees = newList
	return nil
}

func (r *employeeFileRepository) findIndex(id int) int {
	for i, employee := range r.employees {
		if employee.ID == id {
			return i
		}
	}
	return -1
}
