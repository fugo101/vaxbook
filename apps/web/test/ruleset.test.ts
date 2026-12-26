import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

// What pages take from the rule set. test/engine.test.ts covers what the engine
// takes from the same download.

const current = (version: string) => () =>
  Response.json({ version, checksum: "", url: `/rules/${version}.json`, suspensions: [] });
// In the order of the dev rule set, which is neither that of the names nor of the IDs.
const diseases = [
  { id: "pertussis", name: "Ho gà" },
  { id: "measles", name: "Sởi" },
  { id: "hpv", name: "HPV" },
];
// The pages read the series too, for the choices of a record (spec F04.6).
const parsed = { version: "v1", diseases, series: [{ id: "mr", disease: "measles" }] };
const snapshot = () => Response.json(parsed);
const status = (code: number) => () => new Response("", { status: code });
const offline = () => {
  throw new TypeError("Failed to fetch");
};

/** What each path answers, by turn. The last answer repeats. */
let answers: Record<string, (() => Response)[]>;
let requested: string[];
let loadSnapshot: typeof import("../src/ruleset").loadSnapshot;

beforeEach(async () => {
  requested = [];
  answers = {
    "/api/v1/ruleset/current": [current("v1")],
    "/rules/v1.json": [snapshot],
  };
  vi.stubGlobal("fetch", async (url: string) => {
    requested.push(url);
    const turns = answers[url] ?? [status(404)];
    const answer = turns.length > 1 ? turns.shift() : turns[0];
    return answer?.();
  });
  // A page keeps the snapshot, so each test starts with a new one.
  vi.resetModules();
  ({ loadSnapshot } = await import("../src/ruleset"));
});
afterEach(() => {
  vi.unstubAllGlobals();
});

describe("the snapshot of the current rule set", () => {
  test("is parsed, with the diseases in the order of the rule set", async () => {
    expect(await loadSnapshot()).toEqual(parsed);
    expect(requested).toEqual(["/api/v1/ruleset/current", "/rules/v1.json"]);
  });

  test("is downloaded once, and kept", async () => {
    const [a, b] = await Promise.all([loadSnapshot(), loadSnapshot()]);
    expect(b).toBe(a);
    expect(await loadSnapshot()).toBe(a);
    expect(requested).toEqual(["/api/v1/ruleset/current", "/rules/v1.json"]);
  });

  test("comes from the next version when one was published during the download", async () => {
    answers["/api/v1/ruleset/current"] = [current("v0"), current("v1")];
    expect(await loadSnapshot()).toEqual(parsed);
    expect(requested).toEqual([
      "/api/v1/ruleset/current",
      "/rules/v0.json",
      "/api/v1/ruleset/current",
      "/rules/v1.json",
    ]);
  });

  test.each([
    ["no network", "/api/v1/ruleset/current", offline],
    ["a server error", "/api/v1/ruleset/current", status(503)],
    ["no such endpoint", "/api/v1/ruleset/current", status(404)],
    ["a server error for the snapshot", "/rules/v1.json", status(502)],
    ["a snapshot that is not JSON", "/rules/v1.json", () => new Response("<html>")],
  ])("is not kept after %s", async (_, path, failure) => {
    const good = answers[path] ?? [];
    answers[path] = [failure, ...good];
    const [a, b] = await Promise.allSettled([loadSnapshot(), loadSnapshot()]);
    expect(a).toEqual({ status: "rejected", reason: expect.any(Error) });
    expect(b).toEqual(a);
    expect(await loadSnapshot()).toEqual(parsed);
  });
});
