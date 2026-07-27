package main

import (
	"log"

	"github.com/mohakchakraborty2004/workspace-cloud/internal/server"
)

func main() {

	s := server.NewServer()

	log.Println("Server starting on :8080")

	if err := s.Start(); err != nil {
		log.Fatal(err)
	}

}