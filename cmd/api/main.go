package main

import (
	"log"

	"ecommerce-api/internal/config"
	"ecommerce-api/internal/server"
)

func main() {

	cfg := config.Load()
	srv := server.NewServer(":" + cfg.Port)

	log.Printf("Sever is listening on %s\n", srv.Addr)

	log.Fatal(srv.ListenAndServe())
}
