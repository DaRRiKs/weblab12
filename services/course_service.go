package services

import (
	"strings"
	"sync"

	"UniversityCourseCatalog/models"
)

var (
	mu      sync.Mutex
	nextID  = 6
	courses = []models.Course{
		{ID: 1, Title: "Основы Go", Category: "Programming", Instructor: "Иванов И.И.", Duration: 48},
		{ID: 2, Title: "ASP.NET Core Web API", Category: "Backend", Instructor: "Петров П.П.", Duration: 64},
		{ID: 3, Title: "Базы данных", Category: "Database", Instructor: "Сидорова А.А.", Duration: 48},
		{ID: 4, Title: "Разработка REST API", Category: "Backend", Instructor: "Иванов И.И.", Duration: 32},
		{ID: 5, Title: "Алгоритмы и структуры данных", Category: "Programming", Instructor: "Смирнов С.С.", Duration: 64},
	}
)

func GetAll() []models.Course {
	mu.Lock()
	defer mu.Unlock()
	result := make([]models.Course, len(courses))
	copy(result, courses)
	return result
}

func GetByID(id int) (models.Course, bool) {
	mu.Lock()
	defer mu.Unlock()
	for _, c := range courses {
		if c.ID == id {
			return c, true
		}
	}
	return models.Course{}, false
}

func GetByCategory(category string) []models.Course {
	mu.Lock()
	defer mu.Unlock()
	result := []models.Course{}
	for _, c := range courses {
		if strings.EqualFold(c.Category, category) {
			result = append(result, c)
		}
	}
	return result
}

func FilterByMinDuration(minDuration int) []models.Course {
	mu.Lock()
	defer mu.Unlock()
	result := []models.Course{}
	for _, c := range courses {
		if c.Duration >= minDuration {
			result = append(result, c)
		}
	}
	return result
}

func Create(course models.Course) models.Course {
	mu.Lock()
	defer mu.Unlock()
	course.ID = nextID
	nextID++
	courses = append(courses, course)
	return course
}

func Delete(id int) bool {
	mu.Lock()
	defer mu.Unlock()
	for i, c := range courses {
		if c.ID == id {
			courses = append(courses[:i], courses[i+1:]...)
			return true
		}
	}
	return false
}
