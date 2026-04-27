# Network Homework: Notes Service

Данный проект реализует сервис управления заметками, удовлетворяющий всем требованиям:

- **API:** Поддерживаются REST, gRPC и SOAP.
- **Операции:** Добавление, удаление, просмотр списка, просмотр одной заметки, редактирование описания.
- **Хранилище:** PostgreSQL с шардированием (2 инстанса базы данных).
- **Архитектура:** Несколько экземпляров бэкенда за кастомным балансировщиком.
- **Таймауты и отказоустойчивость:** Балансировщик имеет таймаут 2 секунды. При недоступности сервиса срабатывает Circuit Breaker, который перестает маршрутизировать запросы на упавший узел, пока health-чек снова не станет успешным.
- **Безопасность:** Балансировщик терминирует HTTPS (самоподписанные сертификаты генерируются автоматически).
- **Балансировщик:** Написан с нуля на Go. Поддерживает проксирование HTTP (REST, SOAP) и HTTP/2 (gRPC) трафика.

## Структура проекта

- `proto/` - protobuf-схемы и сгенерированный код для gRPC.
- `backend/` - код основного сервиса.
  - `storage/` - слой работы с БД (шардированный PostgreSQL).
  - `api/rest/` - REST API.
  - `api/grpc/` - gRPC API.
  - `api/soap/` - SOAP API.
- `balancer/` - кастомный балансировщик (L7), поддерживающий HTTPS, HTTP/1.1 и HTTP/2 (gRPC) с Health Check и Circuit Breaker.
- `certs/` - директория для SSL сертификатов балансировщика.

## Как собрать и запустить

Для запуска всего проекта используется Docker Compose.

1. Убедитесь, что у вас установлен Docker и Docker Compose.
2. Сгенерируйте self-signed сертификат для HTTPS-балансировщика:

```bash
mkdir -p certs
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout certs/server.key \
  -out certs/server.crt \
  -subj "/CN=localhost"
```

3. В корне проекта выполните команду:

```bash
docker-compose up --build
```

Docker Compose поднимет:
- 2 инстанса PostgreSQL (`db1` на порту 5432, `db2` на порту 5433).
- 2 инстанса бэкенда (`backend1`, `backend2`).
- 2 инстанса балансировщика (`balancer1` на порту 443, `balancer2` на порту 444).

## Примеры запросов

Поскольку балансировщик использует самоподписанный сертификат, в запросах необходимо использовать флаг `-k` (или `--insecure`) для curl.

### REST API

**Добавить заметку:**
```bash
curl -k -X POST https://localhost/api/rest/notes \
  -H "Content-Type: application/json" \
  -d '{"title": "My Note", "description": "This is a test note"}'
```

**Получить список заметок:**
```bash
curl -k -X GET https://localhost/api/rest/notes
```

**Получить одну заметку (замените {id} на реальный UUID):**
```bash
curl -k -X GET https://localhost/api/rest/notes/{id}
```

**Обновить описание заметки:**
```bash
curl -k -X PUT https://localhost/api/rest/notes/{id} \
  -H "Content-Type: application/json" \
  -d '{"description": "Updated description"}'
```

**Удалить заметку:**
```bash
curl -k -X DELETE https://localhost/api/rest/notes/{id}
```

### SOAP API

SOAP API доступно по адресу `https://localhost/api/soap`.

**Добавить заметку:**
```bash
curl -k -X POST https://localhost/api/soap \
  -H "Content-Type: text/xml" \
  -d '<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/">
  <Body>
    <AddNoteRequest>
      <title>SOAP Note</title>
      <description>Created via SOAP</description>
    </AddNoteRequest>
  </Body>
</Envelope>'
```

**Получить список заметок:**
```bash
curl -k -X POST https://localhost/api/soap \
  -H "Content-Type: text/xml" \
  -d '<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/">
  <Body>
    <ListNotesRequest/>
  </Body>
</Envelope>'
```

**Получить одну заметку (замените {id} на реальный UUID):**
```bash
curl -k -X POST https://localhost/api/soap \
  -H "Content-Type: text/xml" \
  -d '<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/">
  <Body>
    <GetNoteRequest>
      <id>{id}</id>
    </GetNoteRequest>
  </Body>
</Envelope>'
```

**Обновить описание заметки:**
```bash
curl -k -X POST https://localhost/api/soap \
  -H "Content-Type: text/xml" \
  -d '<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/">
  <Body>
    <UpdateNoteRequest>
      <id>{id}</id>
      <description>Updated via SOAP</description>
    </UpdateNoteRequest>
  </Body>
</Envelope>'
```

**Удалить заметку:**
```bash
curl -k -X POST https://localhost/api/soap \
  -H "Content-Type: text/xml" \
  -d '<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns="http://schemas.xmlsoap.org/soap/envelope/">
  <Body>
    <DeleteNoteRequest>
      <id>{id}</id>
    </DeleteNoteRequest>
  </Body>
</Envelope>'
```

### gRPC API

Для тестирования gRPC можно использовать утилиту `grpcurl`.
Поскольку используется самоподписанный сертификат, добавьте флаг `-insecure`.

**Добавить заметку:**
```bash
grpcurl -insecure -d '{"title":"gRPC Note","description":"Created via gRPC"}' \
  localhost:443 note.NoteService/AddNote
```

**Получить список заметок:**
```bash
grpcurl -insecure localhost:443 note.NoteService/ListNotes
```

**Получить одну заметку (замените {id} на реальный UUID):**
```bash
grpcurl -insecure -d '{"id":"{id}"}' \
  localhost:443 note.NoteService/GetNote
```

**Обновить описание заметки:**
```bash
grpcurl -insecure -d '{"id":"{id}","description":"Updated via gRPC"}' \
  localhost:443 note.NoteService/UpdateNote
```

**Удалить заметку:**
```bash
grpcurl -insecure -d '{"id":"{id}"}' \
  localhost:443 note.NoteService/DeleteNote
```

## Тестирование отказоустойчивости (Circuit Breaker)

Вы можете остановить один из бэкендов, чтобы проверить работу балансировщика:

```bash
docker-compose stop backend1
```

Балансировщик обнаружит падение `backend1` (health-чек вернет ошибку) и перестанет направлять на него запросы, отправляя все запросы на `backend2`. Как только вы снова запустите `backend1` (`docker-compose start backend1`), балансировщик возобновит маршрутизацию на него.
