import { expect, type Page, test } from "@playwright/test";
import type { Input } from "../src/contracts/ruleset.gen";
import type { EngineInput } from "../src/engine/engine";
import type { EngineError } from "../src/engine/errors";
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

test.describe("on a device in another time zone", () => {
  test.use({ timezoneId: "America/Los_Angeles" });

  test("today changes at midnight in Vietnam", async ({ page }) => {
    await page.goto("/");
    const today = () =>
      page.evaluate(async (path) => {
        const module: EngineModule = await import(path);
        return { device: new Date().getDate(), vietnam: module.todayInVietnam() };
      }, engineModule);
    await page.clock.setFixedTime("2026-02-28T16:59:59.999Z");
    expect(await today()).toEqual({ device: 28, vietnam: "2026-02-28" });
    await page.clock.setFixedTime("2026-02-28T17:00:00Z");
    expect(await today()).toEqual({ device: 28, vietnam: "2026-03-01" });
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
