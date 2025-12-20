package main

import (
	"fmt"

	"github.com/Seasky89/go-rest-api/internal/database"
	httpRoutes "github.com/Seasky89/go-rest-api/internal/http"
	"github.com/Seasky89/go-rest-api/internal/http/handlers"
	"github.com/Seasky89/go-rest-api/internal/repository"
	"github.com/Seasky89/go-rest-api/internal/service"
)

func main() {
	db := database.ConnectDB()

	repo := repository.NewPersonalidadeRepository(db)
	service := service.NewPersonalidadeService(repo)
	handler := handlers.NewPersonalidadeHandler(service)

	fmt.Println("Iniciando o servidor Rest com Go")
	httpRoutes.HandleRequest(handler)
}
