import { test } from "@playwright/test";
import { type EngineModule, engineModule } from "./engine-module";
import { readGoldens } from "./goldens";

// Measures what SAD §5.5 records: how long the engine takes to start in a new
// browser session, how long that blocks the page, and how long one evaluation
// takes. The files come from this machine, so a real network adds its download
// time. Part of task bench.

const runs = 15;
const median = (values: number[]) =>
  values.toSorted((a, b) => a - b)[Math.floor(values.length / 2)] ?? Number.NaN;

// The goldens of the rule set that the binary embeds (package rulesource).
const inputs = readGoldens()
  .filter(({ ruleset }) => ruleset === "illustrative-vn")
  .map(({ input }) => JSON.stringify(input));

for (const slowdown of [1, 4]) {
  test(`${slowdown}x CPU slowdown`, async ({ browser, baseURL }) => {
    test.setTimeout(120_000);
    const results: Record<"start" | "blocked" | "first" | "each", number>[] = [];
    for (let run = 0; run < runs; run++) {
      // oxlint-disable no-await-in-loop -- one at a time, or they slow each other
      const page = await browser.newPage({ baseURL });
      await page.goto("/", { waitUntil: "networkidle" });
      const devtools = await page.context().newCDPSession(page);
      await devtools.send("Emulation.setCPUThrottlingRate", { rate: slowdown });
      results.push(
        await page.evaluate(
          async ({ path, texts }) => {
            let blocked = 0;
            const longTasks = new PerformanceObserver((list) => {
              for (const { duration } of list.getEntries()) blocked = Math.max(blocked, duration);
            });
            longTasks.observe({ type: "longtask" });

            const began = performance.now();
            const module: EngineModule = await import(path);
            const engine = await module.loadEngine("2026-01-01");
            const start = performance.now() - began;
            // The observer reports in a later task.
            await new Promise((resolve) => setTimeout(resolve, 200));
            longTasks.disconnect();

            const parsed = texts.map((text) => JSON.parse(text));
            const beforeFirst = performance.now();
            engine.evaluate(parsed[0]);
            const first = performance.now() - beforeFirst;

            // The clock ticks every 100 µs, so one evaluation is timed as a share.
            const rounds = Math.ceil(1000 / parsed.length);
            const beforeAll = performance.now();
            for (let round = 0; round < rounds; round++) {
              for (const input of parsed) engine.evaluate(input);
            }
            const each = (performance.now() - beforeAll) / (rounds * parsed.length);
            return { start, blocked, first, each };
          },
          { path: engineModule, texts: inputs },
        ),
      );
      await page.close();
      // oxlint-enable no-await-in-loop
    }
    const ms = (pick: (result: (typeof results)[number]) => number) => {
      const values = results.map(pick);
      const [low, high] = [Math.min(...values), Math.max(...values)];
      return `${median(values).toFixed(2)} ms (${low.toFixed(2)} to ${high.toFixed(2)})`;
    };
    console.log(`Chromium ${browser.version()}, ${slowdown}x CPU slowdown, median of ${runs} runs:
  start: ${ms(({ start }) => start)}
  longest task while it starts (0 is under 50 ms): ${ms(({ blocked }) => blocked)}
  first evaluation: ${ms(({ first }) => first)}
  one evaluation of the next 1,000: ${ms(({ each }) => each)}`);
  });
}
