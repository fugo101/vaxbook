import type { components } from "../contracts/openapi.gen";
import type { Disease, Snapshot } from "../contracts/ruleset.gen";
import { download } from "./download";

// A file of its own, not index.ts: the build names the chunk that the engine
// shares with the pages after it, and a "ruleset-*.js" would read as a download of
// the rule set (e2e/engine.spec.ts).

// The rule set is small, so a dead connection shows within this time. The
// engine's own limit is long enough for a slow one (startRuntime).
const ruleSetTimeout = 30_000;

async function currentRuleSet() {
  // Plain fetch: openapi-fetch would type this one request, but not the files
  // beside it, which need the same time limit and errors.
  const url = "/api/v1/ruleset/current";
  const current = await download<components["schemas"]["RuleSetCurrent"]>(
    url,
    ruleSetTimeout,
    (response) => response.json(),
  );
  if (!current) throw new Error(`GET ${url} answered 404`);
  const snapshot = await download(current.url, ruleSetTimeout, (response) => response.text());
  return { ...current, snapshot };
}

/** Downloads the current rule set: its snapshot as served, and the suspensions in force now. */
export async function getRuleSet() {
  let ruleSet = await currentRuleSet();
  // A new version was published since the first answer, so ask once more.
  if (ruleSet.snapshot === undefined) ruleSet = await currentRuleSet();
  const { snapshot, url, version, suspensions } = ruleSet;
  if (snapshot === undefined) throw new Error(`GET ${url} answered 404 twice`);
  return { snapshot, version, suspensions };
}

async function readDiseases(): Promise<readonly Disease[]> {
  const { snapshot } = await getRuleSet();
  const parsed: Snapshot = JSON.parse(snapshot);
  return parsed.diseases;
}

let kept: Promise<readonly Disease[]> | undefined;

/**
 * The diseases of the current rule set, in its order, which is the order to show
 * them in (ruleset.Disease). Calls share one download, and the names are kept for
 * the life of the page; after a failure the next call starts over.
 */
export function loadDiseases() {
  kept ??= readDiseases().catch((cause: unknown) => {
    kept = undefined;
    throw cause;
  });
  return kept;
}
