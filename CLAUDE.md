# CLAUDE.md — Root

Guidance for working in this repository. Read this first, then the `CLAUDE.md`
inside `apps/web` or `apps/api` for the area you're touching.

## What this is

Date Planner: a pixel-UI web app where a user chooses a **date duration** and a
**budget**, and receives a generated **itinerary** that streams in stop-by-stop.

Main user story:
> As a user, I want to choose how long the date should be and how much money I
> want to spend, so that I can get an itinerary.

## Monorepo layout

```
date-planner/
├── apps/
│   ├── web/      Next.js frontend  → deploys to Vercel
│   └── api/      Go backend (SSE)  → deploys to Render
├── packages/
│   └── shared/   Shared TypeScript types (Itinerary, Stop, request params)
├── turbo.json            Turbo task graph
├── pnpm-workspace.yaml   pnpm workspaces
└── .env.example          all env vars, documented
```

Tooling: **Turborepo + pnpm**. The Go app carries a thin `package.json` so Turbo
can run/build it alongside the JS packages.

## Commands

| Command | What it does |
| --- | --- |
| `pnpm install` | install JS deps for all workspaces |
| `pnpm dev` | run web + api concurrently |
| `pnpm dev:web` | run only the frontend (`:3000`) |
| `pnpm dev:api` | run only the backend (`:8080`) |
| `pnpm build` | build everything through Turbo |
| `pnpm lint` | lint all workspaces |

## MVP scope (important)

- **Itinerary data lives on the frontend / backend as mock data.** There is no
  real AI call and no database yet.
- **AWS Bedrock and Supabase are scaffolded only.** The packages exist with
  typed interfaces and stubs so they can be implemented later, but nothing in
  the running app depends on them. Do not wire them into the request path unless
  explicitly asked.
- **No auth.** Anonymous use; itineraries are session-only.

## Architecture: how a request flows

1. User fills the form in `apps/web` (duration in hours, budget in dollars).
2. Frontend calls `GET {NEXT_PUBLIC_API_URL}/api/itinerary/stream?duration=…&budget=…`.
3. Go backend streams the itinerary as **Server-Sent Events** — one event per
   stop, plus a terminal `done` event.
4. Frontend reads the stream incrementally and animates each card in with Framer
   Motion as it arrives.

The seam where real generation plugs in later is `apps/api/internal/bedrock`.
Today the service layer returns mock stops; tomorrow it can stream tokens/stops
from Bedrock without changing the handler or the frontend contract.

## Design language (applies to all UI)

- **Pixel UI:** hard edges, no `border-radius`, chunky 2–3px solid borders,
  offset box-shadows for depth. Pixel display font for headings.
- **Neutral theme:** stone/zinc grays, one restrained accent. Light + dark.
- **No gradients.** Flat fills only.
- **No generic/system default fonts for display.** Use the configured pixel font
  for headings and a deliberate mono for body.
- **Framer Motion** for entrance + stream animations; keep them snappy, not bouncy.

## Conventions

- Shared types are the source of truth for the API contract. If you change the
  SSE payload shape, update `packages/shared` and both ends.
- Keep secrets out of the repo. Everything goes through `.env` (see
  `.env.example`); never commit real keys.
- Frontend never imports backend code and vice versa — they talk only over HTTP.

## Deployment

- **Vercel** builds `apps/web` (set root directory to `apps/web`, or use the
  Turbo-aware build). Set `NEXT_PUBLIC_API_URL` to the Render URL.
- **Render** builds `apps/api` from the Dockerfile / Go build. Set `PORT`,
  `ALLOWED_ORIGIN`, and (later) AWS + Supabase env vars.
- **Supabase** hosts the database (scaffold only for now).
