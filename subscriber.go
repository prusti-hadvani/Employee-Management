package main

const (
	ChangeEventTypeCreate = "create"
	ChangeEventTypeUpdate = "update"
	ChangeEventTypeDelete = "delete"
)

type EmployeeChangeEvent struct {
	EventType  string    `json:"eventType"`
	Employee   *Employee `json:"employee,omitempty"`
	EmployeeID string    `json:"employeeID,omitempty"`
}

type Subscriber interface {
	Update(EmployeeChangeEvent)
}
