package main

import "fmt"

type Employee struct {
    ID     int
    Name   string
    Salary int
}

func main() {
    employees := map[int]Employee{
        1: {ID: 1, Name: "Yash", Salary: 50000},
        2: {ID: 2, Name: "Harsh", Salary: 60000},
    }

    emp, exists := employees[3]

    fmt.Println(emp)
    fmt.Println(exists)
}