# Пример: заметки

Небольшой сервис на `go-webserver`: четыре ручки, заметки лежат в памяти процесса.

| Ручка | Что показывает |
|---|---|
| `POST /api/v1/notes.create` | JSON-тело, своя проверка длины текста |
| `GET /api/v1/notes.list` | необязательный query-параметр `limit` |
| `GET /api/v1/notes.get` | обязательный query-параметр `id`, ответ 404 |
| `DELETE /api/v1/notes.remove` | middleware на одну ручку: нужен заголовок `X-Api-Key` |

`/health`, ответы 404 и 405 в JSON и перехват паники даёт сама библиотека.

## Запуск

```sh
API_KEY=dev-key make run            # порт 8080; другой порт — PORT=8081
curl -X POST -H 'Content-Type: application/json' -d '{"text":"молоко"}' localhost:8080/api/v1/notes.create
curl 'localhost:8080/api/v1/notes.list?limit=10'
curl 'localhost:8080/api/v1/notes.get?id=1'
curl -X DELETE -H 'X-Api-Key: dev-key' 'localhost:8080/api/v1/notes.remove?id=1'
```

Без `API_KEY` сервис не стартует: удаление осталось бы открытым.

## Что где лежит

- `api/schema.yaml` — договор API. Из него `make codegen` пишет `internal/generated/`: руками там ничего не правим.
- `notes.go` — хранилище и ручки. У каждой операции свой сгенерированный интерфейс `Handler`, поэтому на ручку свой тип.
- `main.go` — сборка сервера: `webserver.WithHandler` на каждую ручку, `webserver.WithPatternMW` для ключа.
- `notes_test.go` — тест ручек без сервера: запрос подменяется заглушкой сгенерированного интерфейса.
- `go.mod` — библиотека в `require`, генератор в `tool`. Версия генератора всегда та же, что у сервера.

## Как добавить ручку

1. Опиши путь и ответы в `api/schema.yaml`.
2. `make codegen`.
3. Напиши тип с методом `Handle` под сгенерированный интерфейс.
4. Подключи его в `main.go`: `webserver.WithHandler(<пакет>.Handle(<ручка>))`.

## Что генератор не делает за тебя

- Не проверяет длину строк и границы чисел: это делает ручка.
- Не отклоняет запрос без обязательного query-параметра: в поле приходит нулевое значение.
- Не подставляет `default` у query-параметров.

Копируешь пример к себе — убери строку `replace` из `go.mod`.
