package main

import "fmt"

type Employee struct {
    ID     int
    Name   string
    Salary int
}

func GetSalary() (int, error) {
    return 0, fmt.Errorf("salary not found")
}

func main() {
    employees := map[int]Employee{
        1: {ID: 1, Name: "Yash", Salary: 50000},
        2: {ID: 2, Name: "Harsh", Salary: 60000},
    }

    emp, exists := employees[3]

	salary, err := GetSalary()

    if err != nil {
        fmt.Println("Error occurred")
    }

    fmt.Println(salary)

    fmt.Println(emp)
    fmt.Println(exists)
}