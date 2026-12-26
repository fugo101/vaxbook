import { readdirSync } from "node:fs";
import type { Page } from "@playwright/test";
import type { Engine } from "../src/engine/engine";

/** What src/engine/index.ts exports, for code that imports the built file in the page. */
export interface EngineModule {
  loadEngine: (day: string) => Promise<Engine>;
  keptEngine: () => Engine | undefined;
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

export const currentRuleSet = "/api/v1/ruleset/current";

/** Answers the rule set requests with a snapshot, in place of the server's. */
export async function serveRuleSet(
  page: Page,
  version: string,
  snapshot: string,
  suspensions: unknown[] = [],
) {
  const url = `/rules/${version}.json`;
  await page.route(currentRuleSet, (route) =>
    route.fulfill({ json: { version, checksum: "", url, suspensions } }),
  );
  await page.route(url, (route) =>
    route.fulfill({ contentType: "application/json", body: snapshot }),
  );
}
