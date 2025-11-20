package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
)

func TestHttpTransport_CreateEmployee(t *testing.T) {
	type args struct {
		employee string
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantStatusCode    int
		wantResponse      string
	}{
		{
			name: "invalid json input :NEG",
			args: args{
				employee: `
				{
					id:"1",
					name:"allex",
					phone:7765434398,
					department:"computer",
					post:"tester",
					salary:324,
				}
			`},
			wantStatusCode: http.StatusBadRequest,
			wantResponse:   `{"messages":["invalid json"]}`,
		},
		{
			name: "existing employee :NEG",
			args: args{
				employee: `
				{
					"id":"2",
					"name":"allex",
					"phone":7765434398,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			existingEmployees: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusConflict,
			wantResponse:   `{"messages":["employee exists"]}`,
		},
		{
			name: "empty id :NEG",
			args: args{
				employee: `{
					"id":         "",
					"name":       "ella",
					"phone":      1234567890,
					"department": "computer",
					"post":       "tester",
					"salary":     324
				}`,
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["id should have atleast 1 character"]
			}`,
		},
		{
			name: "empty name :NEG",
			args: args{
				employee: `{
					"id":         "3",
					"name":       "",
					"phone":      1234567809,
					"department": "computer",
					"post":       "tester",
					"salary":     324
				}`,
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["name should have atleast 1 character"]
			}`,
		},
		{
			name: "should fail when phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: `{
					"id":         "3",
					"name":       "ella",
					"phone":      43,
					"department": "computer",
					"post":       "tester",
					"salary":     324
				}`,
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["phone number should have between 10 to 12 digits"]
			}`,
		},
		{
			name: "should fail when empty id,empty name and phone number is not between 10 and 12 digits :NEG",
			args: args{
				employee: `{
					"id":         "",
					"name":       "",
					"phone":      43,
					"department": "computer",
					"post":       "tester",
					"salary":     324
				}`,
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages":["id should have atleast 1 character","name should have atleast 1 character","phone number should have between 10 to 12 digits"]
			}`,
		},
		{
			name: "successful create employee :POS",
			args: args{
				employee: `
				{
					"id":"2",
					"name":"allex",
					"phone":7765434398,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			wantStatusCode: http.StatusCreated,
			wantResponse:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)
			transport := NewHttpTransport(svc)
			router := setupRouter(transport)

			requestBody := strings.NewReader(tt.args.employee)

			responseRecorder := httptest.NewRecorder()
			request := httptest.NewRequest("POST", "http://127.0.0.1:8000/api/employees", requestBody)

			router.ServeHTTP(responseRecorder, request)

			body := responseRecorder.Body.String()

			assert.Equal(t, tt.wantStatusCode, responseRecorder.Code, "expect status code to match")

			if tt.wantResponse != "" {
				assert.JSONEq(t, tt.wantResponse, string(body), "expect response to be equal")
			} else {
				assert.Empty(t, body, "expect empty response")
			}
		})
	}
}

func TestHttpTransport_ReadEmployees(t *testing.T) {
	tests := []struct {
		name              string
		existingEmployees []Employee
		wantStatusCode    int
		wantResponse      string
	}{
		{
			name: "successful read all employees :POS",
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ella",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "ella",
					Phone:      1234567890,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantStatusCode: http.StatusOK,
			wantResponse: `
			[
				{
					"id":"1",
					"name":"ella",
					"phone":1234567890,
					"department":"computer",
					"post":"developer",
					"salary":123,
					"createdAt":"2004-03-06T10:23:23.000003999+05:30",
					"updatedAt":"2004-03-06T10:23:23.000003999+05:30"
				},
				{
					"id":"2",
					"name":"ella",
					"phone":1234567890,
					"department":"computer",
					"post":"developer",
					"salary":123,
					"createdAt":"2002-04-06T12:23:23.000003999+05:30",
					"updatedAt":"2002-04-06T12:23:23.000003999+05:30"
				}
			]`,
		},
		{
			name:              "no employee exists :POS",
			existingEmployees: nil,
			wantStatusCode:    http.StatusOK,
			wantResponse:      `[]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)
			transport := NewHttpTransport(svc)
			router := setupRouter(transport)

			responseRecorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", "http://127.0.0.1:8000/api/employees", nil)

			router.ServeHTTP(responseRecorder, request)

			body, err := io.ReadAll(responseRecorder.Body)
			if err != nil {
				t.Fatal("error in read response body in read employees", err)
			}

			assert.Equal(t, tt.wantStatusCode, responseRecorder.Code, "expect status code to match")
			assert.JSONEq(t, tt.wantResponse, string(body), "expect response to be equal")
		},
		)
	}
}

func TestHttpTransport_ReadEmployee(t *testing.T) {
	type args struct {
		id string
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantStatusCode    int
		wantResponse      string
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "6",
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ram",
					Phone:      7765434398,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantStatusCode: http.StatusNotFound,
			wantResponse:   `{"messages":["employee not found"]}`,
		},
		{
			name: "successfull get employee :POS",
			args: args{
				id: "1",
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ram",
					Phone:      7765434398,
					Department: "computer",
					Post:       "developer",
					Salary:     123,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantStatusCode: http.StatusOK,
			wantResponse: `{
				"id":         "1",
				"name":       "ram",
				"phone":      7765434398,
				"department": "computer",
				"post":       "developer",
				"salary":     123,
				"createdAt":"2021-06-06T12:23:23.000003999+05:30",
				"updatedAt":"2021-06-06T12:23:23.000003999+05:30"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)
			transport := NewHttpTransport(svc)
			router := setupRouter(transport)

			responseRecorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:8000/api/employees/%s", tt.args.id), nil)

			router.ServeHTTP(responseRecorder, request)

			body, err := io.ReadAll(responseRecorder.Body)
			if err != nil {
				t.Fatal("error in read response body in read employee", err)
			}

			assert.Equal(t, tt.wantStatusCode, responseRecorder.Code, "expect status code to match")
			assert.JSONEq(t, tt.wantResponse, string(body), "expect response to be equal")
		})
	}
}

func TestHttpTransport_UpdateEmployee(t *testing.T) {
	type args struct {
		id       string
		employee string
	}

	tests := []struct {
		name             string
		args             args
		existingEmployee []Employee
		wantStatusCode   int
		wantResponse     string
	}{
		{
			name: "invalid json input :NEG",
			args: args{
				id: "1",
				employee: `
				{
					id:"1",
					name:"allex",
					phone:7765434398,
					department:"computer",
					post:"tester",
					salary:324,
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "1",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse:   `{"messages":["invalid json"]}`,
		},
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "2",
				employee: `
				{
					"id":"5",
					"name":"allex",
					"phone":7765434398,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusNotFound,
			wantResponse:   `{"messages":["employee not found"]}`,
		},
		{
			name: "empty name :NEG",
			args: args{
				id: "2",
				employee: `
				{
					"id":"2",
					"name":"",
					"phone":7765434398,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["name should have atleast 1 character"]
			}`,
		},
		{
			name: "should fail when phone nuber is not between 10 and 12 digits :NEG",
			args: args{
				id: "2",
				employee: `
				{
					"id":"2",
					"name":"allex",
					"phone":456,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["phone number should have between 10 to 12 digits"]
			}`,
		},
		{
			name: "should fail when empty id,empty name and phone number is not between 10 and 12 digits :NEG",
			args: args{
				id: "2",
				employee: `{
					"id":"",
					"name":"",
					"phone":456,
					"department":"computer",
					"post":"tester",
					"salary":324
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      24,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusBadRequest,
			wantResponse: `{
				"messages": ["id should have atleast 1 character", "name should have atleast 1 character","phone number should have between 10 to 12 digits"]
			}`,
		},
		{
			name: "successful update employee :POS",
			args: args{
				id: "2",
				employee: `
				{
					"id":"2",
					"name":"allen",
					"phone":7563839532,
					"department":"computer",
					"post":"tester",
					"salary":5677
				}`,
			},
			existingEmployee: []Employee{
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
				},
			},
			wantStatusCode: http.StatusOK,
			wantResponse:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployee)
			svc := NewEmployeeServiceImpl(repo)
			transport := NewHttpTransport(svc)
			router := setupRouter(transport)

			requestBody := strings.NewReader(tt.args.employee)

			responseRecorder := httptest.NewRecorder()
			request := httptest.NewRequest("PUT", fmt.Sprintf("http://127.0.0.1:8000/api/employees/%s", tt.args.id), requestBody)

			router.ServeHTTP(responseRecorder, request)

			body := responseRecorder.Body.String()

			assert.Equal(t, tt.wantStatusCode, responseRecorder.Code, "expect status code to match")
			if tt.wantResponse != "" {
				assert.JSONEq(t, tt.wantResponse, string(body), "expect response to be equal")
			} else {
				assert.Empty(t, body, "expect empty response")
			}
		})
	}
}

func TestHttpTransport_DeleteEmployee(t *testing.T) {
	type args struct {
		id string
	}

	tests := []struct {
		name              string
		args              args
		existingEmployees []Employee
		wantEmployee      []Employee
		wantStatusCode    int
		wantResponse      string
	}{
		{
			name: "employee does not exist :NEG",
			args: args{
				id: "7",
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ella",
					Phone:      3322445566,
					Department: "computer",
					Post:       "engineer",
					Salary:     111,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
			},
			wantEmployee: []Employee{
				{
					ID:         "1",
					Name:       "ella",
					Phone:      3322445566,
					Department: "computer",
					Post:       "engineer",
					Salary:     111,
					CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
			},
			wantStatusCode: http.StatusNotFound,
			wantResponse:   `{"messages":["employee not found"]}`,
		},
		{
			name: "successful delete employee :POS",
			args: args{
				id: "2",
			},
			existingEmployees: []Employee{
				{
					ID:         "1",
					Name:       "ella",
					Phone:      3322445566,
					Department: "computer",
					Post:       "engineer",
					Salary:     111,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
				{
					ID:         "2",
					Name:       "allex",
					Phone:      7765434398,
					Department: "computer",
					Post:       "tester",
					Salary:     324,
					CreatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2002, 04, 06, 12, 23, 23, 3999, time.Local),
				},
			},
			wantEmployee: []Employee{
				{
					ID:         "1",
					Name:       "ella",
					Phone:      3322445566,
					Department: "computer",
					Post:       "engineer",
					Salary:     111,
					CreatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
					UpdatedAt:  time.Date(2004, 03, 06, 10, 23, 23, 3999, time.Local),
				},
			},
			wantStatusCode: http.StatusOK,
			wantResponse:   `{"messages":["successfully employee delete"]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupInMemoryRepo(tt.existingEmployees)
			svc := NewEmployeeServiceImpl(repo)
			transport := NewHttpTransport(svc)
			router := setupRouter(transport)

			responseRecorder := httptest.NewRecorder()
			request := httptest.NewRequest("DELETE", fmt.Sprintf("http://127.0.0.1:8000/api/employees/%s", tt.args.id), nil)

			router.ServeHTTP(responseRecorder, request)

			body, err := io.ReadAll(responseRecorder.Body)
			if err != nil {
				t.Fatal("error in read response body in update employee", err)
			}

			gotEmployees := make([]Employee, 0, len(repo.employeeData))
			for _, employee := range repo.employeeData {
				gotEmployees = append(gotEmployees, employee)
			}

			sort.SliceStable(gotEmployees, func(i, j int) bool {
				return gotEmployees[i].ID < gotEmployees[j].ID
			})

			assert.Equal(t, tt.wantStatusCode, responseRecorder.Code, "expect status code to match")
			assert.JSONEq(t, tt.wantResponse, string(body), "expect response to be equal")
			assert.Equal(t, tt.wantEmployee, gotEmployees, "expect employee to be equal")
		})
	}
}

func TestHttpTransport_HandleWebsocketConn_CreateEmployee(t *testing.T) {
	repo := setupInMemoryRepo(nil)
	svc := NewEmployeeServiceImpl(repo)
	transport := NewHttpTransport(svc)
	router := setupRouter(transport)

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
	})

	addr := server.Listener.Addr()

	wsURL := fmt.Sprintf("ws://%s/api/ws", addr)
	wsConn, response, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal("could not connect to websocket server: ", err)
	}

	t.Cleanup(func() {
		t.Log("closing websocket connection :", wsConn.Close())
	})

	assert.Equal(t, 101, response.StatusCode, "expect response code to be equal")

	requestBody := strings.NewReader(`{
		"id":"2",
		"name":"allex",
		"phone":7765434398,
		"department":"computer",
		"post":"tester",
		"salary":324
	}`)

	httpURL := fmt.Sprintf("http://%s/api/employees", addr)

	startTime := time.Now()

	httpResponse, err := http.Post(httpURL, "", requestBody)

	endTime := time.Now()

	if err != nil {
		t.Fatal("error in create new request", err)
	}

	assert.Equal(t, http.StatusCreated, httpResponse.StatusCode, "expect status code to match")

	messageType, message, err := wsConn.ReadMessage()
	if err != nil {
		t.Fatal("unable to read message", err)
	}
	assert.Equal(t, websocket.TextMessage, messageType, "expect text message from websocket conn")

	wantEvent := EmployeeChangeEvent{
		EventType: "create",
		Employee: &Employee{
			ID:         "2",
			Name:       "allex",
			Phone:      7765434398,
			Department: "computer",
			Post:       "tester",
			Salary:     324,
		},
	}

	var gotEvent EmployeeChangeEvent
	if err := json.Unmarshal(message, &gotEvent); err != nil {
		t.Fatal("fail to unmarshal notification:", err)
	}

	assertEmployeeChangeEvent(t, wantEvent, gotEvent, startTime, endTime)
}

func TestHttpTransport_HandleWebsocketConn_UpdateEmployee(t *testing.T) {
	existingEmployees := []Employee{
		{
			ID:         "1",
			Name:       "allen",
			Phone:      1234543211,
			Department: "it",
			Post:       "engineer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	repo := setupInMemoryRepo(existingEmployees)
	svc := NewEmployeeServiceImpl(repo)
	transport := NewHttpTransport(svc)
	router := setupRouter(transport)

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
	})

	addr := server.Listener.Addr()

	wsURL := fmt.Sprintf("ws://%s/api/ws", addr)
	wsConn, wsResponse, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal("could not connect to websocket server", err)
	}

	t.Cleanup(func() {
		t.Log("closing websocket connection :", wsConn.Close())
	})

	assert.Equal(t, 101, wsResponse.StatusCode, "expect websocket response code to be equal")

	requestBody := strings.NewReader(`{
		"id":"1",
		"name":"rio",
		"phone":1233456789,
        "department":"it",
		"post":"tester",
		"salary":1234
	}`)

	httpURL := fmt.Sprintf("http://%s/api/employees/1", addr)

	request, err := http.NewRequest(http.MethodPut, httpURL, requestBody)
	if err != nil {
		t.Fatal("error in create new request", err)
	}

	client := &http.Client{}

	startTime := time.Now()

	httpResponse, err := client.Do(request)
	if err != nil {
		t.Fatal("fail update employee", err)
	}

	endTime := time.Now()

	assert.Equal(t, http.StatusOK, httpResponse.StatusCode, "expect http status code to be equal")

	messageType, message, err := wsConn.ReadMessage()
	if err != nil {
		t.Fatal("fail to read websocket message", err)
	}
	assert.Equal(t, websocket.TextMessage, messageType, "expect text message from websocket conn")

	wantEvent := EmployeeChangeEvent{
		EventType: "update",
		Employee: &Employee{
			ID:         "1",
			Name:       "rio",
			Phone:      1233456789,
			Department: "it",
			Post:       "tester",
			Salary:     1234,
		},
	}

	var gotEvent EmployeeChangeEvent
	if err := json.Unmarshal(message, &gotEvent); err != nil {
		t.Fatal("fail to unmarshal notification:", err)
	}

	assertEmployeeChangeEvent(t, wantEvent, gotEvent, startTime, endTime)
}

func TestHttpTransport_HandleWebsocketConn_DeleteEmployee(t *testing.T) {
	existingEmployees := []Employee{
		{
			ID:         "1",
			Name:       "ram",
			Phone:      1234567899,
			Department: "it",
			Post:       "engineer",
			Salary:     123,
			CreatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
			UpdatedAt:  time.Date(2021, 06, 06, 12, 23, 23, 3999, time.Local),
		},
	}

	repo := setupInMemoryRepo(existingEmployees)
	svc := NewEmployeeServiceImpl(repo)
	transport := NewHttpTransport(svc)
	router := setupRouter(transport)

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
	})

	addr := server.Listener.Addr()

	wsURL := fmt.Sprintf("ws://%s/api/ws", addr)
	wsConn, wsResponse, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal("could not connect to websocket server", err)
	}

	t.Cleanup(func() {
		t.Log("closing websocket connection :", wsConn.Close())
	})

	assert.Equal(t, 101, wsResponse.StatusCode, "expect websocket response code to be equal")

	httpURL := fmt.Sprintf("http://%s/api/employees/1", addr)

	request, err := http.NewRequest(http.MethodDelete, httpURL, nil)
	if err != nil {
		t.Fatal("error in create new request", err)
	}

	client := &http.Client{}
	httpResponse, err := client.Do(request)
	if err != nil {
		t.Fatal("fail update employee", err)
	}

	assert.Equal(t, http.StatusOK, httpResponse.StatusCode, "expect http status code to match")

	messageType, gotNotification, err := wsConn.ReadMessage()
	if err != nil {
		t.Fatal("fail to read websocket message", err)
	}

	wantNotification := `{
		"eventType":"delete",
		"employeeID":"1"
	}`

	assert.Equal(t, websocket.TextMessage, messageType, "expect message type to be equal")
	assert.JSONEq(t, wantNotification, string(gotNotification), "expect notification to be equal")
}
