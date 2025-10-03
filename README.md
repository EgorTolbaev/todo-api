# Todo API

Простой REST API для управления задачами с аутентификацией через JWT, реализованный на Go с использованием Gin и PostgreSQL в Docker.

---

## Содержание

- [Описание](#описание)
- [Технологии](#технологии)
- [Установка](#установка)
- [Запуск](#запуск)
- [Использование API](#использование-api)
- [Структура проекта](#структура-проекта)
- [Миграции базы данных](#миграции-базы-данных)
- [Тестирование](#тестирование)

---

## Описание

API позволяет регистрировать пользователей, аутентифицироваться по JWT токену и работать с персональными задачами: создавать, обновлять, получать и удалять. Данные хранятся в PostgreSQL, база запускается в Docker контейнере. В проекте используется чистая работа с SQL через `database/sql` и миграции через goose.

---

## Технологии

- Go (Golang)
- Gin (HTTP фреймворк)
- PostgreSQL (База данных)
- Docker (для базы)
- goose (миграции базы)
- bcrypt (хеширование паролей)
- JWT (аутентификация)

---

## Установка

1. Клонировать репозиторий:

```bash
git clone https://github.com/EgorTolbaev/todo-api.git
cd todo-api
```

2. Установить зависимости:

```bash
go mod download
``` 

3. Создать и запустить базу в Docker:

```bash
docker-compose up -d
```


---

## Запуск

1. Задать переменную окружения с подключением к базе (если требуется):

```bash
export DATABASE_DSN="host=localhost port=5432 user=todo_user password=todo_pass dbname=todo_db sslmode=disable"
```


2. Запустить миграции:

```bash
goose -dir migrations postgres "$DATABASE_DSN" up
```


3. Запустить приложение:

```bash
go run ./cmd/main.go
```


Сервер будет доступен по адресу: http://localhost:8080

---

## Использование API

- `POST /register` — регистрация пользователя
- `POST /login` — получение JWT токена
- Защищенные маршруты (требуют `Authorization: Bearer <token>`):
  - `GET /tasks` — получить список задач текущего пользователя
  - `POST /tasks` — создать новую задачу
  - `PUT /tasks/:id` — обновить задачу
  - `DELETE /tasks/:id` — удалить задачу

---

## Структура проекта
```
/cmd/main.go - точка входа, инициализация и запуск сервера
/internal/storage/ - работа с базой данных (разделена на user_storage.go и task_storage.go)
/internal/handlers/ - обработчики HTTP запросов
/internal/router.go - настройка маршрутов и middleware
/internal/storage/migrations/ - миграции базы данных goose
/docker-compose.yml - конфигурация для запуска PostgreSQL в Docker
```


---

## Миграции базы данных

Для управления схемой используется goose.

- Создавайте миграции командой:

```bash
goose create <имя_миграции> sql
```

- Применяйте миграции:

```bash 
goose -dir migrations postgres "$DATABASE_DSN" up
``` 
- Откатывайте миграции:

```bash 
goose -dir migrations postgres "$DATABASE_DSN" down
```


---

## Тестирование

Для тестирования API можно использовать Postman или curl. Пример последовательности:

1. Зарегистрироваться через `POST /register`
2. Залогиниться в `POST /login` и получить JWT
3. Передавать токен в заголовке `Authorization` для работы с задачами

---