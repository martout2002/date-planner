# CLAUDE.md — Frontend (`apps/web`)

Next.js (App Router) + TypeScript + Tailwind + Framer Motion. Deploys to Vercel.

## Run

```bash
pnpm dev:web        # from repo root → http://localhost:3000
```

Needs `NEXT_PUBLIC_API_URL` pointing at the Go backend (default
`http://localhost:8080`). If the backend is down, the app falls back to local
mock streaming so it always renders.

## File map

```
app/
  layout.tsx        loads pixel + mono fonts, global styles
  page.tsx          the one screen: form on the left, stream on the right
  globals.css       pixel primitives, neutral theme, chunky range slider
components/
  PixelButton.tsx   chunky button; press collapses the offset shadow
  ItineraryForm.tsx duration + budget sliders — the whole user story
  ItineraryStream.tsx   renders streamed stops + running total
  StopCard.tsx      one itinerary stop, animates in on arrival
lib/
  stream.ts         SSE client (fetch + ReadableStream) with mock fallback
  mockData.ts       offline itinerary data + greedy fit-to-budget builder
```

Shared API types come from `@date-planner/shared` — never redefine `Stop` /
`ItineraryParams` here; import them.

## Design rules (enforce these)

- **Pixel UI.** No `border-radius` (it's set to 0 in the theme). Use
  `.pixel-border` (3px solid) and `.pixel-shadow` / the `shadow-pixel*` utilities
  (hard offset, no blur) for depth.
- **Neutral theme.** stone/zinc grays via CSS vars `--bg`, `--fg`, `--muted`,
  `--line`; one muted accent (`accent`). Dark mode via `prefers-color-scheme`.
- **No gradients.** Flat fills only — don't add `bg-gradient-*`.
- **Fonts are deliberate, not generic.** `font-pixel` (Press Start 2P) for
  headings/labels; `font-mono` (Space Mono) for body. Don't fall back to system
  sans.
- **Framer Motion** for entrance/stream motion. Keep it `tween`, short
  durations, no springy bounce — it should feel crisp, like the pixels.

## Streaming on the client

`lib/stream.ts` calls `GET /api/itinerary/stream?duration=&budget=` and parses
the SSE frames manually (so we can pass query params and abort cleanly — that's
why it's `fetch` + `ReadableStream`, not `EventSource`). It exposes
`onStop` / `onDone` / `onError` callbacks and returns an abort function. `page.tsx`
appends each `stop` to state as it arrives; `StopCard` animates it in.

If you change the event shape, update `packages/shared` and the Go backend too.

## Deploy (Vercel)

`vercel.json` builds via Turbo from the repo root. Set `NEXT_PUBLIC_API_URL` to
the Render backend URL in the Vercel project env. Root directory = `apps/web`.
