package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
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

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: map[uint64]Employee{}}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, ok := c.employees[id]; ok {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func Run(sc *bufio.Scanner) {
	c := NewCompany()
	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add Full-time  2. Add Part-time  3. List Employees  0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			fmt.Print("ID: ")
			sc.Scan()
			id, err := strconv.ParseUint(strings.TrimSpace(sc.Text()), 10, 64)
			if err != nil {
				fmt.Println("Invalid ID.")
				continue
			}
			fmt.Print("Name: ")
			sc.Scan()
			name := strings.TrimSpace(sc.Text())
			fmt.Print("Monthly Salary: ")
			sc.Scan()
			salary, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
			if err != nil {
				fmt.Println("Invalid number.")
				continue
			}
			if err := c.AddEmployee(id, FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "2":
			fmt.Print("ID: ")
			sc.Scan()
			id, err := strconv.ParseUint(strings.TrimSpace(sc.Text()), 10, 64)
			if err != nil {
				fmt.Println("Invalid ID.")
				continue
			}
			fmt.Print("Name: ")
			sc.Scan()
			name := strings.TrimSpace(sc.Text())
			fmt.Print("Hourly Rate: ")
			sc.Scan()
			rate, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
			if err != nil {
				fmt.Println("Invalid number.")
				continue
			}
			fmt.Print("Hours Worked: ")
			sc.Scan()
			hours, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
			if err != nil {
				fmt.Println("Invalid number.")
				continue
			}
			if err := c.AddEmployee(id, PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "3":
			c.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
