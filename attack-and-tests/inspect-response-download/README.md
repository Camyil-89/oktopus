# inspect-response-download

Интеграция **response** Lua-инспекции: блокировка опасных скачиваний по расширению и по magic-байтам (PE / `MZ`), в т.ч. когда имя файла `test.txt`, а тело — исполняемый заголовок.

Нужен `go run ./cmd serve` (MITM на тестовом инстансе `attack-and-tests`).

```bash
go run ./attack-and-tests/inspect-response-download
```

| Кейс | Ожидание |
|------|----------|
| `/download/safe.txt` | allow (200, текст) |
| `/download/by-ext/setup.exe` | deny (403) по расширению |
| `/download/by-magic` | deny по `response_body_magic` / префиксу MZ |
| `/download/disguised` (`filename=test.txt`, тело MZ) | deny по magic, не по расширению |

`RESULT: OK` — все четыре проверки совпали.