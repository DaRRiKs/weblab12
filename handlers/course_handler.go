package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"UniversityCourseCatalog/models"
	"UniversityCourseCatalog/services"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":        "University Course Catalog",
		"description": "REST API для управления каталогом университетских курсов",
		"routes": []string{
			"GET /",
			"GET /about",
			"GET /courses",
			"GET /courses?minDuration={hours}",
			"GET /courses/{id}",
			"GET /courses/category/{category}",
			"POST /courses",
			"DELETE /courses/{id}",
			"GET /swagger",
			"GET /swagger/openapi.json",
		},
	})
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":         "University Course Catalog",
		"description":  "Учебный проект: каталог университетских курсов на Go",
		"technologies": []string{"Go", "net/http", "encoding/json", "OpenAPI 3.0", "Swagger UI"},
	})
}

func GetCoursesHandler(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("minDuration")
	if value == "" {
		writeJSON(w, http.StatusOK, services.GetAll())
		return
	}
	minDuration, err := strconv.Atoi(value)
	if err != nil || minDuration < 0 {
		writeError(w, http.StatusBadRequest, "Invalid minDuration")
		return
	}
	writeJSON(w, http.StatusOK, services.FilterByMinDuration(minDuration))
}

func GetCourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid course ID")
		return
	}
	course, ok := services.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "Course not found")
		return
	}
	writeJSON(w, http.StatusOK, course)
}

func GetCoursesByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.PathValue("category"))
	if category == "" {
		writeError(w, http.StatusBadRequest, "Category is required")
		return
	}
	writeJSON(w, http.StatusOK, services.GetByCategory(category))
}

func CreateCourseHandler(w http.ResponseWriter, r *http.Request) {
	var course models.Course
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&course); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	course.Title = strings.TrimSpace(course.Title)
	course.Category = strings.TrimSpace(course.Category)
	course.Instructor = strings.TrimSpace(course.Instructor)
	if course.Title == "" || course.Category == "" || course.Instructor == "" || course.Duration <= 0 {
		writeError(w, http.StatusBadRequest, "Title, Category, Instructor are required and Duration must be greater than 0")
		return
	}
	writeJSON(w, http.StatusCreated, services.Create(course))
}

func DeleteCourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid course ID")
		return
	}
	if !services.Delete(id) {
		writeError(w, http.StatusNotFound, "Course not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
