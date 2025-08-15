package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"servidor-proyecto/database"
	"servidor-proyecto/repository"
	"servidor-proyecto/websocket"

	"github.com/gorilla/mux"
)

type Config struct {
	Puerto    string
	JWTSecret string
	DBurl     string
}

type Server interface {
	Config() *Config
	Hub() *websocket.Hub
}
type Broker struct {
	config *Config
	router *mux.Router
	hub    *websocket.Hub
}

func (b *Broker) Config() *Config {
	return b.config
}
func (b *Broker) Hub() *websocket.Hub {
	return b.hub
}

func NewServer(ctx context.Context, config *Config) (*Broker, error) {
	if config.Puerto == "" {
		return nil, errors.New("El mugre puerto es requerido")
	}
	if config.JWTSecret == "" {
		return nil, errors.New("las mugrosas credenciales jwt son requeridas")
	}
	if config.DBurl == "" {
		return nil, errors.New("las credenciales de la db son necessarias")
	}

	broker := &Broker{
		config: config,
		router: mux.NewRouter(),
		hub:    websocket.NewHub(),
	}
	return broker, nil
}

func (b *Broker) Iniciar(binder func(s Server, r *mux.Router)) {
	b.router = mux.NewRouter()
	binder(b, b.router)
	repo, err := database.NewPostgressRepository(b.config.DBurl)
	if err != nil {
		log.Fatal(err)
	}
	go b.hub.Run()
	repository.SetRepository(repo)
	log.Println("Iniciando el servidor en el puerto:", b.config.Puerto)
	if err := http.ListenAndServe(b.config.Puerto, b.router); err != nil {
		log.Fatal("ListenAndServe", err)
	}
}
