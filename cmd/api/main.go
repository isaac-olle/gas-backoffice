package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/cmd/api/bootstrap"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	if err := bootstrap.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
