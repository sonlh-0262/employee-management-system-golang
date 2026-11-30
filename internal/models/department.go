package models

type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type DepartmentEmployeesResponse struct {
	Department Department `json:"department"`
	TotalCount int        `json:"totalCount"`
	Employees  []Employee `json:"employees"`
}
