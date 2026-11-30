package services

import (
	"errors"

	"employee-management-system/models"
	"employee-management-system/storage"
)

type EmployeeService struct {
	Storage *storage.EmployeeStorage
}

func NewEmployeeService(s *storage.EmployeeStorage) *EmployeeService {
	return &EmployeeService{
		Storage: s,
	}
}

func (s *EmployeeService) RegisterEmployee(emp models.Employee) error {
	if emp.ID == "" {
		return errors.New("employee ID cannot be empty")
	}

	if emp.Name == "" {
		return errors.New("employee name cannot be empty")
	}

	if emp.Age < 18 || emp.Age > 65 {
		return errors.New("employee age must be between 18 and 65")
	}

	if emp.MonthlySalary <= 0 {
		return errors.New("monthly salary must be greater than zero")
	}

	if _, exists := s.Storage.Employees[emp.ID]; exists {
		return errors.New("employee ID already exists")
	}

	s.Storage.Employees[emp.ID] = emp

	return nil
}

// GetEmployee retrieves an employee using their ID.
func (s *EmployeeService) GetEmployee(id string) (models.Employee, error) {
	emp, exists := s.Storage.Employees[id]

	if !exists {
		return models.Employee{}, errors.New("employee not found")
	}

	return emp, nil
}

// GetAllEmployees retrieves all registered employees.
func (s *EmployeeService) GetAllEmployees() []models.Employee {
	employees := make([]models.Employee, 0, len(s.Storage.Employees))

	for _, emp := range s.Storage.Employees {
		employees = append(employees, emp)
	}

	return employees
}

// UpdateEmployee updates an existing employee record.
func (s *EmployeeService) UpdateEmployee(emp models.Employee) error {
	if _, exists := s.Storage.Employees[emp.ID]; !exists {
		return errors.New("employee not found")
	}

	if emp.Name == "" {
		return errors.New("employee name cannot be empty")
	}

	if emp.Age < 18 || emp.Age > 65 {
		return errors.New("employee age must be between 18 and 65")
	}

	if emp.MonthlySalary <= 0 {
		return errors.New("monthly salary must be greater than zero")
	}

	s.Storage.Employees[emp.ID] = emp

	return nil
}

// DeleteEmployee removes an employee using their ID.
func (s *EmployeeService) DeleteEmployee(id string) error {
	if _, exists := s.Storage.Employees[id]; !exists {
		return errors.New("employee not found")
	}

	delete(s.Storage.Employees, id)

	return nil
}
