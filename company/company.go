package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-time] ID: %d, Name: %s, Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}
func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-time] ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked)
}

type company struct {
	employees map[uint64]Employee
}

func NewCompany() *company {
	return &company{employees: map[uint64]Employee{}}
}

func (c *company) AddEmployee(id uint64, e Employee) error {
	if _, ok := c.employees[id]; ok {
		return fmt.Errorf("Employee with ID %d already exists.", id)
	}
	c.employees[id] = e
	return nil
}

func (c *company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}
