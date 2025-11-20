package main

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func setupInMemoryRepo(existingEmployees []Employee) *InMemoryRepository {
	repo := NewInMemoryRepository()

	for _, employee := range existingEmployees {
		repo.employeeData[employee.ID] = employee
	}

	return repo
}

func TestInMemoryRepository_CreateEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
		},
		{
			ID:         "3",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		emp Employee
	}

	tests := []struct {
		name          string
		args          args
		wantEmployees []Employee
		wantError     error
	}{
		{
			name: "create employee: POS",
			args: args{
				emp: Employee{
					ID:         "90",
					Name:       "abc",
					Phone:      1234567890,
					Department: "Computer",
					Post:       "developer",
					Salary:     100,
					CreatedAt:  time.Date(2000, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2000, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "90",
					Name:       "abc",
					Phone:      1234567890,
					Department: "Computer",
					Post:       "developer",
					Salary:     100,
					CreatedAt:  time.Date(2000, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2000, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: nil,
		},
		{
			name: "employee exists: NEG",
			args: args{
				emp: Employee{
					ID:         "1",
					Name:       "abc",
					Phone:      1234567890,
					Department: "Computer",
					Post:       "developer",
					Salary:     100,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: errDuplicateEmployee,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)

			gotErr := repo.CreateEmployee(tt.args.emp)

			gotEmployees := make([]Employee, 0, len(repo.employeeData))
			for _, employee := range repo.employeeData {
				gotEmployees = append(gotEmployees, employee)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to be equal")
		})
	}
}

func TestInMemoryRepository_ReadEmployees(t *testing.T) {
	tests := []struct {
		name             string
		existingEmployee []Employee
		wantEmployees    []Employee
		wantError        error
	}{
		{
			name: "existing employees: POS",
			existingEmployee: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: nil,
		},
		{
			name:             "no employee exist: POS",
			existingEmployee: []Employee{},
			wantEmployees:    []Employee{},
			wantError:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployee)

			gotEmployees, gotErr := repo.ReadEmployees()

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to be equal")
		})
	}
}

func TestInMemoryRepository_ReadEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
		},
		{
			ID:         "3",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		id string
	}

	tests := []struct {
		name         string
		args         args
		wantEmployee Employee
		wantError    error
	}{
		{
			name: "existing employee: POS",
			args: args{
				id: "1",
			},
			wantEmployee: Employee{
				ID:         "1",
				Name:       "abc",
				Phone:      123,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			},
			wantError: nil,
		},
		{
			name: "employee does not exist: NEG",
			args: args{
				id: "9",
			},
			wantEmployee: Employee{},
			wantError:    errEmployeeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)

			gotEmployee, gotErr := repo.ReadEmployee(tt.args.id)

			assert.Equal(t, tt.wantEmployee, gotEmployee, "expect employees to be equal")
			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to be equal")
		})
	}
}

func TestInMemoryRepository_UpdateEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
		},
		{
			ID:         "3",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		emp Employee
	}

	tests := []struct {
		name         string
		args         args
		wantEmployee Employee
		wantError    error
	}{
		{
			name: "existing employee: POS",
			args: args{
				emp: Employee{
					ID:         "1",
					Name:       "allen",
					Phone:      6789,
					Department: "Computer",
					Post:       "developer",
					Salary:     11111,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployee: Employee{
				ID:         "1",
				Name:       "allen",
				Phone:      6789,
				Department: "Computer",
				Post:       "developer",
				Salary:     11111,
				CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			},
			wantError: nil,
		},
		{
			name: "employee does not exist: NEG",
			args: args{
				emp: Employee{
					ID:         "7",
					Name:       "allen",
					Phone:      6789,
					Department: "Computer",
					Post:       "developer",
					Salary:     11111,
					CreatedAt:  time.Date(2022, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2022, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployee: Employee{},
			wantError:    errEmployeeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)

			gotErr := repo.UpdateEmployee(tt.args.emp)

			gotEmployee := repo.employeeData[tt.args.emp.ID]

			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to be equal")
			assert.Equal(t, tt.wantEmployee, gotEmployee, "expect employee to be equal")
		})
	}
}

func TestInMemoryRepository_DeleteEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
		},
		{
			ID:         "3",
			Name:       "abc",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		id string
	}

	tests := []struct {
		name          string
		args          args
		wantEmployees []Employee
		wantError     error
	}{
		{
			name: "employee exists: POS",
			args: args{
				id: "1",
			},
			wantEmployees: []Employee{
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: nil,
		},
		{
			name: "employee does not exist: NEG",
			args: args{
				id: "9",
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: errEmployeeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)

			gotErr := repo.DeleteEmployee(tt.args.id)

			gotEmployees := make([]Employee, 0, len(repo.employeeData))

			for _, employee := range repo.employeeData {
				gotEmployees = append(gotEmployees, employee)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to be equal")
		})
	}
}
