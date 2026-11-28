# University Course Catalog

REST API каталога университетских курсов на Go (только стандартная библиотека).

## Запуск

```bash
go run .
```

Сервер: http://localhost:8080

## Маршруты

| Метод  | Путь                            | Описание                                   |
|--------|---------------------------------|--------------------------------------------|
| GET    | /                               | Информация о приложении                    |
| GET    | /about                          | Информация о проекте                       |
| GET    | /courses                        | Все курсы                                  |
| GET    | /courses?minDuration={hours}    | Курсы с длительностью не меньше указанной  |
| GET    | /courses/{id}                   | Курс по ID                                 |
| GET    | /courses/category/{category}    | Курсы по категории                         |
| POST   | /courses                        | Создать курс                               |
| DELETE | /courses/{id}                   | Удалить курс                               |
| GET    | /swagger                        | Swagger UI                                 |
| GET    | /swagger/openapi.json           | Спецификация OpenAPI                       |

## Swagger

http://localhost:8080/swagger

## Примеры curl

```bash
curl http://localhost:8080/
curl http://localhost:8080/about
curl http://localhost:8080/courses
curl http://localhost:8080/courses/2
curl http://localhost:8080/courses/category/Backend
curl "http://localhost:8080/courses?minDuration=40"
curl -X POST http://localhost:8080/courses -H "Content-Type: application/json" -d '{"Title":"Микросервисы на Go","Category":"Backend","Instructor":"Иванов И.И.","Duration":40}'
curl -X DELETE http://localhost:8080/courses/2
```
