"use client";

import { useState } from "react";
import type { ItineraryParams, DateVibe } from "@date-planner/shared";
import { PixelButton } from "./PixelButton";

interface Props {
  onSubmit: (params: ItineraryParams) => void;
  busy: boolean;
}

const VIBES: { key: DateVibe; label: string }[] = [
  { key: "romantic", label: "Romantic" },
  { key: "active", label: "Active" },
  { key: "foodie", label: "Foodie" },
  { key: "artsy", label: "Artsy" },
];

export function ItineraryForm({ onSubmit, busy }: Props) {
  const [durationHours, setDuration] = useState(3);
  const [budget, setBudget] = useState(120);
  const [vibe, setVibe] = useState<DateVibe | undefined>(undefined);
  const [placesRaw, setPlacesRaw] = useState("");

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit({
          durationHours,
          budget,
          vibe,
          places: placesRaw.trim() ? placesRaw.split("\n").map(s => s.trim()).filter(Boolean) : undefined,
        });
      }}
      className="pixel-border pixel-shadow bg-[var(--bg)] p-6"
    >
      <fieldset className="mb-6">
        <label className="font-pixel text-[10px] uppercase">
          Duration — {durationHours}h
        </label>
        <input
          type="range"
          min={1}
          max={8}
          step={1}
          value={durationHours}
          onChange={(e) => setDuration(Number(e.target.value))}
          className="mt-3 w-full"
        />
        <div className="mt-1 flex justify-between font-mono text-xs text-[var(--muted)]">
          <span>1h</span>
          <span>8h</span>
        </div>
      </fieldset>

      <fieldset className="mb-6">
        <label className="font-pixel text-[10px] uppercase">
          Budget — ${budget}
        </label>
        <input
          type="range"
          min={20}
          max={400}
          step={10}
          value={budget}
          onChange={(e) => setBudget(Number(e.target.value))}
          className="mt-3 w-full"
        />
        <div className="mt-1 flex justify-between font-mono text-xs text-[var(--muted)]">
          <span>$20</span>
          <span>$400</span>
        </div>
      </fieldset>

      <details className="mb-8 group">
        <summary className="cursor-pointer font-pixel text-[10px] uppercase select-none [&::-webkit-details-marker]:hidden list-none">
          Fine-tune your date{" "}
          <span className="group-open:hidden">▸</span>
          <span className="hidden group-open:inline">▾</span>
        </summary>
        <div className="mt-4">
          <p className="mb-3 font-mono text-xs text-[var(--muted)]">Vibe</p>
          <div className="flex flex-wrap gap-2">
            {vibe !== undefined && (
              <button
                type="button"
                onClick={() => setVibe(undefined)}
                className="pixel-border px-3 py-1.5 font-mono text-xs bg-[var(--fg)] text-[var(--bg)]"
              >
                ✕ {VIBES.find((v) => v.key === vibe)?.label}
              </button>
            )}
            {VIBES.filter((v) => v.key !== vibe).map((v) => (
              <button
                key={v.key}
                type="button"
                onClick={() => setVibe(v.key)}
                className="pixel-border px-3 py-1.5 font-mono text-xs bg-[var(--bg)] text-[var(--fg)]"
              >
                {v.label}
              </button>
            ))}
          </div>
          <div className="mt-5">
            <p className="mb-2 font-mono text-xs text-[var(--muted)]">Your places</p>
            <p className="mb-2 font-mono text-[10px] text-[var(--muted)]">
              Paste a Google My Maps shared link — or plain place names, one per line
            </p>
            <textarea
              value={placesRaw}
              onChange={(e) => setPlacesRaw(e.target.value)}
              placeholder={"https://maps.google.com/maps/d/viewer?mid=...\nOr: Odette Restaurant"}
              rows={3}
              className="w-full pixel-border bg-[var(--bg)] font-mono text-xs p-2 resize-none text-[var(--fg)] placeholder:text-[var(--muted)]"
            />
          </div>
        </div>
      </details>

      <PixelButton type="submit" disabled={busy}>
        {busy ? "Planning…" : "Plan the date"}
      </PixelButton>
    </form>
  );
}
