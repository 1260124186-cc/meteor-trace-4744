# Meteor Trace

Meteor Trace provides a local HTTP service for observatory operators. It records observation sessions and telemetry packets in memory, then exposes a timeline summary with signal statistics and gap warnings.

## Structure
- `cmd/meteortrace`: service entry point.
- `internal/model`: domain entities and status rules.
- `internal/store`: synchronized in-memory session repository.
- `internal/ingest`: packet validation and insertion workflow.
- `internal/summarize`: summary calculations and risk classification.
- `internal/api`: HTTP request decoding and response encoding.
- `internal/server`: routing and service assembly.

## Run
```bash
go build ./...
go test ./...
go run ./cmd/meteortrace
```
The service listens on `:18080`. `METEORTRACE_ADDR` overrides the address.

## API
Create a session with `POST /api/sessions`, append packets with `POST /api/sessions/{id}/packets`, inspect `GET /api/sessions/{id}/summary`, and close with `POST /api/sessions/{id}/close`. The health endpoint is `GET /healthz`.
