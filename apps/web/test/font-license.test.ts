import { readFileSync } from "node:fs";
import { expect, test } from "vitest";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");

// The binary serves the font, and OFL-1.1 wants its copyright notice and text in
// every copy. Vite puts public/ into the build, next to the font files.
test("the build ships the font's licence, as the font package has it", () => {
  expect(read("../public/licenses/be-vietnam-pro-OFL.txt")).toBe(
    read("../node_modules/@fontsource/be-vietnam-pro/LICENSE"),
  );
});
