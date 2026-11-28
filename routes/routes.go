package routes

import (
	"net/http"

	"UniversityCourseCatalog/docs"
	"UniversityCourseCatalog/handlers"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handlers.HomeHandler)
	mux.HandleFunc("GET /about", handlers.AboutHandler)
	mux.HandleFunc("GET /courses", handlers.GetCoursesHandler)
	mux.HandleFunc("GET /courses/{id}", handlers.GetCourseHandler)
	mux.HandleFunc("GET /courses/category/{category}", handlers.GetCoursesByCategoryHandler)
	mux.HandleFunc("POST /courses", handlers.CreateCourseHandler)
	mux.HandleFunc("DELETE /courses/{id}", handlers.DeleteCourseHandler)
	mux.HandleFunc("GET /swagger", docs.SwaggerUIHandler)
	mux.HandleFunc("GET /swagger/openapi.json", docs.OpenAPIHandler)
	return mux
}
