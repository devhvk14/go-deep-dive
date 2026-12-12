package main

import (
	"errors"
	"fmt"
)

type Employee struct {
	ID     int
	Name   string
	Salary float64
}

type EmployeeRepository struct {
	employees map[int]Employee
}

func NewEmployeeRepository() *EmployeeRepository {
	return &EmployeeRepository{
		employees: map[int]Employee{
			1: {ID: 1, Name: "Yash", Salary: 650000},
			2: {ID: 2, Name: "Harsh", Salary: 500000},
		},
	}
}

func (r *EmployeeRepository) GetEmployee(id int) (Employee, error) {
	employee, exists := r.employees[id]

	if !exists {
		return Employee{}, fmt.Errorf(
			"GetEmployee: %w",
			ErrNotFound,
		)
	}

	return employee, nil
}

func employeeRepositoryExample() {
	repo := NewEmployeeRepository()

	employee, err := repo.GetEmployee(1)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Employee:", employee)

	_, err = repo.GetEmployee(10)

	if errors.Is(err, ErrNotFound) {
		fmt.Println("Employee does not exist")
	}
}