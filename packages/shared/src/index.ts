// Shared API contract between the Go backend (SSE) and the Next.js frontend.
// This is the single source of truth for the itinerary payload shape.

/** One stop in a date itinerary. */
export interface Stop {
  /** Stable id, used as the React key. */
  id: string;
  /** Order within the itinerary, starting at 1. */
  order: number;
  /** Short label, e.g. "Coffee & people-watching". */
  title: string;
  /** A sentence describing the activity. */
  description: string;
  /** Category tag used for the pixel icon, e.g. "food" | "drinks" | "activity". */
  category: StopCategory;
  /** Estimated minutes spent here. */
  durationMinutes: number;
  /** Estimated cost in whole dollars for two people. */
  costPerCouple: number;
}

export type StopCategory =
  | "food"
  | "drinks"
  | "coffee"
  | "activity"
  | "outdoors"
  | "culture"
  | "dessert";

export type DateVibe = "romantic" | "active" | "foodie" | "artsy";

/** Request parameters the user picks in the form. */
export interface ItineraryParams {
  /** Total date length in hours (e.g. 2, 3, 4, 6). */
  durationHours: number;
  /** Total budget in dollars for the couple. */
  budget: number;
  /** Optional vibe filter — shapes which stop categories are preferred. */
  vibe?: DateVibe;
  /** Optional list of Google Maps URLs or place names to incorporate. */
  places?: string[];
}

/** A complete itinerary (used when not streaming). */
export interface Itinerary {
  params: ItineraryParams;
  stops: Stop[];
  totalCost: number;
  totalMinutes: number;
}

// --- Server-Sent Events contract ---------------------------------------------
// The backend emits named SSE events. `data:` is JSON of the matching type.

export type SseEventName = "stop" | "done" | "error";

/** event: stop  — one Stop. */
export type StopEvent = Stop;

/** event: done  — summary totals once all stops are sent. */
export interface DoneEvent {
  totalCost: number;
  totalMinutes: number;
  stopCount: number;
}

/** event: error — something went wrong mid-stream. */
export interface ErrorEvent {
  message: string;
}
