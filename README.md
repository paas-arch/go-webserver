# go-webserver

HTTP-сервер и генератор кода из OpenAPI для бэкендов на Go. Им пользуются панель paas и шаблон `paas-arch/boilerplate-go-clean`, а через шаблон — сервисы клиентов.

## Что внутри

- `webserver` (корень) — сервер на chi: идентификатор запроса, адрес клиента с учётом доверенных прокси, перехват паники, ответы 404 и 405 в JSON, встроенный `/health`.
- `request`, `response`, `router`, `hctx`, `validation`, `tools` — то, что зовёт сгенерированный код.
- `codegen` — генератор: читает `api/schema.yaml` и пишет пакет на каждую операцию.

## Подключение

```sh
go get github.com/paas-arch/go-webserver@latest
go get -tool github.com/paas-arch/go-webserver/codegen
go tool codegen -spec api/schema.yaml -out internal/generated/api/schema -module <путь модуля сервиса>
```

Генератор берётся из той же версии модуля, что и сервер: после обновления библиотеки перегенерируй код.

```go
ws, err := webserver.NewServer(
	webserver.WithRecommendedSettings(webserver.RecommendedSettings{Port: 8080, Logger: log}),
	webserver.WithHandler(greetingsCreatePostSchema.Handle(method)),
)
```

Рабочий пример с четырьмя ручками, middleware и тестом — в папке [`example/`](example/).

Опции: `WithWriteTimeout` (30 секунд), `WithMaxBodyBytes` (1 МиБ), `WithInternalErrorMessage`, `WithPatternMW`, `WithGlobalMW`, `WithFallback`.

`/health` отвечает 200, пока процесс жив: по нему панель понимает, что сервис запущен.

## Версии

Версия — тег `vX.Y.Z` на `main`. До `v1` ломающая правка API идёт новой минорной версией; шаги переноса для сервисов клиентов пишутся в `CHANGELOG.md` шаблона.
