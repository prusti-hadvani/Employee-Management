package main

import (
	"time"
)

type EmployeeService interface {
	CreateEmployee(employee Employee) error
	ReadEmployees() ([]Employee, error)
	ReadEmployee(id string) (Employee, error)
	UpdateEmployee(employee Employee) error
	DeleteEmployee(id string) error
	Subscribe(subscriber Subscriber)
	Unsubscribe(subscriberArg Subscriber)
}

type EmployeeServiceImpl struct {
	repository  EmployeeRepository
	subscribers []Subscriber
}

func NewEmployeeServiceImpl(repo EmployeeRepository) *EmployeeServiceImpl {
	return &EmployeeServiceImpl{repository: repo}
}

func (svc *EmployeeServiceImpl) CreateEmployee(employee Employee) error {
	if err := validateEmployee(employee); err != nil {
		return err
	}

	timestamp := time.Now()
	employee.CreatedAt = timestamp
	employee.UpdatedAt = timestamp

	if err := svc.repository.CreateEmployee(employee); err != nil {
		return err
	}

	svc.notifySubscriber(EmployeeChangeEvent{
		EventType: ChangeEventTypeCreate,
		Employee:  &employee,
	})
	return nil
}

func (svc *EmployeeServiceImpl) ReadEmployees() ([]Employee, error) {
	employees, err := svc.repository.ReadEmployees()
	if err != nil {
		return nil, err
	}

	return employees, nil
}

func (svc *EmployeeServiceImpl) ReadEmployee(id string) (Employee, error) {
	employee, err := svc.repository.ReadEmployee(id)
	if err != nil {
		return Employee{}, err
	}

	return employee, nil
}

func (svc *EmployeeServiceImpl) UpdateEmployee(employee Employee) error {
	if err := validateEmployee(employee); err != nil {
		return err
	}

	employee.UpdatedAt = time.Now()
	if err := svc.repository.UpdateEmployee(employee); err != nil {
		return err
	}

	svc.notifySubscriber(EmployeeChangeEvent{
		EventType: ChangeEventTypeUpdate,
		Employee:  &employee,
	})
	return nil
}

func (svc *EmployeeServiceImpl) DeleteEmployee(id string) error {
	if err := svc.repository.DeleteEmployee(id); err != nil {
		return err
	}

	svc.notifySubscriber(EmployeeChangeEvent{
		EventType:  ChangeEventTypeDelete,
		EmployeeID: id,
	})
	return nil
}

func (svc *EmployeeServiceImpl) Subscribe(subscriber Subscriber) {
	svc.subscribers = append(svc.subscribers, subscriber)
}

func (svc *EmployeeServiceImpl) Unsubscribe(subscriberArg Subscriber) {
	for i, subscriber := range svc.subscribers {
		if subscriber == subscriberArg {
			svc.subscribers = append(svc.subscribers[:i], svc.subscribers[i+1:]...)
			break
		}
	}
}

func (svc *EmployeeServiceImpl) notifySubscriber(event EmployeeChangeEvent) {
	for _, subscribe := range svc.subscribers {
		subscribe.Update(event)
	}
}
