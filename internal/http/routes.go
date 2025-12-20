package routes

import (
	"log"
	"net/http"

	h "github.com/Seasky89/go-rest-api/internal/http/handlers"
	"github.com/Seasky89/go-rest-api/middleware"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func HandleRequest(handler *h.PersonalidadeHandler) {
	r := mux.NewRouter()
	r.Use(middleware.ContentTypeMiddleware)
	r.HandleFunc("/", handler.Home)
	r.HandleFunc("/api/personalidades", handler.Listar).Methods("GET")
	r.HandleFunc("/api/personalidades/{id}", handler.BuscarPorID).Methods("Get")
	r.HandleFunc("/api/personalidades", handler.Criar).Methods("Post")
	r.HandleFunc("/api/personalidades/{id}", handler.Deletar).Methods("Delete")
	r.HandleFunc("/api/personalidades/{id}", handler.Atualizar).Methods("Put")
	log.Fatal(http.ListenAndServe(":8000", handlers.CORS(handlers.AllowedOrigins([]string{"*"}))(r)))
}
