package model

type User struct {
	UID          string // loginid
	Name         string // lastname
	Email        string
	DepartmentID string
	EmployeeNo   string
	Active       bool
}