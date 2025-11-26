package main

import (
	"log"
	"os"

	"github.com/anikSomjitchob/accountSave/internal/db"
	"github.com/anikSomjitchob/accountSave/internal/handler"
	"github.com/anikSomjitchob/accountSave/internal/repository"
	"github.com/anikSomjitchob/accountSave/internal/service"
	"github.com/gofiber/fiber/v2"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/persondb?sslmode=disable"
	}

	dbConn, err := db.NewPostgres(dsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer dbConn.Close()

	if err := db.RunMigrations(dbConn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	repo := repository.NewPersonRepository(dbConn)
	svc := service.NewPersonService(repo)
	h := handler.NewPersonHandler(svc)

	app := fiber.New()

	api := app.Group("/api")
	api.Get("/persons", h.List)
	api.Get("/persons/:id", h.Get)
	api.Post("/persons", h.Create)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
