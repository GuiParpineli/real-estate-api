package main

import (
	"io"
	"log"
	"os"
	"real-estate-api/docs"
	"real-estate-api/internal/handler"

	"github.com/gin-gonic/gin"
)

// @title Real Estate API
// @version 1.0
// @description This is a sample server for managing real estate APIs.
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io
// @BasePath /
// @host localhost:8080
// @securityDefinitions.apikey BearerAuth
// @type apiKey
// @in header
// @name Authorization
//
//go:generate go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/app/main.go -d ../../ -o ../../docs
func main() {
	if _, err := os.Stat("logs"); os.IsNotExist(err) {
		err := os.Mkdir("logs", 0755)
		if err != nil {
			log.Fatalf("Falha ao criar pasta de logs: %v", err)
		}
	}

	file, err := os.OpenFile("logs/gin_logs.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Falha ao abrir arquivo de log: %v", err)
	}

	multiWriter := io.MultiWriter(file, os.Stdout)
	log.SetOutput(multiWriter)

	gin.DisableConsoleColor()
	gin.DefaultWriter = multiWriter

	r := handler.SetupRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Falha ao iniciar o servidor: %v", err)
	}
	docs.SwaggerInfo.Title = "Real Estate API"
}
