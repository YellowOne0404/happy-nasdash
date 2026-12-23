package main

import (
	"log"
	"happy-nasdash/initialize"
	"happy-nasdash/router"
)

func main() {
	err := initialize.InitApp()
	if err != nil {
		log.Fatal("Initialization error:", err)
	}

	router.InitRouters()
}
