package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Salary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-time Employee: ID=%d, Name=%s, Salary=%.2f",
		e.ID, e.Name, e.Salary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-time Employee: ID=%d, Name=%s, Hourly Rate=%.2f, Hours Worked=%.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked,
	)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() {
	for id, employee := range c.Employees {
		fmt.Printf("ID: %d | %s\n", id, employee.GetDetails())
	}
}

func RunCompany() {
	company := NewCompany()

	employee1 := FullTimeEmployee{
		ID:     1,
		Name:   "Uldanay",
		Salary: 300000,
	}

	employee2 := PartTimeEmployee{
		ID:          2,
		Name:        "Aruzhan",
		HourlyRate:  2000,
		HoursWorked: 40,
	}

	company.AddEmployee(1, employee1)
	company.AddEmployee(2, employee2)

	fmt.Println("\n=== Company Employees ===")
	company.ListEmployees()
}
