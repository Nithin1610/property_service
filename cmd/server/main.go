package main

import (
	"log"
	"net/http"
	"os"
	"property_service_v1/internal/config"
	handler "property_service_v1/internal/handlers"
	"property_service_v1/internal/repository"
	"property_service_v1/internal/service"

	"github.com/joho/godotenv"
)

// CORS Middleware
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*") // change in prod
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	db := config.InitDB(config.DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     5432,
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	})

	// Repository
	propertyRepo := repository.NewPropertyRepository(db)

	// Service
	propertyService := service.NewPropertyService(propertyRepo)

	// HTTP Handler
	httpHandler := handler.NewPropertyHTTPHandler(propertyService)

	// Router
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/addProperty", httpHandler.AddProperty)
	mux.HandleFunc("/v1/updateProperty", httpHandler.UpdateProperty)
	mux.HandleFunc("/v1/getPropertyByPropertyId", httpHandler.GetPropertyByID)
	mux.HandleFunc("/v1/getPropertiesByHost", httpHandler.GetPropertiesByHost)
	mux.HandleFunc("/v1/deleteProperty", httpHandler.DeleteProperty)
	mux.HandleFunc("/v1/addRooms", httpHandler.AddRooms)
	mux.HandleFunc("/v1/categoryDetails", httpHandler.CategoryDetails)

	log.Println("HTTP server running on :8080 🚀")

	// Wrap mux with CORS middleware
	handlerWithCORS := enableCORS(mux)

	if err := http.ListenAndServe(":8080", handlerWithCORS); err != nil {
		log.Fatal(err)
	}
}
