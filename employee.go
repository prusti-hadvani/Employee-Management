package main

import (
	"fmt"
	"strconv"
	"time"
)

type Employee struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Phone      int       `json:"phone"`
	Department string    `json:"department"`
	Post       string    `json:"post"`
	Salary     int       `json:"salary"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type ValidationError struct {
	problems []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid employee: %v", e.problems)
}

var problemEmptyId string = "id should have atleast 1 character"
var problemEmptyName string = "name should have atleast 1 character"
var problemPhoneFormat string = "phone number should have between 10 to 12 digits"

func validateEmployee(employee Employee) error {
	var problems []string

	if employee.ID == "" {
		problems = append(problems, problemEmptyId)
	}

	if employee.Name == "" {
		problems = append(problems, problemEmptyName)
	}

	if employee.Phone < 0 || len(strconv.Itoa(employee.Phone)) < 10 || len(strconv.Itoa(employee.Phone)) > 12 {
		problems = append(problems, problemPhoneFormat)
	}

	if len(problems) > 0 {
		return &ValidationError{problems: problems}
	}
	return nil
}
