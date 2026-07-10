import type { Config } from "tailwindcss";

/**
 * Pixel-UI, neutral theme. No gradients anywhere — flat fills only.
 * Heading font = "Press Start 2P" (pixel). Body = "Space Mono".
 * Hard offset shadows give the chunky pixel depth instead of blur/gradients.
 */
const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        // neutral stone scale + one restrained accent
        ink: "#1c1917", // stone-900
        paper: "#f5f5f4", // stone-100
        accent: "#3f6212", // muted olive — calm, not a gradient candy color
        "accent-ink": "#ecfccb",
      },
      fontFamily: {
        pixel: ['"Press Start 2P"', "monospace"],
        mono: ['"Space Mono"', "ui-monospace", "monospace"],
      },
      borderRadius: {
        // pixel UI: no rounding
        none: "0px",
      },
      boxShadow: {
        // hard offset shadows, no blur
        pixel: "4px 4px 0 0 var(--tw-shadow-color)",
        "pixel-sm": "2px 2px 0 0 var(--tw-shadow-color)",
        "pixel-lg": "6px 6px 0 0 var(--tw-shadow-color)",
      },
    },
  },
  plugins: [],
};

export default config;
