package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"servidor-proyecto/handlers"
	"servidor-proyecto/middlewares"
	"servidor-proyecto/server"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error cargando el archivo .env")
	}
	PUERTO := os.Getenv("PUERTO")
	JWT_SECRET := os.Getenv("JWT_SECRET")
	log.Println("Secret usado en el servidor:", JWT_SECRET)
	DBurl := os.Getenv("DBurl")

	s, err := server.NewServer(context.Background(), &server.Config{
		JWTSecret: JWT_SECRET,
		Puerto:    PUERTO,
		DBurl:     DBurl,
	})
	if err != nil {
		log.Fatal(err)
	}
	s.Iniciar(BindRoutes)

}

func BindRoutes(s server.Server, r *mux.Router) {
	r.Use(middlewares.CheckAuthMiddleware(s))

	r.HandleFunc("/", handlers.HomeHandler(s)).Methods(http.MethodGet)
	r.HandleFunc("/signup", handlers.SingUpHandler(s)).Methods(http.MethodPost)
	r.HandleFunc("/login", handlers.LoginHandler(s)).Methods(http.MethodPost)
	r.HandleFunc("/me", handlers.MeHandler(s)).Methods(http.MethodGet)
	r.HandleFunc("/posts", handlers.InsertPostHandler(s)).Methods(http.MethodPost)
	r.HandleFunc("/posts/{id}", handlers.GetPostByIdHandler((s))).Methods(http.MethodGet)
	r.HandleFunc("/posts/{id}", handlers.UpdatePostHandler((s))).Methods(http.MethodPut)
	r.HandleFunc("/posts/{id}", handlers.DeletePost((s))).Methods(http.MethodDelete)
	r.HandleFunc("/posts", handlers.ListPostHandler(s)).Methods(http.MethodGet)
	r.HandleFunc("/ws", s.Hub().HandleWebSocket)
}
