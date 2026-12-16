# note_app


## Run
```bash
go run ./cmd/api
```
Server: http://localhost:8080

## Test
```bash
go test ./... -v



## Project structure
- `cmd/api` – entry point
- `internal/model` – Note struct and validation
- `internal/store` – in-memory array storage
- `internal/handler` – HTTP handlers
- `internal/router` – routes