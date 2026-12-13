package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	Name   string
	Salary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s, full time, salary: %.2f", e.Name, e.Salary)
}

type PartTimeEmployee struct {
	Name  string
	Score float64
	Hours float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s, part time, pay: %.2f", e.Name, e.Score*e.Hours)
}

type Company struct {
	Employees map[uint32]Employee
}

func (c *Company) AddEmployee(id uint32, e Employee) {
	if _, ok := c.Employees[id]; ok {
		fmt.Println("This ID already exists")
		return
	}
	c.Employees[id] = e
}

func (c *Company) ListEmployees() {
	for id, e := range c.Employees {
		fmt.Println(id, e.GetDetails())
	}
}
