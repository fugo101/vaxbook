import "fake-indexeddb/auto";
import { IDBFactory, IDBObjectStore } from "fake-indexeddb";
import { openDB } from "idb";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type * as Guest from "../src/guest";
import { acceptedFiles, dataFile, fileBytes, first, id } from "./open-data-file-fixtures";

let guest: typeof Guest;

beforeEach(async () => {
  vi.stubGlobal("indexedDB", new IDBFactory());
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2026-12-27T05:00:00Z") });
  vi.resetModules();
  guest = await import("../src/guest");
});

afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

test.each(acceptedFiles)("opens $name", async ({ file, bytes, expected }) => {
  expect(await guest.openDataFile(bytes ?? fileBytes(file), "mine")).toMatchObject({
    kind: "opened",
    day: "2026-12-27",
    addedProfiles: file.profiles.length,
  });
  expect(await guest.listProfiles()).toStrictEqual(expected ?? file.profiles);
});

test("names each outcome on its own line, including equal kept lines", async () => {
  const { openSummary } = await import("../src/app/pages/open-data-file-summary");
  expect(
    openSummary({
      kind: "opened",
      day: "2026-12-27",
      addedProfiles: 2,
      addedDoses: 5,
      alreadyThere: ["Mẹ", "Bé\n\u2028\u2029  Bi"],
      becameFamily: "Tôi",
      kept: Array.from({ length: 2 }, () => ({ nickname: "Bé Na", deviceDoses: 5, fileDoses: 7 })),
    }),
  ).toBe(
    [
      "Đã thêm 2 hồ sơ, 5 mũi tiêm.",
      "Đã có sẵn trên thiết bị: “Mẹ”, “Bé Bi”.",
      "Đã thêm “Tôi” như người thân. Nếu cần, hãy sửa biệt danh để khỏi nhầm.",
      "Giữ nguyên “Bé Na” trên thiết bị (5 mũi tiêm), khác với bản trong tệp tạo ngày 27/12/2026 (7 mũi tiêm).",
      "Giữ nguyên “Bé Na” trên thiết bị (5 mũi tiêm), khác với bản trong tệp tạo ngày 27/12/2026 (7 mũi tiêm).",
      "Muốn dùng bản trong tệp, hãy xoá hồ sơ đó trên thiết bị rồi mở lại tệp.",
    ].join("\n"),
  );
});

const remove = Symbol();
const isFixtureObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null;
function change(file: Record<string, unknown>, path: string, value: unknown) {
  const parts = path.split(".");
  const key = parts.pop() ?? "";
  const target = parts.reduce((object, part) => {
    const next = object[part];
    if (!isFixtureObject(next)) throw new Error(`no fixture object at ${part}`);
    return next;
  }, file);
  if (value === remove) delete target[key];
  else Object.defineProperty(target, key, { value, enumerable: true, configurable: true });
}

const profile = "profiles.0";
const dose = `${profile}.doses.0`;
const declaration = `${profile}.declarations.0`;
const pregnancy = `${profile}.pregnancy`;

const refusedMembers: [string, string, unknown][] = [
  ["another schema version", "schemaVersion", 2],
  ["a missing required member", "profiles", remove],
  ["a null required member", `${profile}.birth`, null],
  ["a null optional member", `${dose}.note`, null],
  ["a wrong object type", `${dose}.date`, []],
  ["a wrong array type", `${profile}.declarations`, {}],
  ["a wrong boolean type", `${profile}.is_self`, 0],
  ["a wrong string type", `${dose}.note`, false],
  ["a wrong sex", `${profile}.sex`, "unknown"],
  ["a wrong history status", `${profile}.historyStatus`, "done"],
  ["a wrong declaration kind", `${declaration}.kind`, "skip"],
  ["a wrong pregnancy status", "profiles.1.pregnancy.status", "maybe"],
  ["a wrong birth precision", "profiles.1.birth.precision", "unknown"],
  ["a wrong dose precision", `${dose}.date`, { precision: "none" }],
  ["a value with unknown precision", `${dose}.date.precision`, "unknown"],
  ["a value with none precision", "profiles.1.birth.value", "2000"],
  ["a missing date value", `${dose}.date.value`, remove],
  ["a noncanonical recall date", `${profile}.birth.value`, "2020-5-1"],
  ["a noncanonical recorded day", `${profile}.historyStatusAt`, "2025-3-01"],
  ["an impossible day", `${dose}.date.value`, "2021-02-29"],
  ["an impossible month", `${profile}.doses.1.date.value`, "2022-13"],
  ["a year before 1900", `${profile}.historyStatusAt`, "1899-12-31"],
  ["a year after 2199", `${declaration}.createdAt`, "2200-01-01"],
  ["a malformed timestamp", "exported_at", "2026-12-27"],
  ["a noncanonical timestamp date", "exported_at", "2026-2-27T00:00:00Z"],
  ["an impossible timestamp date", "exported_at", "2026-02-29T00:00:00Z"],
  ["a timestamp without a zone", "exported_at", "2026-12-27T00:00:00"],
  ["an impossible timestamp hour", "exported_at", "2026-12-27T24:00:00Z"],
  ["an impossible timestamp offset", "exported_at", "2026-12-27T00:00:00+00:60"],
  ["a timestamp with second 60", "exported_at", "2016-12-31T23:59:60Z"],
  ["a timestamp with lowercase t", "exported_at", "2026-12-27t00:00:00Z"],
  ["a timestamp with lowercase z", "exported_at", "2026-12-27T00:00:00z"],
  ["a non-v7 profile ID", `${profile}.id`, "019b0000-0000-4000-8000-000000000001"],
  ["an uppercase dose ID", `${dose}.id`, "019B0000-0000-7000-8000-000000000011"],
  ["a dose ID with a wrong variant", `${dose}.id`, "019b0000-0000-7000-7000-000000000011"],
  ["a repeated profile ID", "profiles.1.id", id(1)],
  ["a repeated dose ID in one profile", `${profile}.doses.1.id`, id(11)],
  [
    "a repeated dose ID across profiles",
    "profiles.1.doses",
    [first(first(dataFile().profiles).doses)],
  ],
  ["a malformed dose disease ID", `${profile}.doses.1.diseases.0`, "measles_"],
  ["a malformed declaration disease ID", `${declaration}.disease`, "Measles"],
  ["a malformed product ID", `${dose}.product`, "-rotarix"],
  ["a nickname empty after cleaning", `${profile}.nickname`, "\u0000"],
  ["no diseases", `${profile}.doses.1.diseases`, []],
  ["a disease twice in one dose", `${profile}.doses.1.diseases`, ["measles", "measles"]],
  ["both vaccine members", `${dose}.freeProduct`, "Name"],
  ["a free product empty after cleaning", `${profile}.doses.1.freeProduct`, "\u0000"],
  ["dose numbers as a list", `${dose}.doseNumbers`, []],
  ["a dose number as text", `${dose}.doseNumbers.measles`, "1"],
  ["a fractional dose number", `${dose}.doseNumbers.measles`, 1.5],
  ["a dose number below 1", `${dose}.doseNumbers.measles`, 0],
  ["a dose number above 999", `${dose}.doseNumbers.measles`, 1000],
  ["a dose number for another disease", `${dose}.doseNumbers.rotavirus`, 1],
  ["a declaration disease twice", `${profile}.declarations.1.disease`, "measles"],
  ["a postponement without until", `${profile}.declarations.1.until`, remove],
  ["until on another declaration", `${declaration}.until`, "2027-01-01"],
  ["pregnancy without a due date", `${pregnancy}.dueDate`, remove],
  ["planning with a due date", `${pregnancy}.status`, "planning"],
  ["a wrong value in the last profile only", "profiles.1.nickname", ""],
];

for (const [name, at] of [
  ["file", ""],
  ["profile", profile],
  ["birth", `${profile}.birth`],
  ["dose", dose],
  ["dose date", `${dose}.date`],
  ["dose number map", `${dose}.doseNumbers`],
  ["declaration", declaration],
  ["pregnancy", pregnancy],
]) {
  for (const key of ["extra", "__proto__"]) {
    refusedMembers.push([`${key} in the ${name}`, at ? `${at}.${key}` : key, 1]);
  }
}

async function refusedWithoutWriting(bytes: Uint8Array<ArrayBuffer>) {
  return [await guest.openDataFile(bytes), await guest.listProfiles()];
}

test.each(refusedMembers)("refuses %s without storing any profile", async (_, path, value) => {
  const file = dataFile();
  change(file, path, value);
  expect(await refusedWithoutWriting(fileBytes(file))).toEqual([{ kind: "refused" }, []]);
});

const utf16 = new Uint8Array(Buffer.from("\uFEFF" + JSON.stringify(dataFile()), "utf16le"));
test.each([
  ["an empty file", new Uint8Array()],
  ["cut-off JSON", new TextEncoder().encode(JSON.stringify(dataFile()).slice(0, -1))],
  [
    "invalid UTF-8 inside a nickname",
    fileBytes({
      ...dataFile(),
      profiles: dataFile().profiles.map((p) => ({ ...p, nickname: "BAD" })),
    }).map((byte) => (byte === 66 ? 255 : byte)),
  ],
  ["UTF-16", utf16],
  ["100,000 nested arrays", new TextEncoder().encode("[".repeat(100_000) + "]".repeat(100_000))],
] as const)("refuses %s without storing any profile", async (_, bytes) => {
  expect(await refusedWithoutWriting(bytes)).toEqual([{ kind: "refused" }, []]);
});

test("refuses two self profiles without storing either", async () => {
  const file = dataFile();
  for (const person of file.profiles) person.is_self = true;
  expect(await refusedWithoutWriting(fileBytes(file))).toEqual([{ kind: "refused" }, []]);
});

test("summarizes already stored profiles in ID order even when the file order differs", async () => {
  await guest.openDataFile(fileBytes(dataFile()));
  const incoming = dataFile();
  incoming.profiles = incoming.profiles.toReversed();
  expect(await guest.openDataFile(fileBytes(incoming))).toMatchObject({
    kind: "opened",
    alreadyThere: [" Bé Na ", "Mẹ"],
  });
});

async function meta() {
  await guest.listProfiles();
  const db = await openDB("vaxbook");
  const tx = db.transaction("meta");
  const entries = await Promise.all([tx.store.getAllKeys(), tx.store.getAll()]);
  db.close();
  return entries;
}

function selfFile() {
  const file = dataFile();
  first(file.profiles).is_self = true;
  return file;
}

test.each(["mine", "someoneElse"] as const)(
  "asks before writing anything, then opens with %s",
  async (answer) => {
    const file = selfFile();
    const bytes = fileBytes(file);
    expect(await guest.openDataFile(bytes)).toEqual({ kind: "question" });
    expect(await guest.listProfiles()).toEqual([]);
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
    expect(await guest.openDataFile(bytes, answer)).toEqual({
      kind: "opened",
      day: "2026-12-27",
      addedProfiles: 2,
      addedDoses: 2,
      alreadyThere: [],
      ...(answer === "someoneElse" ? { becameFamily: " Bé Na " } : {}),
      kept: [],
    });
    expect(first(await guest.listProfiles()).is_self).toBe(answer === "mine");
    expect(await guest.openDataFile(bytes)).toEqual({
      kind: "opened",
      day: "2026-12-27",
      addedProfiles: 0,
      addedDoses: 0,
      alreadyThere: [" Bé Na ", "Mẹ"],
      kept: [],
    });
  },
);

test("a self profile already on the device makes the file's self a family member", async () => {
  const existing = await guest.createProfile(id(3), {
    nickname: "Tôi",
    is_self: true,
    birth: { precision: "none" },
    historyStatus: "finished",
  });
  expect(await guest.openDataFile(fileBytes(selfFile()), "mine")).toMatchObject({
    kind: "opened",
    becameFamily: " Bé Na ",
  });
  expect((await guest.listProfiles()).filter(({ is_self }) => is_self)).toEqual([existing]);
});

test("an open question can go unanswered after another tab adds its self profile", async () => {
  const bytes = fileBytes(selfFile());
  expect(await guest.openDataFile(bytes)).toEqual({ kind: "question" });
  const existing = await guest.createProfile(id(3), {
    nickname: "Tôi",
    is_self: true,
    birth: { precision: "none" },
    historyStatus: "finished",
  });
  expect(await guest.openDataFile(bytes)).toMatchObject({
    kind: "opened",
    addedProfiles: 2,
    becameFamily: " Bé Na ",
  });
  expect((await guest.listProfiles()).filter(({ is_self }) => is_self)).toEqual([existing]);
});

test("a self answer for a profile already stored cannot change its mark", async () => {
  await guest.openDataFile(fileBytes(dataFile()));
  const before = await guest.listProfiles();
  expect(await guest.openDataFile(fileBytes(selfFile()), "mine")).toMatchObject({
    kind: "opened",
    alreadyThere: [" Bé Na ", "Mẹ"],
  });
  expect(await guest.listProfiles()).toStrictEqual(before);
});

test.each(["older", "newer"] as const)(
  "keeps a stored profile when the file is %s, until the stored profile is deleted",
  async (age) => {
    await guest.openDataFile(fileBytes(dataFile()));
    const before = await guest.listProfiles();
    const file = dataFile();
    file.exported_at = age === "older" ? "2025-01-01T00:00:00Z" : "2027-01-01T00:00:00Z";
    first(file.profiles).doses.pop();
    expect(await guest.openDataFile(fileBytes(file))).toMatchObject({
      kind: "opened",
      addedProfiles: 0,
      alreadyThere: ["Mẹ"],
      kept: [{ nickname: " Bé Na ", deviceDoses: 2, fileDoses: 1 }],
    });
    expect(await guest.listProfiles()).toStrictEqual(before);
    await guest.deleteProfile(id(1));
    expect(await guest.openDataFile(fileBytes(file))).toMatchObject({
      kind: "opened",
      addedProfiles: 1,
    });
    expect(await guest.listProfiles()).toStrictEqual(file.profiles);
  },
);

test("the canonical comparison ignores member order and a lone surrogate replaced by the download", async () => {
  const file = dataFile();
  await guest.openDataFile(fileBytes(file));
  const firstProfile = first(file.profiles);
  const db = await openDB("vaxbook");
  await db.put("profiles", {
    ...Object.fromEntries(Object.entries(firstProfile).toReversed()),
    nickname: "Na\ud800",
  });
  db.close();
  firstProfile.nickname = "Na\uFFFD";
  expect(await guest.openDataFile(fileBytes(file))).toMatchObject({
    kind: "opened",
    alreadyThere: ["Na\ud800", "Mẹ"],
    kept: [],
  });
});

test("a stored record the reader refuses is kept as different", async () => {
  await guest.openDataFile(fileBytes(dataFile()));
  const db = await openDB("vaxbook");
  const damaged = { ...(await guest.getProfile(id(1))), extra: true };
  await db.put("profiles", damaged);
  db.close();
  expect(await guest.openDataFile(fileBytes(dataFile()))).toMatchObject({
    kind: "opened",
    kept: [{ nickname: " Bé Na ", deviceDoses: 2, fileDoses: 2 }],
  });
  expect(await guest.getProfile(id(1))).toStrictEqual(damaged);
});

test("a damaged stored nickname and dose list still leave the stored record in place", async () => {
  await guest.openDataFile(fileBytes(dataFile()));
  const db = await openDB("vaxbook");
  const damaged = { ...(await guest.getProfile(id(1))), nickname: 7, doses: null };
  await db.put("profiles", damaged);
  db.close();
  expect(await guest.openDataFile(fileBytes(dataFile()))).toMatchObject({
    kind: "opened",
    kept: [{ nickname: " Bé Na ", deviceDoses: 0, fileDoses: 2 }],
  });
  expect(await guest.getProfile(id(1))).toStrictEqual(damaged);
});

test.each([
  ["a new profile", false, false],
  ["an unanswered self profile", true, false],
  ["another new profile in the same file", false, true],
] as const)("refuses a stored dose ID under %s before asking or adding", async (_, self, extra) => {
  await guest.openDataFile(fileBytes(dataFile()));
  await guest.acceptDisclaimer();
  const before = await guest.listProfiles();
  const acceptance = await meta();
  const file = dataFile();
  const incoming = first(file.profiles);
  incoming.id = id(4);
  incoming.is_self = self;
  file.profiles = extra ? [{ ...first(file.profiles.slice(1)), id: id(3) }, incoming] : [incoming];
  expect(await guest.openDataFile(fileBytes(file))).toEqual({ kind: "refused" });
  expect(await guest.listProfiles()).toStrictEqual(before);
  expect(await meta()).toStrictEqual(acceptance);
});

test("a kept copy may contain a dose ID that belongs to another stored profile", async () => {
  await guest.openDataFile(fileBytes(dataFile()));
  const before = await guest.listProfiles();
  const file = dataFile();
  const other = first(file.profiles.slice(1));
  other.doses = first(file.profiles).doses;
  file.profiles = [other];
  expect(await guest.openDataFile(fileBytes(file))).toMatchObject({
    kind: "opened",
    kept: [{ nickname: "Mẹ", deviceDoses: 0, fileDoses: 2 }],
  });
  expect(await guest.listProfiles()).toStrictEqual(before);
});

test("a failure adding the last profile rolls back every add", async () => {
  await guest.createProfile(id(3), first(dataFile().profiles));
  await guest.acceptDisclaimer();
  const before = await guest.listProfiles();
  const acceptance = await meta();
  // oxlint-disable-next-line typescript/unbound-method -- the mock calls it with its store
  const add = IDBObjectStore.prototype.add;
  vi.spyOn(IDBObjectStore.prototype, "add").mockImplementation(function (
    this: IDBObjectStore,
    value,
  ) {
    if (value.id === id(2)) throw new DOMException("store full", "QuotaExceededError");
    return add.call(this, value);
  });
  await expect(guest.openDataFile(fileBytes(dataFile()))).rejects.toMatchObject({
    kind: "storage",
  });
  expect(await guest.listProfiles()).toStrictEqual(before);
  expect(await meta()).toStrictEqual(acceptance);
});

test("two pages opening the same file at once leave one set and preserve meta", async () => {
  await guest.acceptDisclaimer();
  const acceptance = await meta();
  vi.resetModules();
  const second = await import("../src/guest");
  const file = selfFile();
  const bytes = fileBytes(file);
  const results = await Promise.all([
    guest.openDataFile(bytes, "mine"),
    second.openDataFile(bytes, "mine"),
  ]);
  expect(results).toMatchObject([
    { kind: "opened", addedProfiles: expect.any(Number) },
    { kind: "opened", addedProfiles: expect.any(Number) },
  ]);
  expect(
    results
      .map((result) => (result.kind === "opened" ? result.addedProfiles : -1))
      .toSorted((a, b) => a - b),
  ).toEqual([0, 2]);
  expect(await guest.listProfiles()).toStrictEqual(file.profiles);
  expect(await meta()).toStrictEqual(acceptance);
});

test("an aborted open adds nothing even while waiting for the store", async () => {
  await guest.listProfiles();
  const abort = new AbortController();
  const opening = guest.openDataFile(fileBytes(dataFile()), undefined, abort.signal);
  abort.abort();
  expect(await opening).toEqual({ kind: "aborted" });
  expect(await guest.listProfiles()).toEqual([]);
});

test("guest writes round trip with all recorded days and optional members", async () => {
  const mine = id(1);
  const family = id(2);
  await guest.createProfile(mine, { ...first(selfFile().profiles), historyStatus: "notFinished" });
  await guest.createProfile(family, first(dataFile().profiles.slice(1)));
  const check = async () => {
    const before = await guest.listProfiles();
    const file = await guest.makeDataFile();
    expect(file.name).toBe("vaxbook-2026-12-27.json");
    const otherStore = new IDBFactory();
    vi.stubGlobal("indexedDB", otherStore);
    vi.resetModules();
    const other = await import("../src/guest");
    expect(await other.openDataFile(new TextEncoder().encode(file.text), "mine")).toMatchObject({
      kind: "opened",
    });
    expect(await other.listProfiles()).toStrictEqual(before);
  };
  await check();
  await guest.updateProfile(mine, {
    nickname: "Tôi",
    birth: { precision: "month", value: "1990-05" },
    sex: "female",
  });
  await check();
  const given = first(first(dataFile().profiles).doses);
  await guest.createDose(mine, id(11), { ...given, vaccine: { kind: "product", id: "rotarix" } });
  await guest.createDose(mine, id(12), {
    diseases: ["mumps"],
    date: { precision: "month", value: "2023-02" },
    vaccine: { kind: "typed", name: " Ngoài danh mục " },
  });
  await guest.createDose(mine, id(13), {
    diseases: ["rota"],
    date: { precision: "year", value: "2024" },
  });
  await guest.saveAnswer(mine, "tetanus", "given", { doseId: id(14) });
  await check();
  await guest.updateDose(mine, id(11), { ...given, vaccine: { kind: "none" } });
  await guest.deleteDose(mine, id(13));
  const declarations: Guest.DeclarationInput[] = [
    { kind: "unknown" },
    { kind: "confirmedNotVaccinated" },
    { kind: "immune" },
    { kind: "doctorAdvisedAgainst" },
    { kind: "postponedUntil", until: { day: "1", month: "3", year: "2027" } },
    { kind: "declined" },
  ];
  await Promise.all(
    declarations.map((input, index) => guest.saveDeclaration(family, `disease-${index}`, input)),
  );
  await guest.saveAnswer(family, "measles", "unknown", { doseId: id(15) });
  await guest.savePregnancy(mine, { status: "planning" });
  await guest.savePregnancy(family, {
    status: "pregnant",
    dueDate: { day: "1", month: "5", year: "2027" },
  });
  await check();
  await guest.deleteDeclaration(family, "measles");
  await guest.removePregnancy(mine);
  await guest.finishHistory(mine);
  await guest.acceptDisclaimer();
  await guest.updateProfile(family, {
    nickname: "Mẹ",
    birth: { precision: "none" },
    historyStatus: "notFinished",
  });
  await guest.saveAnswer(family, "rota", "confirmedNotVaccinated", { doseId: id(16) }, () => true);
  expect((await guest.getProfile(family)).historyStatus).toBe("finished");
  await check();
});

test("an empty list of profiles reports that nothing was added", async () => {
  const { openSummary } = await import("../src/app/pages/open-data-file-summary");
  const opened = await guest.openDataFile(fileBytes({ ...dataFile(), profiles: [] }));
  if (opened.kind !== "opened") throw new Error("the file should open");
  expect(openSummary(opened)).toBe("Không có hồ sơ nào được thêm.");
});

test("an action abandoned after adding profiles tells nothing on the next page", async () => {
  const { action } = await import("../src/app/pages/open-data-file-action");
  const { takeAnnouncement } = await import("../src/app/status");
  const abort = new AbortController();
  // oxlint-disable-next-line typescript/unbound-method -- the mock calls it with its store
  const add = IDBObjectStore.prototype.add;
  vi.spyOn(IDBObjectStore.prototype, "add").mockImplementation(function (
    this: IDBObjectStore,
    value,
  ) {
    const writing = add.call(this, value);
    if (value.id === id(2))
      writing.addEventListener("success", () => abort.abort(), { once: true });
    return writing;
  });
  const file = dataFile();
  const form = new FormData();
  form.set("data-file", new File([fileBytes(file)], "data.json"));
  const request = new Request("https://example.test/mo-tep", {
    method: "POST",
    body: form,
    signal: abort.signal,
  });
  expect(await action({ request })).toBeNull();
  expect(await guest.listProfiles()).toStrictEqual(file.profiles);
  expect(takeAnnouncement()).toBe("");
});
