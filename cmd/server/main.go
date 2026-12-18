package main

import (
	"log"

	"github.com/TriKhai/go-ecommerce-backend-api/internal/routers"
)

func main() {
	r := routers.NewRouter()

	if err := r.Run(":8002"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
