import { defineConfig } from "vitest/config";

export default defineConfig({
  oxc: { jsx: { runtime: "automatic" } },
  test: {
    environment: "happy-dom",
    setupFiles: ["tests/setup.jsx"],
    unstubGlobals: true,
    coverage: {
      include: ["*.mjs", "docs/**/*.{js,jsx}"],
      reporter: ["text", "lcovonly"],
    },
  },
});
