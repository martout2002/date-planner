import type { Stop, ItineraryParams, StopCategory } from "@date-planner/shared";

/**
 * Frontend mock itinerary data. In the MVP the backend streams its own copy of
 * this kind of data; this local set is used as an offline fallback when the API
 * is unreachable so the UI is always demoable.
 */
const POOL: Stop[] = [
  {
    id: "coffee-1",
    order: 0,
    title: "Slow coffee & people-watching",
    description:
      "Grab a window seat at a quiet roaster and warm up the conversation.",
    category: "coffee",
    durationMinutes: 45,
    costPerCouple: 16,
  },
  {
    id: "walk-1",
    order: 0,
    title: "Riverside walk",
    description: "Stretch your legs along the water and find a good bench.",
    category: "outdoors",
    durationMinutes: 40,
    costPerCouple: 0,
  },
  {
    id: "gallery-1",
    order: 0,
    title: "Pop into a small gallery",
    description: "Wander a compact exhibition and rate everything out of ten.",
    category: "culture",
    durationMinutes: 50,
    costPerCouple: 24,
  },
  {
    id: "dinner-1",
    order: 0,
    title: "Shared small plates",
    description: "Order four things, agree on three, fight over the last bite.",
    category: "food",
    durationMinutes: 75,
    costPerCouple: 68,
  },
  {
    id: "drinks-1",
    order: 0,
    title: "One good cocktail",
    description: "A single, well-made drink somewhere with low lighting.",
    category: "drinks",
    durationMinutes: 45,
    costPerCouple: 34,
  },
  {
    id: "dessert-1",
    order: 0,
    title: "Dessert to-go",
    description: "Split something sweet on the walk back.",
    category: "dessert",
    durationMinutes: 25,
    costPerCouple: 14,
  },
  {
    id: "arcade-1",
    order: 0,
    title: "Retro arcade round",
    description: "Best of three. Loser buys the next round.",
    category: "activity",
    durationMinutes: 40,
    costPerCouple: 20,
  },
];

const VIBE_CATEGORIES: Record<string, StopCategory[]> = {
  romantic: ["coffee", "dessert", "drinks", "culture"],
  active: ["activity", "outdoors", "food"],
  foodie: ["food", "coffee", "dessert", "drinks"],
  artsy: ["culture", "outdoors", "coffee"],
};

/** Greedily picks stops that fit the time + budget, optionally filtered by vibe. */
export function buildMockStops(params: ItineraryParams): Stop[] {
  const allowed = params.vibe ? new Set(VIBE_CATEGORIES[params.vibe]) : null;
  const candidates = allowed
    ? POOL.filter((s) => allowed.has(s.category))
    : POOL;

  const maxMinutes = params.durationHours * 60;
  let minutes = 0;
  let cost = 0;
  const chosen: Stop[] = [];

  for (const stop of candidates) {
    if (minutes + stop.durationMinutes > maxMinutes) continue;
    if (cost + stop.costPerCouple > params.budget) continue;
    minutes += stop.durationMinutes;
    cost += stop.costPerCouple;
    chosen.push({ ...stop, order: chosen.length + 1 });
  }

  // Always return at least one stop so the UI never renders empty.
  if (chosen.length === 0) {
    chosen.push({ ...POOL[1], order: 1 });
  }
  return chosen;
}
