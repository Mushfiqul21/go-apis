package main

import (
	"log"
	"net/http"

	"todo-api/internal/config"
	"todo-api/internal/database"
	"todo-api/internal/todo"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		log.Fatal("DB connection failed: ", err)
	}
	defer db.Close()
	log.Println("DB connected")

	// manually dependency jure deya (Laravel e Service Container eta kore)
	repo := &todo.Repository{DB: db}
	handler := &todo.Handler{Repo: repo}

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":" + cfg.Port
	log.Println("Server running on http://localhost" + addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}