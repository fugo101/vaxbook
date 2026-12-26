/**
 * The saves that can lead out of "Chưa nhập xong" ("Not finished entering", spec
 * F03.6). The store has no engine: a judge that it is given says whether the
 * profile leaves.
 */
import "fake-indexeddb/auto";
import { IDBFactory, IDBObjectStore } from "fake-indexeddb";
import { openDB } from "idb";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { DoseInput, GuestDose, GuestProfile, Judge } from "../src/guest";

type Guest = typeof import("../src/guest");

/** The module as a new page has it: no connection, and nothing remembered. */
async function openPage(): Promise<Guest> {
  vi.resetModules();
  return import("../src/guest");
}

const deviceTimeZone = process.env.TZ;
let guest: Guest;

beforeEach(async () => {
  vi.stubGlobal("indexedDB", new IDBFactory());
  // A device behind Vietnam, at a time when it is already the next day there.
  process.env.TZ = "America/Los_Angeles";
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2026-02-28T18:00:00Z") });
  guest = await openPage();
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  if (deviceTimeZone === undefined) delete process.env.TZ;
  else process.env.TZ = deviceTimeZone;
});

const id = (n: number) => `019b0000-0000-7000-8000-00000000000${n}`;

const open: GuestProfile = {
  id: id(1),
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "month", value: "2024-05" },
  historyStatus: "notFinished",
  historyStatusAt: "2025-01-01",
  doses: [],
  declarations: [],
};
const left: GuestProfile = { ...open, historyStatus: "finished", historyStatusAt: "2026-03-01" };

const input: DoseInput = { diseases: ["measles"], date: { precision: "unknown" } };
const dose: GuestDose = { id: id(7), ...input };
const answered: GuestDose = { id: id(5), ...input };
const record = (kind: "unknown" | "confirmedNotVaccinated" | "immune") => ({
  disease: "measles",
  kind,
  createdAt: "2026-03-01",
});

async function records(): Promise<unknown[]> {
  const db = await openDB("vaxbook");
  const all = await db.getAll("profiles");
  db.close();
  return all;
}

async function write(store: "profiles" | "meta", value: unknown, key?: string) {
  await guest.listProfiles();
  const db = await openDB("vaxbook");
  await db.put(store, value, key);
  db.close();
}

/** A stored profile, on a device where the disclaimer is accepted. */
async function seed(profile: GuestProfile) {
  await guest.acceptDisclaimer();
  await write("profiles", profile);
}

const yes = () => vi.fn<Judge>(() => true);
const no = () => vi.fn<Judge>(() => false);

/** Each save that can lead to the exit: what is stored before it, and what it adds. */
const saves: {
  name: string;
  from: GuestProfile;
  to: GuestProfile;
  save: (judge?: Judge) => Promise<object>;
}[] = [
  {
    name: "a new dose",
    from: open,
    to: { ...open, doses: [dose] },
    save: (judge) => guest.createDose(id(1), id(7), input, judge),
  },
  {
    name: "an edited dose",
    from: { ...open, doses: [dose] },
    to: { ...open, doses: [{ ...dose, note: "n" }] },
    save: (judge) => guest.updateDose(id(1), id(7), { ...input, note: "n" }, judge),
  },
  {
    name: 'the answer "given"',
    from: open,
    to: { ...open, doses: [answered] },
    save: (judge) => guest.saveAnswer(id(1), "measles", "given", { doseId: id(5) }, judge),
  },
  ...(["unknown", "confirmedNotVaccinated"] as const).flatMap((kind) => [
    {
      name: `the answer ${kind}`,
      from: open,
      to: { ...open, declarations: [record(kind)] },
      save: (judge?: Judge) => guest.saveAnswer(id(1), "measles", kind, { doseId: id(5) }, judge),
    },
    {
      name: `the record ${kind}`,
      from: open,
      to: { ...open, declarations: [record(kind)] },
      save: (judge?: Judge) => guest.saveDeclaration(id(1), "measles", { kind }, judge),
    },
  ]),
];

/** `to` once it has left: the rest stays as the save stores it. */
const finished = (to: GuestProfile): GuestProfile => ({
  ...to,
  historyStatus: "finished",
  historyStatusAt: "2026-03-01",
});

describe.each(saves)("$name", ({ from, to, save }) => {
  beforeEach(() => seed(from));

  test("leaves the state in one put when the judge says so", async () => {
    const judge = yes();
    const put = vi.spyOn(IDBObjectStore.prototype, "put");
    expect(await save(judge)).toMatchObject({ finishedHistory: true });
    expect(put).toHaveBeenCalledTimes(1);
    expect(await records()).toStrictEqual([finished(to)]);
  });

  test("gives the judge the stored profile and the one of this save", async () => {
    const judge = no();
    expect(await save(judge)).not.toHaveProperty("finishedHistory");
    expect(judge.mock.calls).toStrictEqual([[from, to]]);
    expect(await records()).toStrictEqual([to]);
  });

  test("is stored as before without a judge", async () => {
    expect(await save()).not.toHaveProperty("finishedHistory");
    expect(await records()).toStrictEqual([to]);
  });

  test("is stored, and stays, when the judge throws", async () => {
    const judge = vi.fn<Judge>(() => {
      throw new Error("the engine broke off");
    });
    expect(await save(judge)).not.toHaveProperty("finishedHistory");
    expect(judge).toHaveBeenCalledTimes(1);
    expect(await records()).toStrictEqual([to]);
  });

  test.each([
    ["no version", () => write("meta", "", "disclaimerVersionAccepted")],
    ["an older version", () => write("meta", "0", "disclaimerVersionAccepted")],
    // "Xoá toàn bộ", and then a new profile, under a page that is still open.
    [
      "nothing, after all was deleted",
      async () => {
        await guest.deleteAll();
        await write("profiles", from);
      },
    ],
  ])("calls no judge when %s is accepted", async (_, change) => {
    await change();
    const judge = yes();
    expect(await save(judge)).not.toHaveProperty("finishedHistory");
    expect(judge).not.toHaveBeenCalled();
    expect(await records()).toStrictEqual([to]);
  });

  // Another tab chose it. The judge still runs, for the warnings.
  test.each(["finished", "forgotChildhood", "notVaccinated"] as const)(
    "keeps the status %s and its day, whatever the judge says",
    async (historyStatus) => {
      await write("profiles", { ...from, historyStatus });
      const judge = yes();
      expect(await save(judge)).not.toHaveProperty("finishedHistory");
      expect(judge).toHaveBeenCalledTimes(1);
      expect(await records()).toStrictEqual([{ ...to, historyStatus }]);
    },
  );

  test("changes neither the save nor the status when it does not commit", async () => {
    failCommit();
    await expect(save(yes())).rejects.toMatchObject({ name: "GuestStoreError", kind: "storage" });
    expect(await records()).toStrictEqual([from]);
    expect(await save(yes())).toMatchObject({ finishedHistory: true });
    expect(await records()).toStrictEqual([finished(to)]);
  });
});

/** The next put succeeds, and its transaction then does not commit, as on a full disk. */
function failCommit() {
  const prototype = IDBObjectStore.prototype;
  const real = Reflect.get(prototype, "put");
  Reflect.set(prototype, "put", function (this: IDBObjectStore, ...args: unknown[]) {
    Reflect.set(prototype, "put", real);
    const request: EventTarget = Reflect.apply(real, this, args);
    request.addEventListener("success", () => this.transaction.abort());
    return request;
  });
}

// Just before and at midnight in Vietnam, which is the afternoon before in UTC.
test.each([
  ["2026-03-14T16:59:59.999Z", "2026-03-14"],
  ["2026-03-14T17:00:00Z", "2026-03-15"],
])("at %s the day of the exit is %s", async (now, historyStatusAt) => {
  await seed(open);
  vi.setSystemTime(new Date(now));
  await guest.createDose(id(1), id(7), input, yes());
  expect(await records()).toStrictEqual([
    { ...open, historyStatus: "finished", historyStatusAt, doses: [dose] },
  ]);
});

test("by two connections at once, the last judge sees both doses", async () => {
  await seed(open);
  const other = await openPage();
  await Promise.all([guest.listProfiles(), other.listProfiles()]);
  const judge = vi.fn<Judge>((_, after) => after.doses.length === 2);
  const [first, second] = await Promise.all([
    guest.createDose(id(1), id(7), input, judge),
    other.createDose(id(1), id(8), input, judge),
  ]);
  expect(first).not.toHaveProperty("finishedHistory");
  expect(second).toMatchObject({ finishedHistory: true });
  expect(await records()).toStrictEqual([{ ...left, doses: [dose, { ...input, id: id(8) }] }]);
});

test("the judge has the day of a status that another tab set again", async () => {
  await seed(open);
  const other = await openPage();
  const changes = { nickname: "Bé Na", birth: open.birth };
  await other.updateProfile(id(1), { ...changes, historyStatus: "forgotChildhood" });
  await other.updateProfile(id(1), { ...changes, historyStatus: "notFinished" });
  const judge = yes();
  await guest.createDose(id(1), id(7), input, judge);
  expect(judge.mock.calls[0]?.[0]).toStrictEqual({ ...open, historyStatusAt: "2026-03-01" });
  expect(await records()).toStrictEqual([{ ...left, doses: [dose] }]);
});

/** What is stored beside the open profile, and a save of it. */
type Stored = [string, Partial<GuestProfile>, (judge: Judge) => Promise<object>];

describe("a save that changes nothing calls no judge and keeps the status", () => {
  test.each<Stored>([
    [
      "a new dose with the ID again",
      { doses: [dose] },
      (judge: Judge) => guest.createDose(id(1), id(7), { ...input, note: "n" }, judge),
    ],
    [
      'the answer "given" again',
      { doses: [answered] },
      (judge: Judge) => guest.saveAnswer(id(1), "measles", "given", { doseId: id(5) }, judge),
    ],
    [
      "a history answer again",
      { declarations: [record("unknown")] },
      (judge: Judge) => guest.saveAnswer(id(1), "measles", "unknown", { doseId: id(5) }, judge),
    ],
  ])("%s", async (_, stored, save) => {
    const profile: GuestProfile = { ...open, ...stored };
    await seed(profile);
    const judge = yes();
    expect(await save(judge)).not.toHaveProperty("finishedHistory");
    expect(judge).not.toHaveBeenCalled();
    expect(await records()).toStrictEqual([profile]);
  });
});

// The user presses "Lưu" ("Save") on what is stored: a save, unlike a repeated one.
test.each<Stored>([
  [
    "an edit that stores the same dose",
    { doses: [dose] },
    (judge: Judge) => guest.updateDose(id(1), id(7), input, judge),
  ],
  [
    "the stored record saved again",
    { declarations: [record("unknown")] },
    (judge: Judge) => guest.saveDeclaration(id(1), "measles", { kind: "unknown" }, judge),
  ],
])("%s can lead to the exit", async (_, stored, save) => {
  const profile: GuestProfile = { ...open, ...stored };
  await seed(profile);
  expect(await save(yes())).toMatchObject({ finishedHistory: true });
  expect(await records()).toStrictEqual([finished(profile)]);
});

test.each([
  { kind: "immune" },
  { kind: "doctorAdvisedAgainst" },
  { kind: "declined" },
  { kind: "postponedUntil", until: { day: "1", month: "4", year: "2026" } },
] as const)("the record $kind never leads to the exit", async (declaration) => {
  await seed(open);
  const judge = yes();
  const saved = await guest.saveDeclaration(id(1), "measles", declaration, judge);
  expect(saved).not.toHaveProperty("finishedHistory");
  expect(judge).not.toHaveBeenCalled();
  expect(await records()).toMatchObject([{ historyStatus: "notFinished" }]);
});

test.each([
  [
    "a new record beside a dose",
    (judge: Judge) => guest.saveDeclaration(id(1), "measles", { kind: "unknown" }, judge),
  ],
  [
    "an answer whose question is gone",
    (judge: Judge) => guest.saveAnswer(id(1), "measles", "unknown", { doseId: id(5) }, judge),
  ],
  ["a dose that is gone", (judge: Judge) => guest.updateDose(id(1), id(8), input, judge)],
  ["a profile that is gone", (judge: Judge) => guest.createDose(id(2), id(8), input, judge)],
])("%s is refused, with no judge and no new status", async (_, save) => {
  const profile = { ...open, doses: [dose] };
  await seed(profile);
  const judge = yes();
  await expect(save(judge)).rejects.toMatchObject({ name: "GuestStoreError" });
  expect(judge).not.toHaveBeenCalled();
  expect(await records()).toStrictEqual([profile]);
});
