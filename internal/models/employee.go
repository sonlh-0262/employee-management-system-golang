package models

type Employee struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Age          int     `json:"age"`
	Position     string  `json:"position"`
	DepartmentID int     `json:"departmentId"`
	Salary       float64 `json:"salary"`
}

type UpdateEmployeeRequest struct {
	Name         *string  `json:"name"`
	Age          *int     `json:"age"`
	Position     *string  `json:"position"`
	DepartmentID *int     `json:"departmentId"`
	Salary       *float64 `json:"salary"`
}

type EmployeeListResponse struct {
	TotalCount int        `json:"totalCount"`
	Employees  []Employee `json:"employees"`
}

type ExportResult struct {
	TotalEmployees int      `json:"totalEmployees"`
	Files          []string `json:"files"`
}
