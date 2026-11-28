package main

import (
	"log"
	"net/http"

	"UniversityCourseCatalog/routes"
)

func main() {
	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", routes.NewRouter()))
}
