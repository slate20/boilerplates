package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"

	"go-webapp/internal/database"
	"go-webapp/internal/handlers"
	"go-webapp/internal/templates"
)

func main() {
	// ---  Configuration Setup ---
	LoadConfig()

	// --- Initialize templates ---
	templates.LoadTemplates("web/templates/*.html")

	// --- Database Setup ---
	database.InitDB(AppConfig.DatabaseURL)
	defer database.CloseDB()

	// --- Router setup ---
	router := mux.NewRouter()

	// Serve static files
	staticFs := http.FileServer(http.Dir("web/static"))
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", staticFs))

	// Public routes
	router.HandleFunc("/", handlers.HomeHandler).Methods("GET")
	router.HandleFunc("/btn-click", handlers.BtnClickHandler).Methods("GET")

	// Protected routes

	// --- Server Configuration ---
	addr := fmt.Sprintf(":%d", AppConfig.AppPort)
	runServer(addr, router)

	// Exit with 0 after graceful shutdown
	os.Exit(0)
}
