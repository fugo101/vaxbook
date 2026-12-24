import { readdirSync, readFileSync } from "node:fs";
import type { Engine } from "../src/engine/engine";
import type { EngineError } from "../src/engine/errors";

/** What src/engine/index.ts exports, for code that imports the built file in the page. */
export interface EngineModule {
  loadEngine: () => Promise<Engine>;
  todayInVietnam: () => string;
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

export interface Golden {
  file: string;
  ruleset: string;
  input: unknown;
  output: unknown;
}

const testdata = new URL("../../../engine/testdata/", import.meta.url);

/** Every case of engine/testdata/golden. */
export function readGoldens() {
  const files = readdirSync(new URL("golden", testdata)).filter((file) => file.endsWith(".json"));
  return files.map((file): Golden => ({
    file,
    ...JSON.parse(readFileSync(new URL(`golden/${file}`, testdata), "utf8")),
  }));
}

/** A snapshot of engine/testdata/rulesets, as text. */
export const readRuleSet = (name: string) =>
  readFileSync(new URL(`rulesets/${name}.json`, testdata), "utf8");
