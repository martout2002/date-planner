# Date Planner

A pixel-UI date planning web app. Pick how long you want the date to be and your
budget, and get a generated itinerary streamed in card-by-card.

## Stack

- **Monorepo:** Turborepo + pnpm
- **Frontend:** Next.js (App Router) · TypeScript · React · Tailwind · Framer Motion
- **Backend:** Go (net/http) with Server-Sent Events streaming
- **AI (scaffold only):** AWS Bedrock client structure
- **Data (scaffold only):** Supabase client structure
- **Deploy:** Vercel (web) · Render (api) · Supabase (db)

## Layout

```
date-planner/
├── apps/
│   ├── web/      Next.js frontend (Vercel)
│   └── api/      Go backend, SSE streaming (Render)
├── packages/
│   └── shared/   Shared TS types
├── turbo.json
└── pnpm-workspace.yaml
```

## Develop

```bash
pnpm install          # install JS deps
pnpm dev              # runs web + api together via turbo
# or individually:
pnpm dev:web          # http://localhost:3000
pnpm dev:api          # http://localhost:8080
```

The Go app has a thin package.json wrapper so Turbo can orchestrate it. You need
Go 1.22+ installed locally.

## How streaming works

The form posts budget + duration to the Go backend `GET /api/itinerary/stream`.
The backend emits Server-Sent Events (one itinerary stop per event). The frontend
consumes the stream with the Fetch `ReadableStream` API and animates each card in
as it arrives. In the MVP the stops come from in-memory mock data; the Bedrock
package is where real generation plugs in later.

See `CLAUDE.md` in the root, `apps/web`, and `apps/api` for guidance.
