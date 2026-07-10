# CLAUDE.md — Backend (`apps/api`)

Go HTTP server that streams date itineraries over Server-Sent Events. Deploys to
Render. Standard library only in the MVP — no web framework, no external deps.

## Run

```bash
pnpm dev:api        # from repo root → http://localhost:8080
# or directly:
go run ./cmd/server
go test ./...
```

Requires Go 1.22+ (uses method-based `ServeMux` patterns like `GET /path`).

## Endpoints

| Method + path | Purpose |
| --- | --- |
| `GET /healthz` | health check for Render |
| `GET /api/itinerary/stream?duration=<hours>&budget=<dollars>` | SSE itinerary stream |

The stream emits:

```
event: stop
data: {"id":"coffee-1","order":1,"title":"…", … }

event: stop
data: { … }

event: done
data: {"totalCost":118,"totalMinutes":205,"stopCount":4}
```

(plus `event: error` if generation fails mid-stream).

## Package layout

```
cmd/server/main.go          wiring: config → generator → mux → graceful shutdown
internal/
  config/config.go          env config (AWS/Supabase fields are scaffold-only)
  handler/itinerary.go      parses+clamps params, drives the SSE stream
  handler/middleware.go     CORS + /healthz
  service/model.go          Stop/Params/Summary — mirrors packages/shared types
  service/itinerary.go      Generator interface + MockGenerator (fit-to-budget)
  service/itinerary_test.go unit tests for budget fit + streaming
  stream/sse.go             minimal SSE writer (sets headers, flushes per event)
  bedrock/client.go         SCAFFOLD: Bedrock-backed Generator (stub)
  supabase/client.go        SCAFFOLD: persistence client (stub)
```

## The key abstraction: `service.Generator`

```go
type Generator interface {
    Generate(ctx context.Context, p Params, emit func(Stop) error) (Summary, error)
}
```

The handler doesn't know or care where stops come from. It calls `Generate`,
forwards each emitted stop as an SSE `stop` event, then sends `done`. This is the
seam:

- **MVP:** `main.go` uses `service.NewMockGenerator()` — curated stops greedily
  fit to the time + budget envelope, emitted with a small delay to exercise real
  streaming end-to-end.
- **Later:** swap in `bedrock.New(...)` (already implements `Generator`). Parse
  the Bedrock `InvokeModelWithResponseStream` chunks and call `emit(stop)` as
  each stop is produced. **No handler or frontend changes needed.**

## Streaming rules

- `stream.NewWriter` sets `text/event-stream`, disables caching and proxy
  buffering (`X-Accel-Buffering: no` matters on Render), and flushes after every
  event. Always flush per event or the client won't see incremental output.
- Respect `r.Context()` — it cancels when the client disconnects. `Generate`
  checks `ctx.Done()` and stops; don't keep producing into a dead connection.
- No `WriteTimeout` on the server — SSE responses are long-lived.

## Scaffold-only packages

`bedrock` and `supabase` are intentionally not imported by the running app. Their
`New(...)`/methods return "not implemented" errors so nobody ships a silently
broken path. When implementing Bedrock, add the AWS SDK v2 deps (see the comment
header in `bedrock/client.go`) and run `go mod tidy`.

## Keep the contract in sync

`service.Stop/Params/Summary` JSON tags ARE the wire format. If you change them,
update `packages/shared/src/index.ts` and the frontend SSE parser in
`apps/web/lib/stream.ts`.

## Deploy (Render)

`render.yaml` defines a Docker web service built from `apps/api/Dockerfile`
(distroless, static binary). Health check = `/healthz`. Set `ALLOWED_ORIGIN` to
the Vercel frontend URL. AWS/Supabase env vars are placeholders until those
integrations land.
