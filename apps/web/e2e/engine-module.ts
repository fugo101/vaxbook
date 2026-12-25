import { readdirSync } from "node:fs";
import type { Engine } from "../src/engine/engine";
import type { EngineError } from "../src/engine/errors";

/** What src/engine/index.ts exports, for code that imports the built file in the page. */
export interface EngineModule {
  loadEngine: () => Promise<Engine>;
  EngineError: typeof EngineError;
}

const assets = readdirSync(new URL("../dist/assets", import.meta.url));

/** The path of the one built file that matches name. */
function asset(name: RegExp) {
  const [found, ...others] = assets.filter((file) => name.test(file));
  if (!found || others.length > 0) throw new Error(`want one ${name} in dist/assets`);
  return `/assets/${found}`;
}
export const engineModule = asset(/^engine-.*\.js$/);
export const engineFile = asset(/^engine-.*\.wasm$/);
