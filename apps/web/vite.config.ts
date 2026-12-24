import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { engineAsset } from "./engine-asset.ts";

// The server picks the site by Host. A string target makes Vite send the
// target's host, which is VAXBOOK_APP_HOST in .env.example.
const server = "http://localhost:8080";

export default defineConfig({
  plugins: [react(), tailwindcss(), engineAsset({ budget: 1_300_000 })],
  input: {
    index: "index.html",
    // No page imports the engine yet, so it is a chunk of its own here, with its
    // exports, for the browser tests. The slice that imports it dynamically drops
    // this entry and preserveEntrySignatures.
    engine: "src/engine/index.ts",
  },
  build: {
    rolldownOptions: { preserveEntrySignatures: "strict" },
    // The browser floor, tested at run time by public/browser-check.js.
    target: ["safari16.4", "ios16.4", "chrome111", "edge111", "firefox128"],
    // The CSP allows no data: fonts, so no asset may be inlined.
    assetsInlineLimit: 0,
  },
  server: { proxy: { "/api": server, "/rules": server } },
});
