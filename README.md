# Courier Service

Микросервис для управления курьерами и распределения заказов в системе доставки.

## Описание

Сервис отвечает за:
- Управление курьерами (создание, получение информации)
- Автоматическое назначение заказов свободным курьерам
- Управление очередью ожидания заказов при отсутствии свободных курьеров
- Отслеживание статусов заказов через Kafka события

## Возможности

- **HTTP API** для работы с курьерами
- **Event-driven архитектура** через Kafka для обработки статусов заказов
- **Автоматическое распределение заказов** с использованием оптимистичных блокировок
- **Очередь ожидания** для заказов при отсутствии свободных курьеров
- **Graceful shutdown** для корректной остановки сервиса
- **Database migrations** для управления схемой БД
- **Unit тесты** для бизнес-логики

## Архитектура

Проект следует принципам **Clean Architecture** и разделен на слои:

```
internal/
├── domain/          # Бизнес-сущности и правила
├── usecase/         # Бизнес-логика приложения
├── repository/      # Слой доступа к данным
├── handlers/        # HTTP и Worker handlers
├── gateway/         # Внешние интеграции
└── config/          # Конфигурация
```

### Компоненты

- **App Service** (`:8082`) - HTTP API сервер
- **Worker Service** - Kafka consumer для обработки событий заказов
- **PostgreSQL** - Основная БД
- **Kafka** - Message broker для событий

## Tech Stack

- **Go 1.25**
- **PostgreSQL 15** - основное хранилище
- **Apache Kafka** - обработка событий
- **Docker & Docker Compose** - контейнеризация
- **Chi** - HTTP router
- **pgx/v5** - PostgreSQL driver
- **Sarama** - Kafka client
- **dig** - Dependency Injection
- **golangci-lint** - статический анализ кода

## Требования

- Docker и Docker Compose
- Внешняя Docker сеть `kafka-net` (для связи с другими сервисами)

## Быстрый старт

### 1. Создание Docker сети

```bash
docker network create kafka-net
```

### 2. Настройка переменных окружения

Скопируйте файл с примером и отредактируйте при необходимости:

```bash
cp .env-example .env
```

Содержимое `.env`:
```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=user
DB_PASSWORD=password
DB_NAME=courier
```

### 3. Запуск сервисов

```bash
# Сборка и запуск
make build

# Или без сборки
make run
```

Это запустит:
- PostgreSQL на порту `5432`
- App Service на порту `8082`
- Worker Service
- Автоматически применит миграции БД

### 4. Проверка работоспособности

```bash
# Создание курьера
curl -X POST http://localhost:8082/public/api/v1/courier \
  -H "Content-Type: application/json" \
  -d '{"name": "Иван Иванов"}'

# Ответ:
# {
#   "status": "OK",
#   "courier_id": "123e4567-e89b-12d3-a456-426614174000"
# }

# Получение информации о курьере
curl http://localhost:8082/public/api/v1/courier/123e4567-e89b-12d3-a456-426614174000

# Ответ:
# {
#   "status": "OK",
#   "courier": {
#     "id": "123e4567-e89b-12d3-a456-426614174000",
#     "name": "Иван Иванов",
#     "created_at": "2024-01-22T10:30:00Z"
#   }
# }
```

## API Документация

### Создание курьера

**Endpoint:** `POST /public/api/v1/courier`

**Request:**
```json
{
  "name": "Имя курьера"
}
```

**Response (200 OK):**
```json
{
  "status": "OK",
  "courier_id": "uuid"
}
```

**Errors:**
- `400 Bad Request` - некорректный JSON
- `422 Unprocessable Entity` - ошибка валидации (пустое имя)
- `500 Internal Server Error` - ошибка создания

---

### Получение информации о курьере

**Endpoint:** `GET /public/api/v1/courier/{id}`

**Response (200 OK):**
```json
{
  "status": "OK",
  "courier": {
    "id": "uuid",
    "name": "Имя курьера",
    "created_at": "2024-01-22T10:30:00Z"
  }
}
```

**Errors:**
- `500 Internal Server Error` - курьер не найден или ошибка БД

## Kafka Events

### Обрабатываемые события

**Topic:** `order.status.changed`

**Формат события:**
```json
{
  "order_id": "uuid",
  "status": "created|pending|confirmed|cooking|delivering|completed"
}
```

### Логика обработки

#### Статус `created`
1. Поиск свободного курьера (без активных заказов)
2. Назначение заказа курьеру (создание записи в `courier_orders`)
3. Если свободных курьеров нет → заказ в таблицу `waiting_orders`

#### Остальные статусы
Обновление статуса заказа в таблице `courier_orders`

## База данных

### Схема

**couriers** - информация о курьерах
```sql
id          UUID PRIMARY KEY
name        VARCHAR(128) NOT NULL
created_at  TIMESTAMPTZ NOT NULL
```

**courier_orders** - назначенные заказы
```sql
id          UUID PRIMARY KEY
courier_id  UUID NOT NULL REFERENCES couriers(id)
order_id    UUID NOT NULL UNIQUE
status      order_status NOT NULL
created_at  TIMESTAMPTZ NOT NULL
updated_at  TIMESTAMPTZ NOT NULL
```

**waiting_orders** - очередь ожидания
```sql
order_id    UUID PRIMARY KEY
created_at  TIMESTAMPTZ NOT NULL
```

**order_status ENUM:**
- `created`
- `pending`
- `confirmed`
- `cooking`
- `delivering`
- `completed`

### Миграции

Миграции применяются автоматически при запуске через Docker Compose.

Для ручного применения:
```bash
migrate -path ./migrations \
  -database "postgres://user:password@localhost:5432/courier?sslmode=disable" \
  up
```

## Конфигурация

Файл `config/config.yaml`:

```yaml
app:
  name: courier-service
  port: 8082

repo:
  host: postgres
  name: courier
  user: user
  password: password
  port: 5432

kafka:
  brokers:
    - kafka:9092
  order_topic: order.status.changed

order_service:
  base_url: ""  # Опционально: для валидации заказов
  timeout: 5
```

**Переменные окружения** (переопределяют config.yaml):
- `KAFKA_BROKERS` - список Kafka брокеров
- `KAFKA_ORDER_TOPIC` - топик для событий заказов
- `ORDER_SERVICE_URL` - URL сервиса заказов

## Тестирование

### Запуск всех тестов

```bash
go test ./...
```

### Запуск с покрытием

```bash
go test ./... -cover
```

### Запуск конкретного пакета

```bash
# Domain слой
go test ./internal/domain/entity -v

# Usecase слой
go test ./internal/usecase/... -v

# Handlers
go test ./internal/handlers/... -v
```

### Покрытие тестами

- Domain (`entity`): 85.7%
- Usecase (`order`, `courier`): 100%
- Handlers (`add`, `get`): 100%
- Gateway (`order`): 90%

## Разработка

### Требования для разработки

- Go 1.25+
- golangci-lint для линтинга
- Docker для локального запуска

### Установка зависимостей

```bash
go mod download
```

### Линтинг

```bash
golangci-lint run
```

### Структура проекта

```
.
├── cmd/
│   ├── app/           # HTTP сервер
│   └── worker/        # Kafka consumer
├── internal/
│   ├── app/           # Инициализация приложения
│   ├── config/        # Конфигурация
│   ├── domain/
│   │   └── entity/    # Бизнес-сущности
│   ├── usecase/
│   │   ├── courier/   # Бизнес-логика курьеров
│   │   └── order/     # Валидация заказов
│   ├── repository/
│   │   └── courier/   # Работа с БД
│   ├── handlers/
│   │   ├── api/       # HTTP handlers
│   │   └── worker/    # Kafka handlers
│   └── gateway/
│       └── order/     # Интеграция с Order Service
├── pkg/
│   └── client/
│       └── postgresclient/  # PostgreSQL клиент
├── migrations/        # SQL миграции
├── config/            # Конфигурационные файлы
├── docker/            # Dockerfile
├── docker-compose.yaml
├── Makefile
└── README.md
```

### Добавление нового функционала

1. Создайте сущность в `internal/domain/entity`
2. Реализуйте usecase в `internal/usecase`
3. Добавьте repository в `internal/repository`
4. Создайте handler в `internal/handlers`
5. Зарегистрируйте зависимости в `internal/app/app.go` через DI
6. Напишите unit-тесты

## Особенности реализации

### Dependency Injection

Проект использует `dig` для инверсии зависимостей:

```go
_ = c.Provide(courier.New,
    dig.As(new(addhandler.Provider)),
    dig.As(new(gethandler.Provider)),
)
```

### Оптимистичные блокировки

При назначении заказов используется `FOR UPDATE SKIP LOCKED`:

```sql
SELECT c.id
FROM public.couriers c
LEFT JOIN public.courier_orders co ON co.courier_id = c.id 
    AND co.status = ANY($1::order_status[])
WHERE co.id IS NULL
FOR UPDATE OF c SKIP LOCKED
LIMIT 1
```

Это позволяет нескольким worker'ам конкурентно обрабатывать заказы без конфликтов.

### Graceful Shutdown

Сервис корректно завершает работу при получении сигналов SIGINT/SIGTERM:
- Останавливает прием новых запросов
- Завершает обработку текущих запросов (таймаут 5 сек)
- Закрывает соединения с БД и Kafka

## Troubleshooting

### Сервис не подключается к Kafka

Убедитесь, что:
1. Kafka запущена
2. Docker сеть `kafka-net` создана: `docker network create kafka-net`
3. Kafka находится в той же сети

### Миграции не применяются

```bash
# Проверьте статус миграций
docker-compose logs migrate

# Примените миграции вручную
docker-compose up migrate
```
