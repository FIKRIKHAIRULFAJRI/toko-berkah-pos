package main

import (
	"log"

	"toko-berkah-pos/backend/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
