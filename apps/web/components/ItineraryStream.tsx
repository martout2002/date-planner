"use client";

import { AnimatePresence } from "framer-motion";
import type { Stop, DoneEvent } from "@date-planner/shared";
import { StopCard } from "./StopCard";

interface Props {
  stops: Stop[];
  summary: DoneEvent | null;
  streaming: boolean;
  started: boolean;
}

/** Renders the streamed itinerary stops + the running total. */
export function ItineraryStream({ stops, summary, streaming, started }: Props) {
  if (!started) {
    return (
      <p className="font-mono text-sm text-[var(--muted)]">
        Set a duration and budget, then plan the date.
      </p>
    );
  }

  return (
    <div>
      <ul className="flex flex-col gap-3">
        <AnimatePresence initial={false}>
          {stops.map((stop) => (
            <StopCard key={stop.id} stop={stop} />
          ))}
        </AnimatePresence>
      </ul>

      {streaming && (
        <p className="mt-4 font-pixel text-[10px]">
          generating<span className="caret">_</span>
        </p>
      )}

      {summary && (
        <div
          className="pixel-border mt-5 bg-[var(--fg)] p-4 font-pixel text-[10px] text-[var(--bg)]"
        >
          {summary.stopCount} stops · {summary.totalMinutes} min · $
          {summary.totalCost}
        </div>
      )}
    </div>
  );
}
