"use client";

import { motion } from "framer-motion";
import type { Stop, StopCategory } from "@date-planner/shared";

// Pixel glyphs per category — no icon library, just characters for the retro feel.
const GLYPH: Record<StopCategory, string> = {
  food: "[#]",
  drinks: "[Y]",
  coffee: "[C]",
  activity: "[*]",
  outdoors: "[^]",
  culture: "[!]",
  dessert: "[o]",
};

export function StopCard({ stop }: { stop: Stop }) {
  return (
    <motion.li
      layout
      initial={{ opacity: 0, x: -12 }}
      animate={{ opacity: 1, x: 0 }}
      transition={{ type: "tween", duration: 0.18 }}
      className="pixel-border pixel-shadow flex items-start gap-4 bg-[var(--bg)] p-4"
    >
      <span className="font-pixel text-[10px] leading-relaxed text-accent">
        {String(stop.order).padStart(2, "0")}
      </span>
      <div className="flex-1">
        <div className="flex items-center gap-2">
          <span className="font-mono text-sm">{GLYPH[stop.category]}</span>
          <h3 className="font-pixel text-[11px] leading-relaxed">
            {stop.title}
          </h3>
        </div>
        <p className="mt-2 text-sm text-[var(--muted)]">{stop.description}</p>
        <div className="mt-3 flex gap-4 font-mono text-xs">
          <span>{stop.durationMinutes} min</span>
          <span>${stop.costPerCouple}</span>
        </div>
      </div>
    </motion.li>
  );
}
