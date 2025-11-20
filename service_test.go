package main

import (
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type testSubscriber struct {
	name   string
	events []EmployeeChangeEvent
}

func (subcriber *testSubscriber) Update(employeeChangeEvent EmployeeChangeEvent) {
	subcriber.events = append(subcriber.events, employeeChangeEvent)
}

func TestEmployeeServiceImpl_CreateEmployee(t *testing.T) {
	type args struct {
		employee Employee
	}

	tests := []struct {
		name                 string
		args                 args
		existingEmployees    []Employee
		shouldSubscribe      bool
		wantEmployees        []Employee
		wantNotification     []EmployeeChangeEvent
		wantNotificationCall int
		wantProblems         []string
		wantError            error
	}{
		{
			name: "empty id :NEG",
			args: args{
				employee: Employee{
					ID:         "",
					Name:       "allen",
					Phone:      4564564566,
					Department: "science",
					Post:       "chemist",
					Salary:     122,
				},
			},
			shouldSubscribe: true,
			wantEmployees:   []Employee{},
			wantProblems:    []string{problemEmptyId},
			wantError:       nil,
		},
		{
			name: "empty name :NEG",
			args: args{
				employee: Employee{
					ID:         "11",
					Name:       "",
					Phone:      1231231233,
					Department: "computer",
					Post:       "engineer",
					Salary:     122,
				},
			},
			shouldSubscribe: true,
			wantEmployees:   []Employee{},
			wantProblems:    []string{problemEmptyName},
			wantError:       nil,
		},
		{
			name: "should fail when phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: Employee{
					ID:         "11",
					Name:       "allen",
					Phone:      1234,
					Department: "it",
					Post:       "developer",
					Salary:     3000,
				},
			},
			shouldSubscribe: true,
			wantEmployees:   []Employee{},
			wantProblems:    []string{problemPhoneFormat},
			wantError:       nil,
		},
		{
			name: "should fail when empty id,empty name and phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: Employee{
					ID:         "",
					Name:       "",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
				},
			},
			shouldSubscribe: true,
			wantEmployees:   []Employee{},
			wantProblems:    []string{problemEmptyId, problemEmptyName, problemPhoneFormat},
			wantError:       nil,
		},
		{
			name: "employee exists :NEG",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
				},
			},
			shouldSubscribe: true,
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
					CreatedAt:  time.Date(2024, 06, 06, 01, 23, 12, 443, time.Local),
					UpdatedAt:  time.Date(2024, 06, 06, 01, 23, 12, 443, time.Local),
				},
			},
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
					CreatedAt:  time.Date(2024, 06, 06, 01, 23, 12, 443, time.Local),
					UpdatedAt:  time.Date(2024, 06, 06, 01, 23, 12, 443, time.Local),
				},
			},
			wantProblems: nil,
			wantError:    errDuplicateEmployee,
		},
		{
			name: "successful create employee :POS",
			args: args{
				employee: Employee{
					ID:         "2",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
				},
			},
			shouldSubscribe: true,
			wantEmployees: []Employee{
				{
					ID:         "2",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     122,
				},
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType: ChangeEventTypeCreate,
					Employee: &Employee{
						ID:         "2",
						Name:       "allen",
						Phone:      1234567890,
						Department: "computer",
						Post:       "developer",
						Salary:     122,
					},
				},
			},
			wantNotificationCall: 1,
			wantProblems:         nil,
			wantError:            nil,
		},
		{
			name: "suceessful subscription and send notification :POS",
			args: args{
				employee: Employee{
					ID:         "6",
					Name:       "karan",
					Phone:      1234567899,
					Department: "IT",
					Post:       "engineer",
					Salary:     1234,
				},
			},
			shouldSubscribe: true,
			wantEmployees: []Employee{
				{
					ID:         "6",
					Name:       "karan",
					Phone:      1234567899,
					Department: "IT",
					Post:       "engineer",
					Salary:     1234,
				},
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType: "create",
					Employee: &Employee{
						ID:         "6",
						Name:       "karan",
						Phone:      1234567899,
						Department: "IT",
						Post:       "engineer",
						Salary:     1234,
					},
				},
			},
			wantNotificationCall: 1,
			wantProblems:         nil,
			wantError:            nil,
		},
		{
			name: "don`t have subscription and don`t send notification:POS",
			args: args{
				employee: Employee{
					ID:         "3",
					Name:       "gita",
					Phone:      1234567899,
					Department: "IT",
					Post:       "designer",
					Salary:     1234,
				},
			},
			shouldSubscribe: false,
			wantEmployees: []Employee{
				{
					ID:         "3",
					Name:       "gita",
					Phone:      1234567899,
					Department: "IT",
					Post:       "designer",
					Salary:     1234,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
			},
			wantProblems: nil,
			wantError:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)

			subscriber := &testSubscriber{}

			if tt.shouldSubscribe {
				svc.Subscribe(subscriber)
			}

			startTime := time.Now()

			gotError := svc.CreateEmployee(tt.args.employee)

			endTime := time.Now()

			gotEmployees := make([]Employee, 0, len(repo.employeeData))
			for _, employee := range repo.employeeData {
				gotEmployees = append(gotEmployees, employee)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			if tt.wantProblems != nil {
				var validationErr *ValidationError

				if errors.As(gotError, &validationErr) {
					assert.Equal(t, tt.wantProblems, validationErr.problems, "expect validation problem to match")
				} else {
					t.Error("expect validation error, got:", gotError)
				}
			} else {
				assert.ErrorIs(t, gotError, tt.wantError, "expect error to match")
			}

			for idx, wantEmployee := range tt.wantEmployees {
				gotEmployee := gotEmployees[idx]

				if gotEmployee.ID == tt.args.employee.ID && tt.wantError == nil {
					assertEqualEmployee(t, wantEmployee, gotEmployee)
					assert.WithinRangef(t, gotEmployee.CreatedAt, startTime, endTime, "expect createdat time be within range")
					assert.WithinRangef(t, gotEmployee.UpdatedAt, startTime, endTime, "expect updatedat time be within range")
					assert.Equal(t, gotEmployee.CreatedAt, gotEmployee.UpdatedAt, "expect createdat and updatedat timestamp to be equal")
				} else {
					assert.Equal(t, wantEmployee, gotEmployee, "expect createdat time to be equal")
				}
			}

			assert.Len(t, subscriber.events, len(tt.wantNotification), "expect exact event count")

			for idx, wantEvent := range tt.wantNotification {
				gotEvent := subscriber.events[idx]
				assertEmployeeChangeEvent(t, wantEvent, gotEvent, startTime, endTime)
			}
		})
	}
}

func TestEmployeeServiceImpl_ReadEmployees(t *testing.T) {
	tests := []struct {
		name              string
		existingEmployees []Employee
		wantEmployees     []Employee
		wantError         bool
	}{
		{
			name: "existing employee :POS",
			existingEmployees: []Employee{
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
					CreatedAt:  time.Date(2000, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2000, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2006, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2006, 06, 06, 12, 23, 23, 3999, time.Local),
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
					CreatedAt:  time.Date(2000, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2000, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "3",
					Name:       "abc",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2006, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2006, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: false,
		},
		{
			name:              "no employee exist :POS",
			existingEmployees: []Employee{},
			wantEmployees:     []Employee{},
			wantError:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)

			gotEmployees, gotError := svc.ReadEmployees()

			if tt.wantError {
				assert.Error(t, gotError)
			} else {
				assert.NoError(t, gotError)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employees to be equal")
		})
	}
}

func TestEmployeeServiceImpl_ReadEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "allen",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "allex",
			Phone:      123,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 06, 04, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2004, 06, 04, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		id string
	}

	tests := []struct {
		testName     string
		args         args
		wantEmployee Employee
		wantError    error
	}{
		{
			testName: "employee does not exist: NEG",
			args: args{
				id: "6",
			},
			wantEmployee: Employee{},
			wantError:    errEmployeeNotFound,
		},
		{
			testName: "existing employee: POS",
			args: args{
				id: "1",
			},
			wantEmployee: Employee{
				ID:         "1",
				Name:       "allen",
				Phone:      123,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)
			svc := NewEmployeeServiceImpl(repo)

			gotEmployee, gotError := svc.ReadEmployee(tt.args.id)

			assert.ErrorIs(t, gotError, tt.wantError, "expect error to be equal")
			assert.Equal(t, tt.wantEmployee, gotEmployee, "expect employee to be equal")
		})
	}
}

func TestEmployeeServiceImpl_UpdateEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "allen",
			Phone:      1234567890,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
			UpdatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
		},
		{
			ID:         "2",
			Name:       "raj",
			Phone:      1234567890,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2003, 06, 06, 07, 34, 12, 6789, time.Local),
			UpdatedAt:  time.Date(2003, 06, 06, 07, 34, 12, 6789, time.Local),
		},
	}

	type args struct {
		employee Employee
	}

	tests := []struct {
		name                 string
		args                 args
		shouldSubscribe      bool
		wantEmployee         Employee
		wantNotification     []EmployeeChangeEvent
		wantNotificationCall int
		wantProblems         []string
		wantError            error
	}{
		{
			name: "empty id :NEG",
			args: args{
				employee: Employee{
					ID:         "",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee:    Employee{},
			wantProblems:    []string{problemEmptyId},
			wantError:       nil,
		},
		{
			name: "empty name :NEG",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee: Employee{
				ID:         "1",
				Name:       "allen",
				Phone:      1234567890,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
				UpdatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
			},
			wantProblems: []string{problemEmptyName},
			wantError:    nil,
		},
		{
			name: "should fail when phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "allen",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee: Employee{
				ID:         "1",
				Name:       "allen",
				Phone:      1234567890,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
				UpdatedAt:  time.Date(2004, 04, 06, 02, 34, 12, 1234, time.Local),
			},
			wantProblems: []string{problemPhoneFormat},
			wantError:    nil,
		},
		{
			name: "should fail when empty id,empty name and phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: Employee{
					ID:         "",
					Name:       "",
					Phone:      123,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee:    Employee{},
			wantProblems:    []string{problemEmptyId, problemEmptyName, problemPhoneFormat},
			wantError:       nil,
		},
		{
			name: "employee not found :NEG",
			args: args{
				employee: Employee{
					ID:         "7",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee:    Employee{},
			wantProblems:    nil,
			wantError:       errEmployeeNotFound,
		},
		{
			name: "successful update :POS",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "ela",
					Phone:      1234567890,
					Department: "computer",
					Post:       "engineer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee: Employee{
				ID:         "1",
				Name:       "ela",
				Phone:      1234567890,
				Department: "computer",
				Post:       "engineer",
				Salary:     123,
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType: ChangeEventTypeUpdate,
					Employee: &Employee{
						ID:         "1",
						Name:       "ela",
						Phone:      1234567890,
						Department: "computer",
						Post:       "engineer",
						Salary:     123,
					},
				},
			},
			wantNotificationCall: 1,
			wantProblems:         nil,
			wantError:            nil,
		},
		{
			name: "successful subscription and send notification :POS",
			args: args{
				employee: Employee{
					ID:         "1",
					Name:       "ramesh",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: true,
			wantEmployee: Employee{
				ID:         "1",
				Name:       "ramesh",
				Phone:      1234567890,
				Department: "computer",
				Post:       "developer",
				Salary:     123,
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType: "update",
					Employee: &Employee{
						ID:         "1",
						Name:       "ramesh",
						Phone:      1234567890,
						Department: "computer",
						Post:       "developer",
						Salary:     123,
					},
				},
			},
			wantNotificationCall: 1,
			wantProblems:         nil,
			wantError:            nil,
		},
		{
			name: "don`t have subscription and don`t send notification :POS",
			args: args{
				employee: Employee{
					ID:         "2",
					Name:       "janak",
					Phone:      1234567890,
					Department: "IT",
					Post:       "developer",
					Salary:     123,
				},
			},
			shouldSubscribe: false,
			wantEmployee: Employee{
				ID:         "2",
				Name:       "janak",
				Phone:      1234567890,
				Department: "IT",
				Post:       "developer",
				Salary:     123,
				CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
			},
			wantProblems: nil,
			wantError:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)
			svc := NewEmployeeServiceImpl(repo)

			subscriber := &testSubscriber{}

			if tt.shouldSubscribe {
				svc.Subscribe(subscriber)
			}
			startTime := time.Now()

			gotError := svc.UpdateEmployee(tt.args.employee)

			endTime := time.Now()

			gotEmployee := repo.employeeData[tt.args.employee.ID]

			var validationError *ValidationError

			if tt.wantProblems != nil {
				if errors.As(gotError, &validationError) {
					assert.Equal(t, tt.wantProblems, validationError.problems, "expect validation problem to match")
				} else {
					t.Error("expect validation error, got :", gotError)
				}
			} else {
				assert.ErrorIs(t, gotError, tt.wantError, "expect error to be match")
			}

			assertEqualEmployee(t, tt.wantEmployee, gotEmployee)

			if tt.wantError == nil && len(tt.wantProblems) == 0 {
				assert.WithinRange(t, gotEmployee.UpdatedAt, startTime, endTime, "expect updatedAt time be within range")
			} else {
				assert.Equal(t, gotEmployee.CreatedAt, gotEmployee.UpdatedAt, "expect createdat and updatedat time to be equal")
			}

			for idx, wantEvent := range tt.wantNotification {
				gotEvent := subscriber.events[idx]
				assertEmployeeChangeEvent(t, wantEvent, gotEvent, startTime, endTime)
			}
		})
	}
}

func TestEmployeeServiceImpl_DeleteEmployee(t *testing.T) {
	var existingEmployees = []Employee{
		{
			ID:         "1",
			Name:       "ela",
			Phone:      122303549459,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
		{
			ID:         "2",
			Name:       "allen",
			Phone:      1234567890,
			Department: "computer",
			Post:       "developer",
			Salary:     123,
			CreatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	type args struct {
		id string
	}

	tests := []struct {
		name                 string
		args                 args
		shouldSubscribe      bool
		wantEmployees        []Employee
		wantNotification     []EmployeeChangeEvent
		wantNotificationCall int
		wantError            error
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "112",
			},
			shouldSubscribe: true,
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ela",
					Phone:      122303549459,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: errEmployeeNotFound,
		},
		{
			name: "successful delete :POS",
			args: args{
				id: "1",
			},
			shouldSubscribe: true,
			wantEmployees: []Employee{
				{
					ID:         "2",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType:  ChangeEventTypeDelete,
					EmployeeID: "1",
				},
			},
			wantNotificationCall: 1,
			wantError:            nil,
		},
		{
			name: "successful subscription and send notification :POS",
			args: args{
				id: "2",
			},
			shouldSubscribe: true,
			wantEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ela",
					Phone:      122303549459,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantNotification: []EmployeeChangeEvent{
				{
					EventType:  "delete",
					EmployeeID: "2",
				},
			},
			wantNotificationCall: 1,
			wantError:            nil,
		},
		{
			name: "don`t have subscription and don`t send notification :POS",
			args: args{
				id: "1",
			},
			shouldSubscribe: false,
			wantEmployees: []Employee{
				{
					ID:         "2",
					Name:       "allen",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2003, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(existingEmployees)
			svc := NewEmployeeServiceImpl(repo)

			subscriber := &testSubscriber{}

			if tt.shouldSubscribe {
				svc.Subscribe(subscriber)
			}

			gotError := svc.DeleteEmployee(tt.args.id)

			gotEmployees := make([]Employee, 0, len(repo.employeeData))
			for _, employee := range repo.employeeData {
				gotEmployees = append(gotEmployees, employee)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.ErrorIs(t, gotError, tt.wantError, "expect error to be equal")
			assert.Equal(t, tt.wantEmployees, gotEmployees, "expect employee to be equal")
			assert.Equal(t, tt.wantNotificationCall, len(subscriber.events), "expect notification call to be equal")
		})
	}
}

func TestEmployeeServiceImpl_Subscribe(t *testing.T) {
	svc := NewEmployeeServiceImpl(nil)

	abcSubscriber := &testSubscriber{
		name: "abc",
	}

	svc.Subscribe(abcSubscriber)

	wantSubscribers := []Subscriber{abcSubscriber}

	assert.Equal(t, wantSubscribers, svc.subscribers, "expect subscribers to be equal")
}

func TestEmployeeServiceImpl_UnSubscribe(t *testing.T) {
	svc := NewEmployeeServiceImpl(nil)

	allenSubscriber := &testSubscriber{
		name: "allen",
	}

	ramSubscriber := &testSubscriber{
		name: "ram",
	}

	svc.Subscribe(allenSubscriber)
	svc.Subscribe(ramSubscriber)

	svc.Unsubscribe(allenSubscriber)

	wantSubscribers := []Subscriber{ramSubscriber}

	assert.Equal(t, wantSubscribers, svc.subscribers, "expect subscribers to be equal")
}

func assertEqualEmployee(t *testing.T, wantEmployee, gotEmployee Employee) {
	assert.Equal(t, wantEmployee.ID, gotEmployee.ID, "expect employee id to match")
	assert.Equal(t, wantEmployee.Name, gotEmployee.Name, "expect employee name to match")
	assert.Equal(t, wantEmployee.Phone, gotEmployee.Phone, "expect employee phone to match")
	assert.Equal(t, wantEmployee.Department, gotEmployee.Department, "expect employee department to match")
	assert.Equal(t, wantEmployee.Post, gotEmployee.Post, "expect job profile to match")
	assert.Equal(t, wantEmployee.Salary, gotEmployee.Salary, "expect employee salary to match")
}

func assertEmployeeChangeEvent(t *testing.T, wantEvent, gotEvent EmployeeChangeEvent, startTime, endTime time.Time) {
	assert.Equal(t, wantEvent.EventType, gotEvent.EventType, "expect eventType to match")

	switch wantEvent.EventType {
	case ChangeEventTypeCreate:
		assertEqualEmployee(t, *wantEvent.Employee, *gotEvent.Employee)
		assert.Zero(t, gotEvent.EmployeeID, "expect employee id to be nil")
		assert.WithinRange(t, gotEvent.Employee.CreatedAt, startTime, endTime, "expect createdat time be within range")
		assert.WithinRange(t, gotEvent.Employee.UpdatedAt, startTime, endTime, "expect updatedAt time be within range")
		assert.Equal(t, gotEvent.Employee.CreatedAt, gotEvent.Employee.UpdatedAt, "expect createdat and updatedat timestamp to be equal")

	case ChangeEventTypeUpdate:
		assertEqualEmployee(t, *wantEvent.Employee, *gotEvent.Employee)
		assert.Zero(t, gotEvent.EmployeeID, "expect employee id to be nil")
		assert.WithinRange(t, gotEvent.Employee.UpdatedAt, startTime, endTime, "expect updatedAt time be within range")

	case ChangeEventTypeDelete:
		assert.Nil(t, gotEvent.Employee)
		assert.Equal(t, wantEvent.EmployeeID, gotEvent.EmployeeID, "expect employee id to match")
		assert.WithinRange(t, gotEvent.Employee.CreatedAt, startTime, endTime, "expect createdat time be within range")
		assert.WithinRange(t, gotEvent.Employee.UpdatedAt, startTime, endTime, "expect updatedAt time be within range")
	}
}
