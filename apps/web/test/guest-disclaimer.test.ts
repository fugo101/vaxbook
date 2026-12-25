import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { disclaimer } from "../src/guest";

// No endpoint gives a guest the version, so the web app has its own copy.
test("the disclaimer's version is the server's", () => {
  const path = new URL("../../api/internal/consent/consent.go", import.meta.url);
  const versions = [
    ...readFileSync(path, "utf8").matchAll(/^\s*DisclaimerVersion\s*=\s*"([^"]+)"$/gm),
  ].map((match) => match[1]);
  expect(versions).toStrictEqual([disclaimer.version]);
});

// Another text is another version, here and in consent.go (SAD §6.1).
test("version 1 has the text that was accepted under it", () => {
  expect(disclaimer).toStrictEqual({
    version: "1",
    text: "Tôi hiểu thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ",
  });
});
