# ticketOrderer

## Запуск

```sh
docker compose up --build -d
docker compose ps
```

| Сервис | Адрес | Протокол |
|---|---|---|
| Catalog | `127.0.0.1:8080` | REST |
| Catalog | `127.0.0.1:50051` | gRPC для Booking |
| Booking | `127.0.0.1:8081` | REST |
| Ticket | `127.0.0.1:8082` | REST |
| Swagger UI | `127.0.0.1:8083` | REST всех трёх сервисов |

Compose создаёт базы `catalog`, `booking` и `ticket` и топик Kafka `order_events`. Каждый Go-сервис при запуске создаёт свои таблицы и индексы через `IF NOT EXISTS`. SQL находится в файлах `schema.go` пакетов хранилищ. REST-запросы проходят через gRPC-Gateway. Сервисы могут запускаться отдельно через `go run ./cmd/catalog`, `go run ./cmd/booking` и `go run ./cmd/ticket` при поднятой инфраструктуре. Настройки находятся в `config.yaml` и `config/`.

## Маршруты

| Сервис | Метод | Доступ |
|---|---|---|
| Catalog | `POST /events`, `GET /events`, `GET /events/{id}` | Локальный REST API |
| Catalog | `GET /events/{event_id}/seats`, `GET /events/{event_id}/seats/{seat_id}` | REST-маршруты к gRPC-методам `ListSeats` и `GetSeat` |
| Booking | `GET /events/{id}/availability` | Локальный REST API |
| Booking | `POST /orders`, `GET /orders/{id}`, `POST /orders/{id}/pay` | Заголовок `X-User-ID` |
| Ticket | `GET /tickets/my`, `GET /tickets/{id}/qr` | Заголовок `X-User-ID` |
| Ticket | `POST /tickets/verify` | Заголовки `X-User-ID` и `X-Role: verifier` |

Заголовки пользователя и роли имитируют авторизацию для локального запуска. Оплата также имитируется. Создание мероприятия доступно через локальный Catalog API. Цена задаётся в копейках, дата — в RFC 3339. Срок брони по умолчанию составляет 15 минут.

## Проверка в Swagger UI

Открой [Swagger UI](http://127.0.0.1:8083). Нажми **Authorize**, введи `42` в поле `UserID` и нажми **Authorize** в диалоге. Для каждого запроса используй **Try it out → Execute**.

| Шаг | Запрос | Что проверить |
|---|---|---|
| 1 | `POST /catalog/events` | Отправь готовый пример. При `201` запомни `id` мероприятия и `seats[0].id`. |
| 2 | `GET /booking/events/{id}/availability` | Подставь ID мероприятия. У нового места должно быть `available: true`. Этот вызов Booking обращается к Catalog по gRPC. |
| 3 | `POST /booking/orders` | Введи `event_id` и `seat_id` из первого ответа. При `201` запомни ID заказа. |
| 4 | `POST /booking/orders/{id}/pay` | Подставь ID заказа. В ответе `200` статус должен быть `paid`. |
| 5 | `GET /ticket/tickets/my` | Найди билет с нужным `order_id`. Если его ещё нет, подожди пару секунд и повтори запрос. Запомни `id` билета и `qr_uuid`. |
| 6 | `GET /ticket/tickets/{id}/qr` | Подставь ID билета. Сервер вернёт PNG. |
| 7 | `POST /ticket/tickets/verify` | Выбери `X-Role: verifier` и подставь в JSON `event_id` и `qr_uuid`. Первый скан вернёт `200`, повторный — `409`. |

Порт Swagger UI можно переопределить переменной `SWAGGER_PORT`.

## Проверка через curl

Примеры используют `jq`.

```sh
event=$(curl -fsS http://127.0.0.1:8080/events -H 'Content-Type: application/json' -d '{
  "name": "Концерт",
  "event_date": "2027-03-20T19:00:00+05:00",
  "seats": [{"sector":"A","row_num":1,"seat_num":1,"price_kopecks":150000}]
}')
event_id=$(printf '%s' "$event" | jq -r '.id')
seat_id=$(printf '%s' "$event" | jq -r '.seats[0].id')
curl -fsS "http://127.0.0.1:8081/events/$event_id/availability"

order=$(curl -fsS http://127.0.0.1:8081/orders -H 'X-User-ID: 42' \
  -H 'Content-Type: application/json' -d "{\"event_id\":$event_id,\"seat_id\":$seat_id}")
order_id=$(printf '%s' "$order" | jq -r '.id')
curl -fsS -X POST "http://127.0.0.1:8081/orders/$order_id/pay" -H 'X-User-ID: 42'
```

Билет выпускается асинхронно. Если список ещё пуст, повтори запрос.

```sh
tickets=$(curl -fsS http://127.0.0.1:8082/tickets/my -H 'X-User-ID: 42')
ticket=$(printf '%s' "$tickets" | jq --argjson id "$order_id" '.[] | select(.order_id == $id)')
ticket_id=$(printf '%s' "$ticket" | jq -r '.id')
qr_uuid=$(printf '%s' "$ticket" | jq -r '.qr_uuid')
curl -fsS "http://127.0.0.1:8082/tickets/$ticket_id/qr" -H 'X-User-ID: 42' -o /tmp/ticket.png
curl -i http://127.0.0.1:8082/tickets/verify -H 'X-User-ID: 100' -H 'X-Role: verifier' \
  -H 'Content-Type: application/json' -d "{\"event_id\":$event_id,\"qr_uuid\":\"$qr_uuid\"}"
```

Первый скан возвращает `200`, повторный — `409`.

## Тесты

```sh
go test ./...
go vet ./...
sh scripts/coverage.sh
```

Проверка покрытия запускает отдельные PostgreSQL, Redis и Kafka. В отчёт входят рукописные Go-пакеты, включая команды запуска. Сгенерированный protobuf-код исключён. Минимальный порог — 70%.

## Генерация gRPC, Gateway и Swagger

Для генерации нужны `protoc`, Python 3 и четыре Go-генератора в `PATH`.

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.27.3
sh scripts/generate.sh
```

Контракты и HTTP-маршруты описаны в `api/*_api/*.proto`. Генерация обновляет Go-код в `internal/pb` и общий `api/swagger/swagger.json`.
