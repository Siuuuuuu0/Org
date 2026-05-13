## Использовал

- Go net/http
- GORM
- PostgreSQL
- Goose migrations
- Docker + docker-compose
- Tests: httptest + testify
- Централизованное логгирование

## Сделал

- Создание подразделения
- Создание сотрудника в подразделении
- Получение подразделения с сотрудниками и поддеревом
- Изменение подразделения / перенос в другое подразделение
- Удаление подразделения в режимах:
  - cascade
  - reassign
- Проверка циклов при переносе подразделения
- Запрет сделать подразделение родителем самого себя
- Ограничение depth до 5
- Валидация строковых полей:
  - trim пробелов
  - обязательность
  - длина до 200
- Уникальность названия подразделения внутри одного родителя
- PostgreSQL порт на хосте: 5439(мой личный 5432 был занят)

## Доп. добавлено

- Разделение слоев:
  - handler
  - service
  - repository
  - models
  - db
  - config
  - logger
- Goose миграции
- Docker healthcheck для PostgreSQL
- Отдельный compose-сервис migrate, который применяет миграции перед стартом приложения
- Тесты бизнес-логики:
  - trim названия подразделения
  - запрет цикла
  - проверка depth
- HTTP-тесты через httptest

## Запуск

```bash
docker compose up --build
```

API доступен на порте 8080:

PostgreSQL будет доступен на порте 5439

## Тесты

```bash
docker compose run --rm app go test ./...
```

## Эндпоинты

### Health 

```bash
curl http://localhost:8080/health
```

### Создать подразделение

```bash
curl -X POST http://localhost:8080/departments \
  -H "Content-Type: application/json" \
  -d '{"name":"Engineering"}'
```

С родителем:

```bash
curl -X POST http://localhost:8080/departments \
  -H "Content-Type: application/json" \
  -d '{"name":"Backend","parent_id":1}'
```

### Создать сотрудника

```bash
curl -X POST http://localhost:8080/departments/1/employees \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Ivan Petrov","position":"Go Developer","hired_at":"2025-01-10"}'
```

### Получить подразделение с деревом

```bash
curl "http://localhost:8080/departments/1?depth=2&include_employees=true"
```

### Изменить подразделение

Переименовать:

```bash
curl -X PATCH http://localhost:8080/departments/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Platform Engineering"}'
```

Переместить:

```bash
curl -X PATCH http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"parent_id":1}'
```

Сделать корневым:

```bash
curl -X PATCH http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"parent_id":null}'
```

### Удалить cascade

```bash
curl -X DELETE "http://localhost:8080/departments/1?mode=cascade"
```

### Удалить reassign

```bash
curl -X DELETE "http://localhost:8080/departments/2?mode=reassign&reassign_to_department_id=1"
```
