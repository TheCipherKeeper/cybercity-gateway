# CyberCity Gateway

Единственный browser-facing сервис CyberCity. Принимает HTTP/WS-запросы UI,
читает локальные проекции событий и публикует команды в Redpanda; к другим
сервисам по HTTP/gRPC не обращается.

**Стек:** Go  
**Брокер:** Redpanda (Kafka API)  
**Хаб:** [TheCipherKeeper/cybercity](https://github.com/TheCipherKeeper/cybercity)

## Что делает

Текущая bootstrap-версия предоставляет `GET /healthz` и готовую точку сборки
HTTP-сервера. Версионированный API, брокерные адаптеры и локальная read model
добавляются отдельными продуктовыми задачами хаба.

## Модули

| Модуль | Роль | Топики |
|---|---|---|
| `gateway` | HTTP/WS, команды и read model | publish: `city.commands`; consume: `city.state.updated` |

Контракт реализованной bootstrap-поверхности — в `docs/specs/gateway.md`.

## Локальный запуск

```bash
cp .env.example .env
docker compose up --build
```

## Проверка

```bash
go test ./...
go vet ./...
```

Методология — [TheCipherKeeper/ai-project-template](https://github.com/TheCipherKeeper/ai-project-template),
точная версия закреплена в `.methodology.yml`.

## Лицензия

Код — MIT, документация — CC BY 4.0.
