package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"

	"github.com/gorilla/mux"
)

type httpTransport struct {
	service EmployeeService
}

type errorResponse struct {
	Messages []string `json:"messages"`
}

func NewHttpTransport(svc EmployeeService) *httpTransport {
	return &httpTransport{service: svc}
}

func (tr *httpTransport) createEmployee(res http.ResponseWriter, req *http.Request) {
	var employee Employee

	if err := json.NewDecoder(req.Body).Decode(&employee); err != nil {
		var errorResponse errorResponse
		errorResponse.Messages = append(errorResponse.Messages, "invalid json")
		log.Println("fail to json decode to request body:", err)
		res.WriteHeader(http.StatusBadRequest)

		if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
			log.Println("fail to convert json encoding to error:", err)
			return
		}
		return
	}

	if err := tr.service.CreateEmployee(employee); err != nil {
		var errorResponse errorResponse

		var validationError *ValidationError
		if errors.Is(err, errDuplicateEmployee) {
			errorResponse.Messages = append(errorResponse.Messages, "employee exists")
			res.WriteHeader(http.StatusConflict)
		} else if errors.As(err, &validationError) {
			errorResponse.Messages = append(errorResponse.Messages, validationError.problems...)
			res.WriteHeader(http.StatusBadRequest)
		} else {
			errorResponse.Messages = append(errorResponse.Messages, "unexpected error in create employee")
			res.WriteHeader(http.StatusInternalServerError)
		}

		if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
			log.Println("fail to convert json encoding to error:", err)
			return
		}
		return
	}

	res.WriteHeader(http.StatusCreated)
}

func (tr *httpTransport) readEmployees(res http.ResponseWriter, req *http.Request) {
	employees, err := tr.service.ReadEmployees()

	if err != nil {
		var errorResponse errorResponse

		errorResponse.Messages = append(errorResponse.Messages, "unexpected error in read employees")
		res.WriteHeader(http.StatusInternalServerError)
		log.Println("unexpected error reading employees:", err)

		if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
			log.Println("fail to writing error message:", err)
			return
		}
		return
	}

	res.WriteHeader(http.StatusOK)

	sort.SliceStable(employees, func(i, j int) bool {
		return employees[i].ID < employees[j].ID
	})

	if err := json.NewEncoder(res).Encode(employees); err != nil {
		log.Println("fail to writing response:", err)
		return
	}
}

func (tr *httpTransport) readEmployee(res http.ResponseWriter, req *http.Request) {
	id := mux.Vars(req)["id"]

	employee, err := tr.service.ReadEmployee(id)

	if err != nil {
		var errorResponse errorResponse

		if errors.Is(err, errEmployeeNotFound) {
			errorResponse.Messages = append(errorResponse.Messages, "employee not found")
			res.WriteHeader(http.StatusNotFound)

		} else {
			errorResponse.Messages = append(errorResponse.Messages, "unexpected error in read employee")
			res.WriteHeader(http.StatusInternalServerError)
		}

		if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
			log.Println("fail to writing error message:", err)
			return
		}
		return
	}
	res.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(res).Encode(&employee); err != nil {
		log.Println("fail to writing response:", err)
		return
	}
}

func (tr *httpTransport) updateEmployee(res http.ResponseWriter, req *http.Request) {
	var employee Employee

	if err := json.NewDecoder(req.Body).Decode(&employee); err != nil {
		var errorMessages errorResponse

		errorMessages.Messages = append(errorMessages.Messages, "invalid json")
		log.Println("fail to reading request body:", err)
		res.WriteHeader(http.StatusBadRequest)

		if err := json.NewEncoder(res).Encode(&errorMessages); err != nil {
			log.Println("fail to writing error message:", err)
			return
		}
		return
	}

	if err := tr.service.UpdateEmployee(employee); err != nil {
		var errorResponse errorResponse

		var validationError *ValidationError
		if errors.Is(err, errEmployeeNotFound) {
			errorResponse.Messages = append(errorResponse.Messages, "employee not found")
			res.WriteHeader(http.StatusNotFound)
		} else if errors.As(err, &validationError) {
			errorResponse.Messages = append(errorResponse.Messages, validationError.problems...)
			res.WriteHeader(http.StatusBadRequest)
		} else {
			errorResponse.Messages = append(errorResponse.Messages, "unexpected error in update employee")
			res.WriteHeader(http.StatusInternalServerError)
		}

		if err := json.NewEncoder(res).Encode(&errorResponse); err != nil {
			log.Println("fail to writing error message:", err)
			return
		}
		return
	}

	res.WriteHeader(http.StatusOK)
}

func (tr *httpTransport) deleteEmployee(res http.ResponseWriter, req *http.Request) {
	id := mux.Vars(req)["id"]

	if err := tr.service.DeleteEmployee(id); err != nil {
		var errorResponse errorResponse

		if errors.Is(err, errEmployeeNotFound) {
			errorResponse.Messages = append(errorResponse.Messages, "employee not found")
			res.WriteHeader(http.StatusNotFound)

		} else {
			errorResponse.Messages = append(errorResponse.Messages, "unexpected error in delete employee")
			res.WriteHeader(http.StatusInternalServerError)
		}

		if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
			log.Println("fail to writing error message:", err)
			return
		}
		return
	}
	var errorResponse errorResponse
	errorResponse.Messages = append(errorResponse.Messages, "successfully employee delete")
	res.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(res).Encode(errorResponse); err != nil {
		log.Println("fail to writing error message:", err)
		return
	}
}

func (tr *httpTransport) handleWebsocketConn(res http.ResponseWriter, req *http.Request) {
	conn, err := upgrader.Upgrade(res, req, nil)
	if err != nil {
		log.Println("error upgrading connection", err)
		return
	}

	subscriberConnection := &WebsocketConnection{connection: conn}
	tr.service.Subscribe(subscriberConnection)

	defer func() {
		tr.service.Unsubscribe(subscriberConnection)
		if err := conn.Close(); err != nil {
			log.Println("error closing websocket connection")
		}
	}()

	for {
		// reading message to wait for connection close
		if _, _, err := conn.ReadMessage(); err != nil {
			log.Println("unable to read message: ", err)
			return
		}
	}
}

func setupRouter(transport *httpTransport) *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/api/employees", transport.createEmployee).Methods("POST")
	router.HandleFunc("/api/employees", transport.readEmployees).Methods("GET")
	router.HandleFunc("/api/employees/{id}", transport.readEmployee).Methods("GET")
	router.HandleFunc("/api/employees/{id}", transport.updateEmployee).Methods("PUT")
	router.HandleFunc("/api/employees/{id}", transport.deleteEmployee).Methods("DELETE")
	router.HandleFunc("/api/ws", transport.handleWebsocketConn)

	return router
}
