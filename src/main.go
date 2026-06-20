package main

import (
	"gin-quickstart/src/api/routes"
)

func main() {
	routes := routes.RegisterRoutes()

	routes.Run()
}
