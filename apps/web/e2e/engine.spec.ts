import { expect, type Page, test } from "@playwright/test";
import type { Input } from "../src/contracts/ruleset.gen";
import type { EngineInput } from "../src/engine/engine";
import type { EngineError } from "../src/engine/errors";
import { type BirthDate, checkBirthDate } from "../src/guest/date";
import {
  engineFile,
  type EngineModule,
  engineModule,
  readGoldens,
  readRuleSet,
} from "./engine-module";

// The acceptance criteria of issue #140: the engine module as the web build
// ships it, served by the real binary under its CSP.

const currentRuleSet = "/api/v1/ruleset/current";

/** Answers the rule set requests with a snapshot, in place of the server's. */
async function serveRuleSet(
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

/** Loads the engine in the page: its rule set version, or the kind of its EngineError. */
const load = (page: Page) =>
  page.evaluate(async (path) => {
    const module: EngineModule = await import(path);
    return module.loadEngine().then(
      (engine) => ({ version: engine.ruleSetVersion }),
      (error: EngineError) => ({ error: error.name, kind: error.kind }),
    );
  }, engineModule);

/** Evaluates an input with the loaded engine: its output, or its EngineError. */
const evaluate = (page: Page, input: Input) =>
  page.evaluate(
    async ([path, text]) => {
      const module: EngineModule = await import(path);
      const engine = await module.loadEngine();
      const parsed: EngineInput = { suspensions: engine.suspensions, ...JSON.parse(text) };
      try {
        return { output: engine.evaluate(parsed) };
      } catch (error) {
        if (!(error instanceof module.EngineError)) throw error;
        return { error: error.name, kind: error.kind, problems: error.problems };
      }
    },
    [engineModule, JSON.stringify(input)] as const,
  );

const input: Input = { today: "2026-01-01", profile: { birth: { precision: "none" } }, doses: [] };

/** The engine works: it loads, and it assesses an input. */
async function expectWorking(page: Page) {
  const loaded = await load(page);
  expect(loaded).toEqual({ version: expect.any(String) });
  expect(await evaluate(page, input)).toMatchObject({ output: { today: "2026-01-01" } });
}

test("every golden case gives exactly the golden output", async ({ page }) => {
  const cases = readGoldens();
  expect(cases.length).toBeGreaterThan(200);

  const outputs: Record<string, string> = {};
  // One page load per rule set: a page keeps the engine it has loaded.
  for (const [ruleSet, group = []] of Object.entries(Object.groupBy(cases, (c) => c.ruleset))) {
    const snapshot = readRuleSet(ruleSet);
    const { version }: { version: string } = JSON.parse(snapshot);
    await serveRuleSet(page, version, snapshot);
    await page.goto("/");
    const inputs = group.map((golden) => JSON.stringify(golden.input));
    const results = await page.evaluate(
      async ({ path, texts }) => {
        const module: EngineModule = await import(path);
        const engine = await module.loadEngine();
        return texts.map((text) => JSON.stringify(engine.evaluate(JSON.parse(text))));
      },
      { path: engineModule, texts: inputs },
    );
    for (const [i, { file }] of group.entries()) outputs[file] = results[i] ?? "";
    await page.unrouteAll();
  }

  expect(outputs).toEqual(
    Object.fromEntries(cases.map(({ file, output }) => [file, JSON.stringify(output)])),
  );
});

// The guest forms check a birth date without the engine (SAD §6.3). The check runs
// here, as it is no export of the build, and the engine in the page.
test("the date check of the guest forms gives the verdicts of the engine", async ({ page }) => {
  const today = "2026-03-01";
  const table: Record<Exclude<BirthDate["precision"], "none">, Record<string, string>> = {
    day: {
      "2026-02-28": "accepted",
      "2026-03-01": "accepted",
      "2026-03-02": "DATE_IN_FUTURE",
      "2025-12-31": "accepted",
      "2024-02-29": "accepted",
      "2000-02-29": "accepted",
      "1900-02-28": "accepted",
      "1900-02-29": "INVALID_DATE",
      "2025-02-29": "INVALID_DATE",
      "2020-02-31": "INVALID_DATE",
      "2020-04-31": "INVALID_DATE",
      "2020-13-01": "INVALID_DATE",
      "2020-00-10": "INVALID_DATE",
      "2020-01-00": "INVALID_DATE",
      "2020-01-32": "INVALID_DATE",
      "2020-1a-01": "INVALID_DATE",
      "0000-01-01": "INVALID_DATE",
      "1899-12-31": "OUT_OF_RANGE",
      "1899-02-29": "INVALID_DATE",
      "1900-01-01": "accepted",
      "2199-12-31": "DATE_IN_FUTURE",
      "2200-01-01": "OUT_OF_RANGE",
    },
    month: {
      "2026-02": "accepted",
      "2026-03": "accepted",
      "2026-04": "DATE_IN_FUTURE",
      "2025-12": "accepted",
      "2020-00": "INVALID_DATE",
      "2020-13": "INVALID_DATE",
      "1899-12": "OUT_OF_RANGE",
      "1900-01": "accepted",
      "2199-12": "DATE_IN_FUTURE",
      "2200-01": "OUT_OF_RANGE",
    },
    year: {
      "2025": "accepted",
      "2026": "accepted",
      "2027": "DATE_IN_FUTURE",
      "0000": "INVALID_DATE",
      "0024": "OUT_OF_RANGE",
      "1899": "OUT_OF_RANGE",
      "1900": "accepted",
      "2199": "DATE_IN_FUTURE",
      "2200": "OUT_OF_RANGE",
      "20200": "INVALID_DATE",
      "20x0": "INVALID_DATE",
    },
  };
  const births = (["day", "month", "year"] as const).flatMap((precision) =>
    Object.keys(table[precision]).map((value) => ({ precision, value })),
  );

  const byForm = births.map(({ precision, value }) => {
    const [year = "", month = "", day = ""] = value.split("-");
    const checked = checkBirthDate(precision, { year, month, day }, today);
    if ("error" in checked) return checked.error;
    // Accepted as the very value that the engine is given below.
    expect(checked.birth).toEqual({ precision, value });
    return "accepted";
  });

  await page.goto("/");
  await expectWorking(page);
  const byEngine: string[] = [];
  for (const birth of births) {
    // oxlint-disable-next-line no-await-in-loop -- one at a time
    const result = await evaluate(page, { today, profile: { birth }, doses: [] });
    byEngine.push(
      "output" in result
        ? "accepted"
        : result.problems.map(({ code, path }) => `${code} ${path}`).join(),
    );
  }

  const want = births.map(({ precision, value }) => table[precision][value] ?? "");
  expect(byForm).toEqual(want);
  expect(byEngine).toEqual(
    want.map((code) => (code === "accepted" ? code : `${code} /profile/birth/value`)),
  );
});

const ofTheEngine = (path: string) => /engine|rule|\/api\//.test(path);

test("the home page downloads neither the engine nor the rule set", async ({ page }) => {
  const requested: string[] = [];
  page.on("request", (request) => requested.push(new URL(request.url()).pathname));
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: "VaxBook" })).toBeVisible();
  await page.waitForLoadState("networkidle");
  expect(requested).toContain("/");
  expect(requested.filter(ofTheEngine)).toEqual([]);

  // The filter does match what a load downloads.
  await expectWorking(page);
  expect(requested.filter(ofTheEngine)).toEqual(
    expect.arrayContaining([
      engineModule,
      engineFile,
      currentRuleSet,
      expect.stringMatching(/^\/rules\//),
    ]),
  );
});

test.describe("a failure gives no result, says what to do, and allows another try", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  for (const [name, path] of Object.entries({
    "the rule set": currentRuleSet,
    "the snapshot": "/rules/*.json",
    "the engine": engineFile,
  })) {
    test(`no network for ${name}`, async ({ page }) => {
      await page.route(path, (route) => route.abort("internetdisconnected"));
      expect(await load(page)).toEqual({ error: "EngineError", kind: "retry" });
      await page.unrouteAll();
      await expectWorking(page);
    });

    test(`a server error for ${name}`, async ({ page }) => {
      await page.route(path, (route) => route.fulfill({ status: 503 }));
      expect(await load(page)).toEqual({ error: "EngineError", kind: "retry" });
      await page.unrouteAll();
      await expectWorking(page);
    });
  }

  test("a snapshot from a newer engine", async ({ page }) => {
    const snapshot = JSON.parse(readRuleSet("minimal-single"));
    await serveRuleSet(page, "newer", JSON.stringify({ ...snapshot, addedLater: true }));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
    await page.unrouteAll();
    await expectWorking(page);
  });

  test("a suspension from a newer server", async ({ page }) => {
    const snapshot = readRuleSet("minimal-single");
    const { version }: { version: string } = JSON.parse(snapshot);
    for (const newer of [
      { kind: "addedLater", id: "a" },
      { kind: "disease", id: "a", addedLater: true },
    ]) {
      await serveRuleSet(page, version, snapshot, [newer]);
      expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
      await page.unrouteAll();
    }
    await expectWorking(page);
  });

  test("an engine file that is not WebAssembly", async ({ page }) => {
    await page.route(engineFile, (route) =>
      route.fulfill({ contentType: "application/wasm", body: "not WebAssembly" }),
    );
    expect(await load(page)).toEqual({ error: "EngineError", kind: "bug" });
  });

  test("an engine file that a release has replaced", async ({ page }) => {
    await page.route(engineFile, (route) => route.fulfill({ status: 404 }));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
  });

  test("a rule set that changes during the load", async ({ page }) => {
    // The server has dropped the first version by the time it is asked for.
    await page.route(
      currentRuleSet,
      (route) =>
        route.fulfill({
          json: { version: "old", checksum: "", url: "/rules/old.json", suspensions: [] },
        }),
      { times: 1 },
    );
    const missed = page.waitForResponse("/rules/old.json");
    await expectWorking(page);
    expect((await missed).status()).toBe(404);
  });

  test("an input that the engine refuses", async ({ page }) => {
    const refused: Input = {
      ...input,
      profile: { birth: { precision: "day", value: "2027-01-01" } },
    };
    expect(await evaluate(page, refused)).toEqual({
      error: "EngineError",
      kind: "input",
      problems: [expect.objectContaining({ code: "DATE_IN_FUTURE", path: "/profile/birth/value" })],
    });
    await expectWorking(page);
  });

  test("a Go program that has ended", async ({ page }) => {
    // wasm_exec.js marks a program that has ended this way.
    await page.evaluate(async (path) => {
      await import(path);
      const { prototype } = Reflect.get(globalThis, "Go");
      const { run } = prototype;
      prototype.run = function (instance: WebAssembly.Instance) {
        Reflect.set(globalThis, "endProgram", () => (this.exited = true));
        return run.call(this, instance);
      };
    }, engineModule);
    await expectWorking(page);
    await page.evaluate(() => Reflect.get(globalThis, "endProgram")());
    expect(await evaluate(page, input)).toEqual({
      error: "EngineError",
      kind: "bug",
      problems: [],
    });
    await expectWorking(page);
  });

  test("a browser without WebAssembly", async ({ page }) => {
    await page.evaluate(() => Reflect.deleteProperty(globalThis, "WebAssembly"));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "bug" });
  });
});

for (const accepts of ["br", "gzip"]) {
  test(`the engine runs for a browser that accepts ${accepts}`, async ({ page, request }) => {
    await page.goto("/");
    await page.setExtraHTTPHeaders({ "Accept-Encoding": accepts });
    const response = page.waitForResponse(engineFile);
    await expectWorking(page);
    const headers = await (await response).allHeaders();
    expect(headers["content-type"]).toBe("application/wasm");
    expect(headers["content-encoding"]).toBe(accepts === "br" ? "br" : undefined);
    expect(headers.vary).toBe("Accept-Encoding");

    expect((await request.get(`${engineFile}.br`)).status()).toBe(404);
  });
}
