import { brotliDecompressSync } from "node:zlib";
import { build, type Plugin } from "vite";
import { expect, test } from "vitest";
import { engineAsset } from "../engine-asset";

const wasm = Buffer.from("\0asm".repeat(1000));

/** Builds an app that has a file named engine.wasm, and returns the build's files. */
async function buildWith(budget: number, name = "engine.wasm") {
  const app: Plugin = {
    name: "app",
    resolveId: (id) => (id === "app" ? id : null),
    load: (id) => (id === "app" ? "export {}" : null),
    buildStart() {
      this.emitFile({ type: "asset", name, source: wasm });
    },
  };
  const result = await build({
    configFile: false,
    logLevel: "silent",
    plugins: [app, engineAsset({ budget })],
    build: { write: false, rolldownOptions: { input: "app" } },
  });
  if (!("output" in result)) throw new Error("want one build");
  return result.output;
}

test("the build has a brotli copy next to the engine", async () => {
  const files = await buildWith(1000);
  const engine = files.find((file) => file.fileName.endsWith(".wasm"));
  const copy = files.find((file) => file.fileName === `${engine?.fileName}.br`);
  if (copy?.type !== "asset") throw new Error("no brotli copy");
  expect(brotliDecompressSync(copy.source).equals(wasm)).toBe(true);
});

test("a build over the budget fails and says so", async () => {
  await expect(buildWith(5)).rejects.toThrow(
    /engine\.wasm is \d+ bytes with brotli \(4000 without\), over the budget of 5/,
  );
});

test("a build that lost the engine fails", async () => {
  await expect(buildWith(1000, "other.txt")).rejects.toThrow("want one engine.wasm");
});
