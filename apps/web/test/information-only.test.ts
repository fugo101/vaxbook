import { expect, test } from "vitest";
import {
  informationOnlyAnnouncement,
  informationOnlyDiseases,
  informationOnlyLine,
  isInformationOnly,
} from "../src/advice";
import type { Disease } from "../src/contracts/ruleset.gen";

const rabies: Disease = { id: "rabies", name: "Dại", scheduling: "infoOnly" };
const rsv: Disease = { id: "rsv", name: "RSV", scheduling: "pregnancyInfoOnly" };
const measles: Disease = { id: "measles", name: "Sởi", scheduling: "scheduled" };
const pertussis: Disease = { id: "pertussis", name: "Ho gà" };
const diseases = [rabies, measles, rsv, pertussis];

test("both information-only kinds have no schedule", () => {
  expect(isInformationOnly(rabies)).toBe(true);
  expect(isInformationOnly(rsv)).toBe(true);
});

test("explicit and default scheduling are not information-only", () => {
  expect(isInformationOnly(measles)).toBe(false);
  expect(isInformationOnly(pertussis)).toBe(false);
});

test("only known information-only diseases are selected, in rule set order", () => {
  expect(
    informationOnlyDiseases(["rsv", "measles", "missing", "rabies", "pertussis"], diseases),
  ).toEqual([rabies, rsv]);
});

test("an absent ID does not produce a notice for any disease", () => {
  expect(informationOnlyDiseases(["missing"], diseases)).toEqual([]);
});

test("the dose has no known information-only diseases without a rule set", () => {
  expect(informationOnlyDiseases(["rabies", "rsv"])).toEqual([]);
});

const sentence = "VaxBook không nhắc lịch cho bệnh này, hãy theo lịch hẹn của cơ sở y tế";
const rabiesLine = `Dại — ${sentence}`;
const rsvLine = `RSV — ${sentence}`;
const bothLine = `Dại, RSV — ${sentence}`;

test("the notice line names a single disease before the sentence", () => {
  expect(informationOnlyLine([rabies])).toBe(rabiesLine);
});

test("the notice line shares one sentence across both names", () => {
  expect(informationOnlyLine(informationOnlyDiseases(["rsv", "rabies"], diseases))).toBe(bothLine);
});

test("there is no line when there are no notices", () => {
  expect(informationOnlyLine([])).toBe("");
});

const announcement = (before: string[], after: string[]) =>
  informationOnlyAnnouncement(before, after, diseases);

test("the first tick announces its disease", () => {
  expect(announcement([], ["rabies"])).toBe(rabiesLine);
});

test("a second tick announces only the new disease", () => {
  expect(announcement(["rabies"], ["rabies", "rsv"])).toBe(rsvLine);
});

test("a vaccine adding two notices announces them together in rule set order", () => {
  expect(announcement(["pertussis"], ["rsv", "rabies", "measles"])).toBe(bothLine);
});

test("removing one notice clears the announcement even if another notice stays", () => {
  expect(announcement(["rabies", "rsv"], ["rsv"])).toBe("");
});

test("unticking and reticking a disease announces it again", () => {
  expect(announcement(["rabies"], [])).toBe("");
  expect(announcement([], ["rabies"])).toBe(rabiesLine);
});

test("a change without any notice changes leaves the announcement alone", () => {
  expect(announcement([], ["measles", "missing"])).toBeUndefined();
  expect(announcement(["rsv"], ["pertussis", "rsv"])).toBeUndefined();
});

test("a change replacing one notice with another announces the new disease", () => {
  expect(announcement(["rabies"], ["rsv"])).toBe(rsvLine);
});
