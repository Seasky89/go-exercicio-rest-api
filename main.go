package main

import (
	"fmt"

	"github.com/Seasky89/go-rest-api/database"
	"github.com/Seasky89/go-rest-api/routes"
)

func main() {
	database.ConnectDB()

	fmt.Println("Iniciando o servidor Rest com Go")
	routes.HandleRequest()
}
