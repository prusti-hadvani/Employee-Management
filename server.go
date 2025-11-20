package main

import (
	"fmt"
	"net/http"
)

func main() {
	repo := NewInMemoryRepository()
	svc := NewEmployeeServiceImpl(repo)
	transport := NewHttpTransport(svc)
	router := setupRouter(transport)

	if err := http.ListenAndServe(":8000", router); err != nil {
		fmt.Println("error in server", err)
	}
}
