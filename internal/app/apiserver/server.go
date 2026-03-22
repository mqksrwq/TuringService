package apiserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/mqksrwq/TuringService/pkg/utils"
)

type server struct {
	config *Config
	router *mux.Router
}

func newServer(config *Config) *server {
	return &server{
		config: config,
		router: mux.NewRouter(),
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *server) configureRouter() {
	s.router.HandleFunc("/api/models", s.handleModelsGet()).Methods("GET")
}

func (s *server) handleModelsGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		model := s.createModels()

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(model); err != nil {
			errors.New("error")
		}
	}
}

func (s *server) createModels() map[string]string {
	return utils.CreateModel()
}
