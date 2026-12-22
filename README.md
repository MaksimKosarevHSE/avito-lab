# Trip Service

Сервис поездок с HTTP- и gRPC-интерфейсами. Он создаёт и завершает поездки,
сохраняет координаты, отправляет события в Kafka и обрабатывает команды создания
поездок. Данные хранятся в PostgreSQL, телеметрия отправляется через
OpenTelemetry.

## Запуск

Нужны Go 1.25+, Docker, GNU Make и `tripgoctl`.

```bash
go mod download
tripgoctl cluster start
tripgoctl environment start
tripgoctl connect

make generate
make migrate
make run
```

Настройки читаются из переменных окружения. Их полный список и значения для
локального запуска находятся в `.env.example`; `tripgoctl` записывает адреса
поднятого окружения в `.env`.

По умолчанию HTTP-сервер слушает `localhost:8080`, а gRPC-сервер —
`localhost:9091`.

```bash
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready

grpcurl -plaintext localhost:9091 list
grpcurl -plaintext -d '{"service":""}' \
  localhost:9091 grpc.health.v1.Health/Check
```

`/health` проверяет, что процесс работает, а `/ready` дополнительно проверяет
PostgreSQL. На gRPC-сервере включены health check и reflection.

## API

HTTP API:

| Метод | Путь | Назначение |
|---|---|---|
| `POST` | `/api/v1/trips` | создать поездку |
| `GET` | `/api/v1/trips/{tripId}` | получить поездку |
| `POST` | `/api/v1/trips/{tripId}/finish` | завершить поездку |
| `POST` | `/api/v1/trips/{tripId}/positions` | добавить координату |
| `GET` | `/api/v1/trips/{tripId}/positions` | получить маршрут |

gRPC-сервис предоставляет те же операции: `CreateTrip`, `GetTrip`,
`FinishTrip`, `AddPosition`, `ListPositions`. Доменные ошибки централизованно
преобразуются в `INVALID_ARGUMENT`, `NOT_FOUND`, `FAILED_PRECONDITION`,
`ALREADY_EXISTS` или `INTERNAL`.

`WatchTripPositions` в реальном времени отправляет новые координаты поездки.
Для каждого подписчика используется отдельный ограниченный буфер. Медленный
клиент отключается с `RESOURCE_EXHAUSTED`, завершение поездки закрывает поток, а
остановка сервиса возвращает `UNAVAILABLE`.

```bash
grpcurl -plaintext -d '{"trip_id":"<TRIP_ID>"}' \
  localhost:9091 tripgo.trip.v1.TripService/WatchTripPositions
```

## Kafka

| Топик | Назначение |
|---|---|
| `trip.events.v1` | события сервиса |
| `trip.commands.v1` | входящие команды |
| `trip.commands.v1.dlq` | команды, которые не удалось обработать |

После завершения поездки публикуется JSON-событие `trip.completed`:

- ключ сообщения — `trip_id`;
- заголовки — `event_type`, `event_id`, `content-type=application/json`;
- `event_id` в заголовке совпадает с `event_id` в теле.

Событие публикуется после фиксации транзакции PostgreSQL. Поэтому без
transactional outbox оно может быть потеряно, если процесс остановится между
коммитом в БД и успешной публикацией в Kafka. Ошибка публикации логируется и
учитывается в метрике, но уже выполненный запрос завершения поездки остаётся
успешным.

Consumer с группой `trip-service` читает команды из `trip.commands.v1`.
Сообщения одной партиции обрабатываются последовательно, разные партиции —
параллельно. Offset коммитится вручную только после обработки сообщения.

`command_id` сохраняется в inbox-таблице в одной транзакции с созданием
поездки. Повторная команда не создаёт вторую поездку. Некорректное сообщение
копируется в DLQ вместе с исходными ключом, телом и заголовками. Дополнительно
записываются:

- `dlq.reason` и `dlq.error`;
- `dlq.original_topic`, `dlq.original_partition`, `dlq.original_offset`;
- `dlq.occurred_at`.

После успешной публикации в DLQ offset исходной команды коммитится, и consumer
продолжает работу. Если публикация в DLQ не удалась, offset не коммитится.

## Push Service

Фоновый сканер находит активные поездки, по которым давно не приходили
координаты, и помещает их в ограниченную приоритетную очередь. Worker pool
отправляет запросы в Push Service.

Транспорт выбирается через `PUSH_TRANSPORT`: `grpc` используется по умолчанию,
`http` оставлен как альтернативная реализация. gRPC-соединение создаётся один
раз и переиспользуется, каждый вызов ограничен `PUSH_REQUEST_TIMEOUT`.

## Наблюдаемость

JSON-логи пишутся в stdout, метрики и трейсы отправляются в OpenTelemetry
Collector. В Jaeger можно проследить запрос через HTTP/gRPC, PostgreSQL, Kafka
producer и consumer. W3C TraceContext передаётся через gRPC metadata и Kafka
headers.

Основные метрики лабораторной №4:

- `rpc.server.duration`, `rpc.client.duration`;
- `messaging.publish.duration`;
- `tripgo.events.published`, `tripgo.commands.consumed`;
- `tripgo.consumer.lag`.

## Проверки

```bash
make generate          # генерация OpenAPI, protobuf и моков
make lint              # статический анализ
make test-unit         # unit-тесты с race detector
make test-integration  # PostgreSQL и Redpanda через Testcontainers
make test              # все тесты
```

Для интеграционных тестов должен быть запущен Docker. Сгенерированный код после
`make generate` не должен изменяться:

```bash
make generate
git diff --exit-code -- api internal/generated \
  internal/usecase/trip internal/http/trip internal/grpc/trip
```

## Завершение работы

При получении сигнала сервис прекращает принимать запросы, останавливает
consumer и открытые стримы, даёт текущим операциям завершиться в пределах
`SHUTDOWN_TIMEOUT`, после чего закрывает gRPC-соединения, Kafka и PostgreSQL.
