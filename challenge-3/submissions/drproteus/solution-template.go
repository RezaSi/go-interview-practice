package main

import "fmt"

type Employee struct {
	ID     int
	Name   string
	Age    int
	Salary float64
}

type Manager struct {
	Employees []Employee
}

func (m *Manager) AddEmployee(e Employee) {
	m.Employees = append(m.Employees, e)
}

func (m *Manager) RemoveEmployee(id int) {
	idx := m.getEmployeeIndex(id)
	if idx < 0 {
		return
	}
	m.Employees = append(m.Employees[:idx], m.Employees[idx+1:]...)
}

func (m *Manager) GetAverageSalary() float64 {
	count := len(m.Employees)
	if count < 1 {
		return 0.0
	}
	var total float64
	for _, employee := range m.Employees {
		total += employee.Salary
	}
	return total / float64(count)
}

func (m *Manager) getEmployeeIndex(id int) int {
	var i int
	for i = range len(m.Employees) {
		if m.Employees[i].ID == id {
			return i
		}
	}
	return -1
}

func (m *Manager) FindEmployeeByID(id int) *Employee {
	idx := m.getEmployeeIndex(id)
	if idx > -1 {
		return &m.Employees[idx]
	}
	return nil
}

func main() {
	manager := Manager{}
	manager.AddEmployee(Employee{ID: 1, Name: "Alice", Age: 30, Salary: 70000})
	manager.AddEmployee(Employee{ID: 2, Name: "Bob", Age: 25, Salary: 65000})
	manager.RemoveEmployee(1)
	averageSalary := manager.GetAverageSalary()
	employee := manager.FindEmployeeByID(2)

	fmt.Printf("Average Salary: %f\n", averageSalary)
	if employee != nil {
		fmt.Printf("Employee found: %+v\n", *employee)
	}
}
