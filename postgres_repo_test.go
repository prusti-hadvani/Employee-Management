package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
)

func setupPostgresRepo(t *testing.T, existingEmployees []Employee) (*bun.DB, *PostgresRepository) {
	db, err := connectPostgresDB("localhost", 5432, "postgres", "password", "postgres")
	if err != nil {
		t.Fatal("fail to connect database:", err)
	}

	t.Cleanup(func() {
		t.Log("db connection closed:", db.Close())
	})

	if _, err := db.NewTruncateTable().Table("employees").Exec(context.Background()); err != nil {
		t.Fatal("fail to truncate table data :", err)
	}

	if existingEmployees != nil {
		if _, err := db.NewInsert().Model(&existingEmployees).Exec(context.Background()); err != nil {
			t.Fatal("failed insert employees:", err)
		}
	}

	repo := NewPostgresRepository(db)

	return db, repo
}

func TestPostgresRepository_CreateEmployee(t *testing.T) {
	type args struct {
		employee Employee
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantEmployees     []Employee
		wantError         error
	}{
		{
			name: "employee exist :NEG",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "raju",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "raju",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "raju",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
					UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
				},
			},
			wantError: errDuplicateEmployee,
		},
		{
			name: "successful create Employee :POS",
			args: args{
				employee: Employee{
					ID:         "99",
					Name:       "karan",
					Phone:      1234567890,
					Department: "it",
					Post:       "eng",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "99",
					Name:       "karan",
					Phone:      1234567890,
					Department: "it",
					Post:       "eng",
					Salary:     123,
					CreatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
					UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
				},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, repo := setupPostgresRepo(t, tt.existingEmployees)

			gotError := repo.CreateEmployee(tt.args.employee)

			var gotEmployees []Employee
			if err := db.NewSelect().Table("employees").Scan(context.Background(), &gotEmployees); err != nil {
				t.Log("failed get employees", err)
			}

			assert.ErrorIs(t, gotError, tt.wantError, "expect error to be equal")
			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
		})
	}
}

func TestPostgresRepository_ReadEmployees(t *testing.T) {
	tests := []struct {
		name              string
		existingEmployees []Employee
		wantEmployees     []Employee
		wantError         error
	}{
		{
			name:          "no employee exist :POS",
			wantEmployees: []Employee{},
			wantError:     nil,
		},
		{
			name: "existing employee :POS",
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "sita",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
				{
					ID:         "2",
					Name:       "raj",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "ram",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "sita",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
					UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
				},
				{
					ID:         "2",
					Name:       "raj",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, time.March, 6, 4, 53, 23, 3000, time.UTC),
					UpdatedAt:  time.Date(2004, time.March, 6, 4, 53, 23, 3000, time.UTC),
				},
				{
					ID:         "3",
					Name:       "ram",
					Phone:      1234567890,
					Department: "it",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, time.April, 6, 6, 53, 23, 3000, time.UTC),
					UpdatedAt:  time.Date(2002, time.April, 6, 6, 53, 23, 3000, time.UTC),
				},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, repo := setupPostgresRepo(t, tt.existingEmployees)

			gotEmployees, gotError := repo.ReadEmployees()

			assert.ErrorIs(t, gotError, tt.wantError, "expect error to match")
			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
		})
	}
}

func TestPostgresRepository_ReadEmployee(t *testing.T) {
	type args struct {
		id string
	}
	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantEmployee      Employee
		wantError         error
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "67",
			},
			wantEmployee: Employee{},
			wantError:    errEmployeeNotFound,
		},
		{
			name: "successful to get employee :POS",
			args: args{
				id: "2",
			},
			existingEmployees: []Employee{
				{
					ID:         "2",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			wantEmployee: Employee{
				ID:         "2",
				Name:       "abc",
				Phone:      123,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
				UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
			},
			wantError: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, repo := setupPostgresRepo(t, tt.existingEmployees)
			gotEmployee, gotErr := repo.ReadEmployee(tt.args.id)
			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to match")
			assert.Equal(t, tt.wantEmployee, gotEmployee, "expect employee to be equal")
		})
	}
}

func TestPostgresRepository_UpdateEmployee(t *testing.T) {
	type args struct {
		employee Employee
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantEmployee      Employee
		wantError         error
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				employee: Employee{
					ID:         "5678",
					Name:       "allen",
					Phone:      1234656789,
					Department: "Computer",
					Post:       "developer",
					Salary:     11111,
					CreatedAt:  time.Date(2021, 06, 04, 06, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 04, 06, 00, 20, 3000, time.Local),
				},
			},
			wantEmployee: Employee{},
			wantError:    errEmployeeNotFound,
		},
		{
			name: "successful update employee :POS",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "allen",
					Phone:      1234656789,
					Department: "Computer",
					Post:       "developer",
					Salary:     11111,
					CreatedAt:  time.Date(2020, 06, 06, 05, 00, 20, 4000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2020, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2020, 06, 06, 05, 00, 20, 3000, time.Local),
				},
			},
			wantEmployee: Employee{
				ID:         "1",
				Name:       "allen",
				Phone:      1234656789,
				Department: "Computer",
				Post:       "developer",
				Salary:     11111,
				CreatedAt:  time.Date(2020, time.June, 5, 23, 30, 20, 3000, time.UTC),
				UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, repo := setupPostgresRepo(t, tt.existingEmployees)

			gotErr := repo.UpdateEmployee(tt.args.employee)

			var gotEmployee Employee
			if err := db.NewSelect().Table("employees").Where("id = ?", tt.args.employee.ID).Scan(context.Background(), &gotEmployee); err != nil {
				t.Log("fail to get updated employee", err)
			}

			assert.ErrorIs(t, gotErr, tt.wantError, "expect error to match")
			assert.Equal(t, tt.wantEmployee, gotEmployee, "expect employee to be equal")
		})
	}
}

func TestPostgresRepository_DeleteEmployee(t *testing.T) {
	type args struct {
		id string
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantEmployees     []Employee
		wantError         error
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "9",
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 05, 00, 20, 3000, time.Local),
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
					CreatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
					UpdatedAt:  time.Date(2021, time.June, 5, 23, 30, 20, 3000, time.UTC),
				},
			},
			wantError: errEmployeeNotFound,
		},
		{
			name: "successful delete emplyoee :POS",
			args: args{
				id: "2",
			},
			existingEmployees: []Employee{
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
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, time.April, 6, 6, 53, 23, 3000, time.UTC),
					UpdatedAt:  time.Date(2002, time.April, 6, 6, 53, 23, 3000, time.UTC),
				},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, repo := setupPostgresRepo(t, tt.existingEmployees)

			gotError := repo.DeleteEmployee(tt.args.id)

			var gotEmployees []Employee
			if err := db.NewSelect().Table("employees").Scan(context.Background(), &gotEmployees); err != nil {
				t.Log("fail to get all employee", err)
			}

			assert.ErrorIs(t, gotError, tt.wantError, "expect error to match")
			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
		})
	}
}
