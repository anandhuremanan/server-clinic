// cmd/server/main.go
package main

import (
	"log"

	"github.com/anandhuremanan/clinicserver/internal/config"
	"github.com/anandhuremanan/clinicserver/internal/router"
)

func main() {
	cfg := config.Load()

	r := router.Setup()

	log.Fatal(r.Run(":" + cfg.Port))
}
