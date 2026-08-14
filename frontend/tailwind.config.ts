import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        bg: "#050b14",
        panel: "#0a1423",
        "panel-2": "#102238",
        border: "#20314a",
        muted: "#90a3bf",
      },
      fontFamily: {
        sans: ["var(--font-sans)"],
        display: ["var(--font-display)"],
      },
      boxShadow: {
        panel: "0 24px 80px rgba(2, 8, 23, 0.36)",
        float: "0 34px 100px rgba(2, 8, 23, 0.5)",
      },
    },
  },
  plugins: [],
};

export default config;
