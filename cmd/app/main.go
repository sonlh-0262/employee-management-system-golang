package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"employee-management-system/internal/handlers"
	"employee-management-system/internal/middleware"
	"employee-management-system/internal/repositories"
	"employee-management-system/internal/services"
)

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal(err)
	}

	employeeRepo, err := repositories.NewEmployeeFileRepository("data/employees.json")
	if err != nil {
		log.Fatal(err)
	}

	departmentRepo, err := repositories.NewDepartmentFileRepository("data/departments.json")
	if err != nil {
		log.Fatal(err)
	}

	employeeService := services.NewEmployeeService(employeeRepo, departmentRepo)
	departmentService := services.NewDepartmentService(departmentRepo, employeeRepo)
	exportService := services.NewExportService(employeeRepo, "exports")

	employeeHandler := handlers.NewEmployeeHandler(employeeService, exportService)
	departmentHandler := handlers.NewDepartmentHandler(departmentService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /employees", employeeHandler.Create)
	mux.HandleFunc("GET /employees", employeeHandler.List)
	mux.HandleFunc("GET /employees/search", employeeHandler.Search)
	mux.HandleFunc("POST /employees/export", employeeHandler.Export)
	mux.HandleFunc("GET /employees/{id}", employeeHandler.GetByID)
	mux.HandleFunc("PUT /employees/{id}", employeeHandler.Update)
	mux.HandleFunc("DELETE /employees/{id}", employeeHandler.Delete)

	mux.HandleFunc("POST /departments", departmentHandler.Create)
	mux.HandleFunc("GET /departments", departmentHandler.GetAll)
	mux.HandleFunc("GET /departments/{id}/employees", departmentHandler.GetEmployees)

	var handler http.Handler = mux
	handler = middleware.Timeout(handler, 5*time.Second)
	handler = middleware.BasicAuth(handler)
	handler = middleware.Logging(handler)
	handler = middleware.Recover(handler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
