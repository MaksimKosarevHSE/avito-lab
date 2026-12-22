# Trip Service

Сервис поездок с HTTP- и gRPC-интерфейсами. Он создаёт и завершает поездки,
сохраняет координаты, отправляет события в Kafka и обрабатывает команды создания
поездок. Данные хранятся в PostgreSQL, телеметрия отправляется через
OpenTelemetry.

[Презентация проекта (.pptx)](docs/TripGo.pptx)

## Архитектура

HTTP- и gRPC-хендлеры и обработчик Kafka-команд вызывают общие сценарии из
[`internal/usecase`](internal/usecase). Правила поездки живут в
[`internal/domain`](internal/domain). Usecase задаёт интерфейсы репозиториев и
публикации событий, а [контейнер](internal/container) передаёт реализации для
PostgreSQL и Kafka.

```text
HTTP / gRPC / команды Kafka
  └── usecase
      ├── домен
      ├── PostgreSQL — поездки и координаты
      └── Kafka — события о завершении

Сканер → приоритетная очередь → воркеры → Push Service
```

| Лаба | Что добавилось |
|---|---|
| [1](https://github.com/MaksimKosarevHSE/avito-lab/pull/1) | HTTP API, PostgreSQL, история статусов и идемпотентное создание поездки. |
| [2](https://github.com/MaksimKosarevHSE/avito-lab/pull/2) | Разделение на слои, JSON-логи, метрики, трассировка и тесты с PostgreSQL. |
| [3](https://github.com/MaksimKosarevHSE/avito-lab/pull/3) | История координат, сканер активных поездок, приоритетная очередь и пул воркеров. |
| [4](https://github.com/MaksimKosarevHSE/avito-lab/pull/4) | gRPC и стрим координат, команды и события Kafka, дедупликация и DLQ. |

## Запуск

Нужны Go 1.25+, запущенный Docker, GNU Make, `tripgoctl` и `protoc` для
генерации кода. В примерах используются `curl` и `grpcurl`, в демо также
понадобятся `jq` и `uuidgen`.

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

## Демо

После запуска сервиса создай поездку в отдельном терминале. Новый ID водителя
позволяет повторить демо при наличии активных поездок в базе.

```bash
RPC=tripgo.trip.v1.TripService
TRIP_ID=$(grpcurl -plaintext -d @ localhost:9091 "$RPC/CreateTrip" <<JSON | jq -er '.id'
{
  "userId": "$(uuidgen)",
  "driverId": "$(uuidgen)",
  "startPoint": {"latitude": 55.75, "longitude": 37.61},
  "endPoint": {"latitude": 55.77, "longitude": 37.64},
  "price": "450"
}
JSON
)
printf '%s\n' "$TRIP_ID"
```

В соседнем терминале запусти подписку и вставь ID поездки.

```bash
read -r -p 'ID поездки: ' TRIP_ID
grpcurl -plaintext -d "{\"tripId\":\"$TRIP_ID\"}" \
  localhost:9091 tripgo.trip.v1.TripService/WatchTripPositions
```

Вернись в терминал, где создал поездку, и отправь точку. Она должна появиться
в терминале с подпиской.

```bash
grpcurl -plaintext -d @ localhost:9091 "$RPC/AddPosition" <<JSON
{
  "tripId": "$TRIP_ID",
  "coordinates": {"latitude": 55.76, "longitude": 37.62},
  "recordedAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
JSON

grpcurl -plaintext -d "{\"tripId\":\"$TRIP_ID\"}" localhost:9091 "$RPC/FinishTrip"
```

`FinishTrip` возвращает `TRIP_STATUS_COMPLETED`, а подписка завершается.
В Redpanda Console открой `trip.events.v1` и найди `trip.completed` с ключом
поездки. Адреса Console и Jaeger показывает `tripgoctl connect`. В Jaeger можно
открыть трейс `FinishTrip` и посмотреть запросы к PostgreSQL и публикацию в Kafka.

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

JSON дашборда для gRPC и Kafka лежит в
[`observability/grafana/trip-service-lab-04.json`](observability/grafana/trip-service-lab-04.json).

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
make test-report       # все тесты с записью вывода в файл
```

`make test-report` выводит результат в терминал и сохраняет его в
`artifacts/test-results/test.log`. Каждый запуск перезаписывает файл.

Для интеграционных тестов должен быть запущен Docker. Сгенерированный код после
`make generate` не должен изменяться. Это можно проверить так.

```bash
make generate
git diff --exit-code -- api internal/generated \
  internal/usecase/trip internal/http/trip internal/grpc/trip
```

На коммите [`1017147`](https://github.com/MaksimKosarevHSE/avito-lab/commit/1017147600fc742b8adae69f017abaace5200e24)
прошли `make generate` без изменений, `make lint` и `make test-unit` с
race detector.

- При замедлении Push Service очередь росла и сократилась после восстановления.
  В [PR лабы 3](https://github.com/MaksimKosarevHSE/avito-lab/pull/3#метрики)
  есть графики. В [тесте воркера](internal/worker/positions/worker_pool_test.go)
  после паники на первой задаче воркер выполняет вторую, а первую можно снова
  поставить в очередь.
- Некорректная команда уходит в DLQ, после чего consumer обрабатывает следующую
  запись в той же партиции. См. [тест consumer](internal/consumer/tripcommands/consumer_test.go)
  и [пример с логом](https://github.com/MaksimKosarevHSE/avito-lab/pull/4#dlq).
  [Тест завершения поездки](internal/usecase/trip/finish/observability_test.go)
  проверяет успешный `FinishTrip` при ошибке публикации события.

## Завершение работы

При получении сигнала сервис прекращает принимать запросы, останавливает
consumer и открытые стримы, даёт текущим операциям завершиться в пределах
`SHUTDOWN_TIMEOUT`, после чего закрывает gRPC-соединения, Kafka и PostgreSQL.
