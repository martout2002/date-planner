"use client";

import { motion } from "framer-motion";
import type { ReactNode } from "react";

interface Props {
  children: ReactNode;
  onClick?: () => void;
  type?: "button" | "submit";
  disabled?: boolean;
}

/**
 * Chunky pixel button. Press = shadow collapses so it looks pushed in.
 * No gradients, hard offset shadow only.
 */
export function PixelButton({
  children,
  onClick,
  type = "button",
  disabled,
}: Props) {
  return (
    <motion.button
      type={type}
      onClick={onClick}
      disabled={disabled}
      whileHover={disabled ? undefined : { x: -1, y: -1 }}
      whileTap={disabled ? undefined : { x: 4, y: 4 }}
      transition={{ type: "tween", duration: 0.05 }}
      className="pixel-border pixel-shadow bg-[var(--fg)] px-6 py-3 font-pixel text-[10px] uppercase tracking-wider text-[var(--bg)] disabled:opacity-40"
    >
      {children}
    </motion.button>
  );
}
