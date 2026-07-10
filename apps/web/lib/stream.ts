import type {
  Stop,
  ItineraryParams,
  DoneEvent,
} from "@date-planner/shared";
import { buildMockStops } from "./mockData";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export interface StreamHandlers {
  onStop: (stop: Stop) => void;
  onDone: (summary: DoneEvent) => void;
  onError: (message: string) => void;
}

/**
 * Streams an itinerary from the Go backend over Server-Sent Events.
 *
 * We use fetch + ReadableStream (not EventSource) so we can send query params
 * cleanly and abort easily. If the backend is unreachable, we fall back to
 * streaming local mock data so the UI is always demoable.
 *
 * Returns an abort function.
 */
export function streamItinerary(
  params: ItineraryParams,
  handlers: StreamHandlers,
): () => void {
  const controller = new AbortController();

  (async () => {
    const qs = new URLSearchParams({ duration: String(params.durationHours), budget: String(params.budget) });
    if (params.vibe) qs.set("vibe", params.vibe);
    if (params.places?.length) {
      params.places.forEach(p => qs.append("places", p));
    }
    const url = `${API_URL}/api/itinerary/stream?${qs}`;
    try {
      const res = await fetch(url, {
        signal: controller.signal,
        headers: { Accept: "text/event-stream" },
      });
      if (!res.ok || !res.body) {
        throw new Error(`backend responded ${res.status}`);
      }
      await consumeSse(res.body, controller.signal, handlers);
    } catch (err) {
      if (controller.signal.aborted) return;
      // Backend down → graceful local fallback.
      await streamMock(params, controller.signal, handlers);
    }
  })();

  return () => controller.abort();
}

/** Parses an SSE byte stream into typed events. */
async function consumeSse(
  body: ReadableStream<Uint8Array>,
  signal: AbortSignal,
  handlers: StreamHandlers,
) {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";

  while (!signal.aborted) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });

    // SSE events are separated by a blank line.
    let sep: number;
    while ((sep = buffer.indexOf("\n\n")) !== -1) {
      const raw = buffer.slice(0, sep);
      buffer = buffer.slice(sep + 2);
      dispatch(raw, handlers);
    }
  }
}

function dispatch(raw: string, handlers: StreamHandlers) {
  let event = "message";
  const dataLines: string[] = [];
  for (const line of raw.split("\n")) {
    if (line.startsWith("event:")) event = line.slice(6).trim();
    else if (line.startsWith("data:")) dataLines.push(line.slice(5).trim());
  }
  if (dataLines.length === 0) return;
  const data = dataLines.join("\n");

  try {
    if (event === "stop") handlers.onStop(JSON.parse(data) as Stop);
    else if (event === "done") handlers.onDone(JSON.parse(data) as DoneEvent);
    else if (event === "error")
      handlers.onError((JSON.parse(data) as { message: string }).message);
  } catch {
    /* ignore malformed frame */
  }
}

/** Local fallback: emit mock stops with a delay to mimic streaming. */
async function streamMock(
  params: ItineraryParams,
  signal: AbortSignal,
  handlers: StreamHandlers,
) {
  const stops = buildMockStops(params);
  let totalCost = 0;
  let totalMinutes = 0;
  for (const stop of stops) {
    if (signal.aborted) return;
    await delay(450);
    handlers.onStop(stop);
    totalCost += stop.costPerCouple;
    totalMinutes += stop.durationMinutes;
  }
  if (signal.aborted) return;
  handlers.onDone({ totalCost, totalMinutes, stopCount: stops.length });
}

const delay = (ms: number) => new Promise((r) => setTimeout(r, ms));
