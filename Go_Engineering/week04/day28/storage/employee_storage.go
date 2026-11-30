package storage

import "employee-management-system/models"

type EmployeeStorage struct {
	Employees map[string]models.Employee
}

func NewEmployeeStorage() *EmployeeStorage {
	return &EmployeeStorage{
		Employees: make(map[string]models.Employee),
	}
}
