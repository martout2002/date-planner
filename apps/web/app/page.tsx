"use client";

import { useRef, useState } from "react";
import type { Stop, DoneEvent, ItineraryParams } from "@date-planner/shared";
import { streamItinerary } from "@/lib/stream";
import { ItineraryForm } from "@/components/ItineraryForm";
import { ItineraryStream } from "@/components/ItineraryStream";

export default function Home() {
  const [stops, setStops] = useState<Stop[]>([]);
  const [summary, setSummary] = useState<DoneEvent | null>(null);
  const [streaming, setStreaming] = useState(false);
  const [started, setStarted] = useState(false);
  const abortRef = useRef<(() => void) | null>(null);

  function handleSubmit(params: ItineraryParams) {
    abortRef.current?.(); // cancel any in-flight stream
    setStops([]);
    setSummary(null);
    setStarted(true);
    setStreaming(true);

    abortRef.current = streamItinerary(params, {
      onStop: (stop) => setStops((prev) => [...prev, stop]),
      onDone: (s) => {
        setSummary(s);
        setStreaming(false);
      },
      onError: () => setStreaming(false),
    });
  }

  return (
    <main className="mx-auto max-w-3xl px-5 py-12">
      <header className="mb-10">
        <h1 className="font-pixel text-lg leading-relaxed">DATE PLANNER</h1>
        <p className="mt-3 font-mono text-sm text-[var(--muted)]">
          Pick how long. Pick how much. Get an itinerary.
        </p>
      </header>

      <div className="grid gap-8 md:grid-cols-[320px_1fr]">
        <ItineraryForm onSubmit={handleSubmit} busy={streaming} />
        <section>
          <ItineraryStream
            stops={stops}
            summary={summary}
            streaming={streaming}
            started={started}
          />
        </section>
      </div>
    </main>
  );
}
