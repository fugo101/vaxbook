import { constants, brotliCompressSync } from "node:zlib";
import type { Plugin } from "vite";

/**
 * Adds the brotli copy of the engine that the server sends to a browser that
 * accepts it (SAD §5.8 "Delivery to the browser"), and fails the build when that
 * copy is over the size budget (SAD §5.5).
 */
export function engineAsset({ budget }: { budget: number }): Plugin {
  return {
    name: "vaxbook:engine-asset",
    apply: "build",
    generateBundle(_, bundle) {
      const engines = Object.values(bundle).filter(({ fileName }) => fileName.endsWith(".wasm"));
      const [engine] = engines;
      if (engines.length !== 1 || engine?.type !== "asset") {
        this.error(`want one engine.wasm in the build, got ${engines.length}`);
      }
      const plain = Buffer.from(engine.source);
      // The highest quality. The default window (4 MB) is one that every browser
      // accepts, and a larger one saves nothing here.
      const brotli = brotliCompressSync(plain, {
        params: { [constants.BROTLI_PARAM_QUALITY]: constants.BROTLI_MAX_QUALITY },
      });
      const size = `engine.wasm is ${brotli.length} bytes with brotli (${plain.length} without)`;
      if (brotli.length > budget) {
        this.error(
          `${size}, over the budget of ${budget}. Cut it down, or raise the budget in vite.config.ts and SAD §5.5.`,
        );
      }
      this.info(`${size}, within the budget of ${budget}`);
      this.emitFile({ type: "asset", fileName: `${engine.fileName}.br`, source: brotli });
    },
  };
}
