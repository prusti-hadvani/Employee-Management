package main

import "errors"

var errDuplicateEmployee error = errors.New("employee exists")
var errEmployeeNotFound error = errors.New("employee not found")

type EmployeeRepository interface {
	CreateEmployee(emp Employee) error
	ReadEmployees() ([]Employee, error)
	ReadEmployee(id string) (Employee, error)
	UpdateEmployee(emp Employee) error
	DeleteEmployee(id string) error
}

type InMemoryRepository struct {
	employeeData map[string]Employee
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{employeeData: make(map[string]Employee)}
}

func (repo *InMemoryRepository) CreateEmployee(emp Employee) error {
	if _, exists := repo.employeeData[emp.ID]; exists {
		return errDuplicateEmployee
	}

	repo.employeeData[emp.ID] = emp
	return nil
}

func (repo *InMemoryRepository) ReadEmployees() ([]Employee, error) {
	employees := make([]Employee, 0)

	for _, value := range repo.employeeData {
		employees = append(employees, value)
	}

	return employees, nil
}

func (repo *InMemoryRepository) ReadEmployee(id string) (Employee, error) {
	employee, exists := repo.employeeData[id]
	if !exists {
		return Employee{}, errEmployeeNotFound
	}

	return employee, nil
}

func (repo *InMemoryRepository) UpdateEmployee(emp Employee) error {
	employee, exists := repo.employeeData[emp.ID]
	if !exists {
		return errEmployeeNotFound
	}

	emp.CreatedAt = employee.CreatedAt
	repo.employeeData[emp.ID] = emp

	return nil
}

func (repo *InMemoryRepository) DeleteEmployee(id string) error {
	if _, exists := repo.employeeData[id]; !exists {
		return errEmployeeNotFound
	}
	delete(repo.employeeData, id)

	return nil
}
