# inspect-request-upload

Интеграционный PoC: эвристика **исходящей** загрузки файла (шаблон `any-file-upload-heuristic`).

Требования: API (`go run ./cmd serve`), тестовый инстанс, MITM.

```powershell
go run ./attack-and-tests/inspect-request-upload
```

HTTP lab: `127.0.0.1:9090` (`/upload/echo`, `/public`). Скрипт Lua — `internal/proxy/inspect/test/testscripts/upload_file_heuristic.lua` (копия в `aclrun/testdata/`).

Unit-тесты вариантов: `go test ./internal/proxy/inspect/test/ -run UploadHeuristic`.