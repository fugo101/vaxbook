import "fake-indexeddb/auto";
import { forceCloseDatabase, IDBFactory, IDBObjectStore } from "fake-indexeddb";
import { openDB } from "idb";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { DoseInput, GuestDose, GuestProfile, NewProfile } from "../src/guest";

type Guest = typeof import("../src/guest");

/** The module as a new page has it: no connection, and nothing remembered. */
async function openPage(): Promise<Guest> {
  vi.resetModules();
  return import("../src/guest");
}

const deviceTimeZone = process.env.TZ;
let factory: IDBFactory;
let guest: Guest;

beforeEach(async () => {
  factory = new IDBFactory();
  vi.stubGlobal("indexedDB", factory);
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

const family: NewProfile = {
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "month", value: "2024-05" },
  sex: "female",
  historyStatus: "notFinished",
};
const me: NewProfile = {
  nickname: "Tôi",
  is_self: true,
  birth: { precision: "none" },
  historyStatus: "forgotChildhood",
};

const storedFamily: GuestProfile = {
  id: id(1),
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "month", value: "2024-05" },
  sex: "female",
  historyStatus: "notFinished",
  historyStatusAt: "2026-03-01",
  doses: [],
  declarations: [],
};

/** Reads the database itself, not through the module. */
async function records(): Promise<unknown[]> {
  const db = await openDB("vaxbook");
  const all = await db.getAll("profiles");
  db.close();
  return all;
}

/** The keys and the values of the other store. */
async function meta(): Promise<unknown[]> {
  const db = await openDB("vaxbook");
  const all = [await db.getAllKeys("meta"), await db.getAll("meta")];
  db.close();
  return all;
}

/** A record with what later slices put in it, written past the module. */
async function seed(profile: GuestProfile) {
  await guest.listProfiles();
  const db = await openDB("vaxbook");
  await db.put("profiles", profile);
  db.close();
}

const full: GuestProfile = {
  ...storedFamily,
  historyStatus: "finished",
  historyStatusAt: "2025-01-01",
  doses: [{ id: id(9), diseases: ["measles"], date: { precision: "unknown" } }],
  declarations: [{ disease: "measles", kind: "immune", createdAt: "2025-01-01" }],
  pregnancy: { status: "planning", setAt: "2025-01-01" },
};

const failure = (kind: string) => ({ name: "GuestStoreError", kind });

/** The next connection the module opens, as the browser has it. */
function captureConnection() {
  const open = vi.spyOn(factory, "open");
  return () => {
    const request = open.mock.results[0];
    if (request?.type !== "return") throw new Error("the module did not open");
    return request.value.result;
  };
}

const nextTask = () => new Promise((resolve) => setImmediate(resolve));

/** Long enough for what the database has begun. */
async function tasks() {
  // oxlint-disable-next-line no-await-in-loop -- one after the other
  for (let i = 0; i < 30; i += 1) await nextTask();
}

describe("creating a profile", () => {
  test("stores a whole DataFileProfile, in layout version 2", async () => {
    expect(await guest.createProfile(id(1), family)).toStrictEqual(storedFamily);
    expect(await records()).toStrictEqual([storedFamily]);
    const db = await openDB("vaxbook");
    expect([db.version, [...db.objectStoreNames]]).toStrictEqual([2, ["meta", "profiles"]]);
    db.close();
  });

  test("leaves blank members out, and none is null", async () => {
    // What a form could send for boxes left empty.
    const blank = Object.assign({ ...me }, { sex: "", birth: { precision: "none", value: "" } });
    await guest.createProfile(id(1), blank);
    expect(await records()).toStrictEqual([
      {
        id: id(1),
        nickname: "Tôi",
        is_self: true,
        birth: { precision: "none" },
        historyStatus: "forgotChildhood",
        historyStatusAt: "2026-03-01",
        doses: [],
        declarations: [],
      },
    ]);
  });

  test("stores no member the contract does not have", async () => {
    const extra = { ...family, historyStatusAt: "2000-01-01", addedLater: true };
    await guest.createProfile(id(1), extra);
    expect(await records()).toStrictEqual([storedFamily]);
  });

  test("trims the nickname and removes U+0000", async () => {
    await guest.createProfile(id(1), { ...family, nickname: " \u0000 Bé\u0000 Na \n\u0000" });
    expect(await records()).toStrictEqual([storedFamily]);
    expect(guest.cleanText(" \u0000 ")).toBe("");
  });

  test("with the same ID again counts as saved and changes nothing", async () => {
    await guest.createProfile(id(1), family);
    const again = await guest.createProfile(id(1), { ...family, nickname: "Khác" });
    expect(again).toStrictEqual(storedFamily);
    expect(await records()).toStrictEqual([storedFamily]);
  });

  test("twice at once for Me, with one ID, stores one record", async () => {
    await Promise.all([guest.createProfile(id(1), me), guest.createProfile(id(1), me)]);
    expect(await records()).toHaveLength(1);
  });

  test("refuses a second Me profile", async () => {
    await guest.createProfile(id(1), me);
    await expect(guest.createProfile(id(2), me)).rejects.toMatchObject(failure("selfExists"));
    expect(await records()).toHaveLength(1);
  });

  test("by two connections at once stores one Me profile", async () => {
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    const results = await Promise.allSettled([
      guest.createProfile(id(1), me),
      other.createProfile(id(2), me),
    ]);
    expect(results.map((result) => result.status)).toStrictEqual(["fulfilled", "rejected"]);
    expect(results[1]).toMatchObject({ reason: failure("selfExists") });
    expect(await records()).toHaveLength(1);
  });
});

describe("reading", () => {
  test("lists in the order of the IDs", async () => {
    await guest.createProfile(id(2), family);
    await guest.createProfile(id(1), me);
    expect((await guest.listProfiles()).map((profile) => profile.id)).toStrictEqual([id(1), id(2)]);
  });

  test("gets one profile, or says it is not found", async () => {
    await guest.createProfile(id(1), family);
    expect(await guest.getProfile(id(1))).toStrictEqual(storedFamily);
    await expect(guest.getProfile(id(2))).rejects.toMatchObject(failure("notFound"));
  });
});

describe("updating a profile", () => {
  const changes = { nickname: " Na ", birth: { precision: "year", value: "2023" } } as const;

  test("replaces what the form has and keeps the rest of the record", async () => {
    await seed({ ...full, is_self: true });
    const { sex: _, ...unsexed } = full;
    const want = { ...unsexed, is_self: true, nickname: "Na", birth: changes.birth };
    expect(await guest.updateProfile(id(1), changes)).toStrictEqual(want);
    expect(await records()).toStrictEqual([want]);
  });

  // The form was opened before another tab finished the history.
  test("keeps the status and its day when the user did not change it", async () => {
    await seed(full);
    const got = await guest.updateProfile(id(1), changes);
    expect(got).toMatchObject({ historyStatus: "finished", historyStatusAt: "2025-01-01" });
  });

  test("keeps the day when the chosen status is the stored one", async () => {
    await seed(full);
    const got = await guest.updateProfile(id(1), { ...changes, historyStatus: "finished" });
    expect(got).toMatchObject({ historyStatus: "finished", historyStatusAt: "2025-01-01" });
  });

  test("takes today's day in Vietnam when the status changes", async () => {
    await seed(full);
    const got = await guest.updateProfile(id(1), { ...changes, historyStatus: "notVaccinated" });
    expect(got).toMatchObject({ historyStatus: "notVaccinated", historyStatusAt: "2026-03-01" });
  });

  test("does not bring back a deleted profile", async () => {
    await guest.createProfile(id(1), family);
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(guest.updateProfile(id(1), changes)).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

describe("deleting", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
    await guest.createProfile(id(2), me);
  });

  test("one profile leaves the others", async () => {
    await guest.deleteProfile(id(2));
    expect(await records()).toStrictEqual([storedFamily]);
    // Another tab may have been first.
    await guest.deleteProfile(id(2));
  });

  test("one profile keeps the accepted disclaimer", async () => {
    await guest.acceptDisclaimer();
    await guest.deleteProfile(id(2));
    expect(await guest.hasAcceptedDisclaimer()).toBe(true);
  });

  test("all leaves nothing, so the next person ticks again", async () => {
    await guest.acceptDisclaimer();
    await guest.deleteAll();
    expect(await records()).toStrictEqual([]);
    expect(await meta()).toStrictEqual([[], []]);
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
  });

  test("all deletes the profiles and the acceptance, or neither", async () => {
    await guest.acceptDisclaimer();
    // The second store fails after the first was emptied.
    failCommit("clear", 2);
    await expect(guest.deleteAll()).rejects.toMatchObject(failure("storage"));
    expect(await records()).toHaveLength(2);
    expect(await guest.hasAcceptedDisclaimer()).toBe(true);
  });
});

test("a new ID is a UUIDv7, later than the one before it", () => {
  const ids = [guest.newID(), guest.newID(), guest.newID()];
  for (const made of ids) {
    expect(made).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  }
  expect(new Set(ids).size).toBe(3);
  expect(ids.toSorted()).toStrictEqual(ids);
});

const entered: DoseInput = {
  diseases: ["pertussis", "measles", "pertussis"],
  date: { precision: "day", value: "2025-03-05" },
  // Diphtheria was unticked after its number was typed.
  doseNumbers: { measles: 2, diphtheria: 1 },
  freeProduct: " 6in1\u0000 ",
  place: " VNVC ",
  lot: "A\u00001",
  note: "\n Sốt nhẹ ",
};

/** What `entered` stores as dose 7. */
const storedDose: GuestDose = {
  id: id(7),
  diseases: ["measles", "pertussis"],
  date: { precision: "day", value: "2025-03-05" },
  doseNumbers: { measles: 2 },
  freeProduct: "6in1",
  place: "VNVC",
  lot: "A1",
  note: "Sốt nhẹ",
};

/** The least a form can give. */
const bare: DoseInput = { diseases: ["measles"], date: { precision: "unknown" } };

const dosesOf = async (profileId: string) => (await guest.getProfile(profileId)).doses;

describe("adding a dose", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
  });

  test("stores a whole Dose in its profile", async () => {
    expect(await guest.createDose(id(1), id(7), entered)).toStrictEqual(storedDose);
    expect(await records()).toStrictEqual([{ ...storedFamily, doses: [storedDose] }]);
  });

  test("leaves blank members out, and none is null", async () => {
    // What a form could send for boxes left empty.
    const blank: DoseInput = {
      diseases: ["measles"],
      date: { precision: "unknown", value: "" },
      doseNumbers: {},
      freeProduct: " ",
      place: "",
      lot: "\u0000",
      note: "\n",
    };
    await guest.createDose(id(1), id(7), blank);
    expect(await dosesOf(id(1))).toStrictEqual([{ id: id(7), ...bare }]);
  });

  test("stores no dose number when only other diseases have one", async () => {
    await guest.createDose(id(1), id(7), { ...bare, doseNumbers: { diphtheria: 1 } });
    expect(await dosesOf(id(1))).toStrictEqual([{ id: id(7), ...bare }]);
  });

  test("stores no member the contract does not have", async () => {
    const extra = { ...bare, id: id(3), product: "hexaxim", addedLater: true };
    await guest.createDose(id(1), id(7), extra);
    expect(await dosesOf(id(1))).toStrictEqual([{ id: id(7), ...bare }]);
  });

  // The form opened first is saved last.
  test("keeps the doses in the order of their IDs", async () => {
    await guest.createDose(id(1), id(8), bare);
    await guest.createDose(id(1), id(7), bare);
    await guest.createDose(id(1), id(9), bare);
    expect((await dosesOf(id(1))).map((dose) => dose.id)).toStrictEqual([id(7), id(8), id(9)]);
  });

  test("with the same ID again counts as saved and changes nothing", async () => {
    await guest.createDose(id(1), id(7), entered);
    expect(await guest.createDose(id(1), id(7), bare)).toStrictEqual(storedDose);
    expect(await dosesOf(id(1))).toStrictEqual([storedDose]);
  });

  test("twice at once, with one ID, stores one dose", async () => {
    await Promise.all([
      guest.createDose(id(1), id(7), entered),
      guest.createDose(id(1), id(7), entered),
    ]);
    expect(await dosesOf(id(1))).toStrictEqual([storedDose]);
  });

  test("by two connections at once keeps both", async () => {
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([
      guest.createDose(id(1), id(8), bare),
      other.createDose(id(1), id(7), entered),
    ]);
    expect(await dosesOf(id(1))).toStrictEqual([storedDose, { id: id(8), ...bare }]);
  });

  test("to a profile that another tab deleted does not bring it back", async () => {
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(guest.createDose(id(1), id(7), bare)).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

describe("reading a dose", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
    await guest.createDose(id(1), id(7), entered);
  });

  test("gets it, also in a page opened later", async () => {
    const later = await openPage();
    expect(await later.getDose(id(1), id(7))).toStrictEqual(storedDose);
  });

  test("says whether the profile or the dose is gone", async () => {
    await expect(guest.getDose(id(2), id(7))).rejects.toMatchObject(failure("notFound"));
    await expect(guest.getDose(id(1), id(8))).rejects.toMatchObject(failure("doseNotFound"));
  });
});

describe("editing a dose", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
    await guest.createDose(id(1), id(7), entered);
    await guest.createDose(id(1), id(8), bare);
  });

  test("replaces what the form has, of that dose only", async () => {
    const changed: GuestDose = { id: id(7), ...bare, diseases: ["hpv"] };
    expect(await guest.updateDose(id(1), id(7), { ...bare, diseases: ["hpv"] })).toStrictEqual(
      changed,
    );
    expect(await records()).toStrictEqual([
      { ...storedFamily, doses: [changed, { id: id(8), ...bare }] },
    ]);
  });

  // A later ticket or a data file can bring a product.
  const withProduct: GuestDose = { id: id(7), ...bare, product: "hexaxim" };

  test("keeps the product, which the form does not show", async () => {
    await seed({ ...storedFamily, doses: [withProduct] });
    const got = await guest.updateDose(id(1), id(7), { ...bare, freeProduct: " ", note: "n" });
    expect(got).toStrictEqual({ ...withProduct, note: "n" });
    expect(await dosesOf(id(1))).toStrictEqual([got]);
  });

  test("drops the product for a typed vaccine name, as a dose has one of the two", async () => {
    await seed({ ...storedFamily, doses: [withProduct] });
    const got = await guest.updateDose(id(1), id(7), { ...bare, freeProduct: "Khác" });
    expect(got).toStrictEqual({ id: id(7), ...bare, freeProduct: "Khác" });
    expect(await dosesOf(id(1))).toStrictEqual([got]);
  });

  test("writes the doses in the order of their IDs", async () => {
    const [seven, eight] = [
      { id: id(7), ...bare },
      { id: id(8), ...bare },
    ];
    await seed({ ...storedFamily, doses: [eight, seven] });
    await guest.updateDose(id(1), id(7), bare);
    expect(await dosesOf(id(1))).toStrictEqual([seven, eight]);
  });

  test("by two connections at once keeps both changes", async () => {
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([
      guest.updateDose(id(1), id(7), { ...bare, note: "one" }),
      other.updateDose(id(1), id(8), { ...bare, note: "two" }),
    ]);
    expect((await dosesOf(id(1))).map((dose) => dose.note)).toStrictEqual(["one", "two"]);
  });

  test("that another tab deleted does not bring it back", async () => {
    const other = await openPage();
    await other.deleteDose(id(1), id(7));
    await expect(guest.updateDose(id(1), id(7), bare)).rejects.toMatchObject(
      failure("doseNotFound"),
    );
    expect(await dosesOf(id(1))).toStrictEqual([{ id: id(8), ...bare }]);
  });

  test("of a profile that another tab deleted does not bring it back", async () => {
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(guest.updateDose(id(1), id(7), bare)).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

describe("deleting a dose", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
    await guest.createDose(id(1), id(7), entered);
    await guest.createDose(id(1), id(8), bare);
  });

  test("leaves the others and the profile", async () => {
    await guest.deleteDose(id(1), id(8));
    expect(await records()).toStrictEqual([{ ...storedFamily, doses: [storedDose] }]);
    // Another tab may have been first.
    await guest.deleteDose(id(1), id(8));
    expect(await dosesOf(id(1))).toStrictEqual([storedDose]);
  });

  test("of a deleted profile is no error, and does not bring it back", async () => {
    await guest.deleteProfile(id(1));
    await guest.deleteDose(id(1), id(7));
    expect(await records()).toStrictEqual([]);
  });
});

test("updating a profile keeps the doses, also one that the new birth date is after", async () => {
  await guest.createProfile(id(1), family);
  const other = await openPage();
  await Promise.all([guest.listProfiles(), other.listProfiles()]);
  const birth = { precision: "day", value: "2026-01-01" } as const;
  await Promise.all([
    other.createDose(id(1), id(7), entered),
    guest.updateProfile(id(1), { ...family, birth }),
  ]);
  expect(await records()).toStrictEqual([{ ...storedFamily, birth, doses: [storedDose] }]);
  // Saving that dose again is what the form's check refuses.
  const typed = { day: "5", month: "3", year: "2025" };
  expect(guest.checkDoseDate("day", typed, birth)).toStrictEqual({ error: "DATE_BEFORE_BIRTH" });
});

describe("finishing the history", () => {
  const stored: GuestProfile = { ...full, historyStatus: "notFinished" };

  test("sets the status and today's day in Vietnam, and keeps the rest", async () => {
    await seed(stored);
    const want: GuestProfile = {
      ...stored,
      historyStatus: "finished",
      historyStatusAt: "2026-03-01",
    };
    expect(await guest.finishHistory(id(1))).toStrictEqual(want);
    expect(await records()).toStrictEqual([want]);
  });

  test.each(["finished", "forgotChildhood", "notVaccinated"] as const)(
    "changes nothing when the status is %s",
    async (historyStatus) => {
      const other: GuestProfile = { ...full, historyStatus };
      await seed(other);
      expect(await guest.finishHistory(id(1))).toStrictEqual(other);
      expect(await records()).toStrictEqual([other]);
    },
  );

  test("can be undone by the edit form", async () => {
    await seed(stored);
    await guest.finishHistory(id(1));
    const got = await guest.updateProfile(id(1), { ...family, historyStatus: "notFinished" });
    expect(got).toMatchObject({ historyStatus: "notFinished", historyStatusAt: "2026-03-01" });
  });

  test("by two connections, one of which adds a dose, keeps both", async () => {
    await seed(stored);
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([other.createDose(id(1), id(7), bare), guest.finishHistory(id(1))]);
    const got = await guest.getProfile(id(1));
    expect(got.historyStatus).toBe("finished");
    expect(got.doses.map((dose) => dose.id)).toStrictEqual([id(7), id(9)]);
  });

  test("does not bring back a deleted profile", async () => {
    await expect(guest.finishHistory(id(1))).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

/** A date as typed, from its stored form. */
function typedDay(value: string) {
  const [year = "", month = "", day = ""] = value.split("-");
  return { day, month, year };
}

const pregnant = (dueDate: string) => ({ status: "pregnant", dueDate: typedDay(dueDate) }) as const;
const planning = { status: "planning" } as const;

/** Saves a status of the first profile. */
const save = (status: Parameters<Guest["savePregnancy"]>[1]) => guest.savePregnancy(id(1), status);
const withStatus = (pregnancy: GuestProfile["pregnancy"]): GuestProfile => ({
  ...storedFamily,
  pregnancy,
});

// Today is 1 March 2026 in Vietnam, and still 28 February on the device.
describe("saving a pregnancy status", () => {
  const dueAhead: GuestProfile["pregnancy"] = {
    status: "pregnant",
    dueDate: "2026-09-01",
    setAt: "2025-12-01",
  };

  beforeEach(async () => {
    await guest.createProfile(id(1), family);
  });

  test("stores pregnant with its due date and today in Vietnam", async () => {
    const want = withStatus({ status: "pregnant", dueDate: "2026-09-01", setAt: "2026-03-01" });
    expect(await save(pregnant("2026-9-1"))).toStrictEqual({ profile: want });
    expect(await records()).toStrictEqual([want]);
  });

  test("stores planning without a due date", async () => {
    // What a form could send for boxes that are not shown.
    const sent = { ...planning, dueDate: typedDay("2026-09-01") };
    const want = withStatus({ status: "planning", setAt: "2026-03-01" });
    expect(await save(sent)).toStrictEqual({ profile: want });
    expect(await records()).toStrictEqual([want]);
  });

  test.each([
    ["ahead", "2026-09-01"],
    ["today", "2026-03-01"],
  ])("keeps setAt when the stored pregnant due date is %s", async (_, dueDate) => {
    await seed(withStatus({ status: "pregnant", dueDate, setAt: "2025-12-01" }));
    await save(pregnant("2026-10-15"));
    expect(await records()).toStrictEqual([
      withStatus({ status: "pregnant", dueDate: "2026-10-15", setAt: "2025-12-01" }),
    ]);
  });

  test.each([
    ["no status", undefined],
    ["planning", { status: "planning", setAt: "2025-12-01" }],
    [
      "a pregnant status whose due date has passed",
      { status: "pregnant", dueDate: "2026-02-28", setAt: "2025-12-01" },
    ],
  ] as const)("takes a new setAt for pregnant after %s", async (_, stored) => {
    await seed(stored ? withStatus(stored) : storedFamily);
    await save(pregnant("2026-10-15"));
    expect(await records()).toStrictEqual([
      withStatus({ status: "pregnant", dueDate: "2026-10-15", setAt: "2026-03-01" }),
    ]);
  });

  test.each([
    ["planning", { status: "planning", setAt: "2025-12-01" }],
    ["pregnant", dueAhead],
  ] as const)("takes a new setAt for planning after %s", async (_, stored) => {
    await seed(withStatus(stored));
    await save(planning);
    expect(await records()).toStrictEqual([
      withStatus({ status: "planning", setAt: "2026-03-01" }),
    ]);
  });

  test("twice, as a double tap does, is as once", async () => {
    await seed(withStatus(dueAhead));
    const want = withStatus({ ...dueAhead, dueDate: "2026-10-15" });
    await Promise.all([save(pregnant("2026-10-15")), save(pregnant("2026-10-15"))]);
    expect(await records()).toStrictEqual([want]);
  });

  test.each([
    ["an empty date", "", "INCOMPLETE"],
    ["31 September", "2026-09-31", "INVALID_DATE"],
    ["today", "2026-03-01", "OUT_OF_RANGE"],
    ["a day more than 10 months ahead", "2027-01-02", "OUT_OF_RANGE"],
  ])("writes nothing for %s", async (_, dueDate, error) => {
    await seed(withStatus(dueAhead));
    expect(await save(pregnant(dueDate))).toStrictEqual({ error });
    expect(await records()).toStrictEqual([withStatus(dueAhead)]);
  });

  test("takes setAt from the status that another tab saved in the meantime", async () => {
    await seed(withStatus(dueAhead));
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([save(planning), other.savePregnancy(id(1), pregnant("2026-10-15"))]);
    expect(await records()).toStrictEqual([
      withStatus({ status: "pregnant", dueDate: "2026-10-15", setAt: "2026-03-01" }),
    ]);
  });

  test("of a profile that another tab deleted does not bring it back", async () => {
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(save(planning)).rejects.toMatchObject(failure("notFound"));
    await expect(save(pregnant("2026-09-01"))).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });

  test("keeps the rest of the record", async () => {
    await seed(full);
    await save(planning);
    expect(await records()).toStrictEqual([
      { ...full, pregnancy: { status: "planning", setAt: "2026-03-01" } },
    ]);
  });

  test("by two connections, one of which adds a dose, keeps both", async () => {
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([other.createDose(id(1), id(7), entered), save(planning)]);
    expect(await records()).toStrictEqual([
      { ...withStatus({ status: "planning", setAt: "2026-03-01" }), doses: [storedDose] },
    ]);
  });
});

describe("removing a pregnancy status", () => {
  test("removes the member and keeps the rest of the record", async () => {
    await seed(full);
    const { pregnancy: _, ...want } = full;
    expect(await guest.removePregnancy(id(1))).toStrictEqual(want);
    expect(await records()).toStrictEqual([want]);
  });

  test("changes nothing when there is none", async () => {
    await guest.createProfile(id(1), family);
    expect(await guest.removePregnancy(id(1))).toStrictEqual(storedFamily);
    expect(await records()).toStrictEqual([storedFamily]);
  });

  // The new one does not take the day of the removed one.
  test("leaves a new setAt for the next save", async () => {
    await seed({
      ...storedFamily,
      pregnancy: { status: "pregnant", dueDate: "2026-09-01", setAt: "2025-12-01" },
    });
    await guest.removePregnancy(id(1));
    await guest.savePregnancy(id(1), pregnant("2026-09-01"));
    expect((await guest.getProfile(id(1))).pregnancy?.setAt).toBe("2026-03-01");
  });

  test("of a profile that another tab deleted does not bring it back", async () => {
    await guest.createProfile(id(1), family);
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(guest.removePregnancy(id(1))).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

test("the profile form, the doses and the history button keep the pregnancy status", async () => {
  const pregnancy = { status: "pregnant", dueDate: "2026-09-01", setAt: "2025-12-01" } as const;
  await seed({ ...storedFamily, pregnancy });
  const writes = [
    () => guest.updateProfile(id(1), { ...family, nickname: "Na", sex: "male" }),
    () => guest.createDose(id(1), id(7), entered),
    () => guest.updateDose(id(1), id(7), bare),
    () => guest.deleteDose(id(1), id(7)),
    () => guest.finishHistory(id(1)),
  ];
  for (const write of writes) {
    // oxlint-disable-next-line no-await-in-loop -- one after the other
    await write();
    // oxlint-disable-next-line no-await-in-loop -- read after its write
    expect((await guest.getProfile(id(1))).pregnancy).toStrictEqual(pregnancy);
  }
});

const tomorrow = typedDay("2026-03-02");
const postponed = (until: string) => ({ kind: "postponedUntil", until: typedDay(until) }) as const;
const record = (input: Parameters<Guest["saveDeclaration"]>[2], disease = "measles") =>
  guest.saveDeclaration(id(1), disease, input);
const withRecords = (declarations: GuestProfile["declarations"]): GuestProfile => ({
  ...storedFamily,
  declarations,
});
const declarationsOf = async () => (await guest.getProfile(id(1))).declarations;

describe("saving a record of a disease", () => {
  beforeEach(async () => {
    await guest.createProfile(id(1), family);
  });

  test.each([
    "unknown",
    "confirmedNotVaccinated",
    "immune",
    "doctorAdvisedAgainst",
    "declined",
  ] as const)("stores %s with today in Vietnam and no until", async (kind) => {
    const want = { disease: "measles", kind, createdAt: "2026-03-01" };
    expect(await record({ kind })).toStrictEqual({ declaration: want });
    expect(await records()).toStrictEqual([withRecords([want])]);
  });

  test("stores a postponement with its date", async () => {
    const want = {
      disease: "measles",
      kind: "postponedUntil",
      createdAt: "2026-03-01",
      until: "2026-03-02",
    } as const;
    expect(await record({ kind: "postponedUntil", until: tomorrow })).toStrictEqual({
      declaration: want,
    });
    expect(await records()).toStrictEqual([withRecords([want])]);
  });

  test("takes the last day that the engine takes", async () => {
    await record(postponed("2199-12-31"));
    expect((await declarationsOf())[0]?.until).toBe("2199-12-31");
  });

  test.each([
    ["an empty date", "", "INCOMPLETE"],
    ["a date without its day", "2026-04", "INCOMPLETE"],
    ["31 April", "2026-04-31", "INVALID_DATE"],
    ["today in Vietnam", "2026-03-01", "OUT_OF_RANGE"],
    ["2200", "2200-01-01", "OUT_OF_RANGE"],
  ])("writes nothing for a postponement to %s", async (_, until, error) => {
    const stored = withRecords([{ disease: "measles", kind: "declined", createdAt: "2025-01-01" }]);
    await seed(stored);
    expect(await record(postponed(until))).toStrictEqual({ error });
    expect(await records()).toStrictEqual([stored]);
  });

  test("keeps the day of the same kind", async () => {
    await seed(withRecords([{ disease: "measles", kind: "declined", createdAt: "2025-01-01" }]));
    await record({ kind: "declined" });
    expect(await declarationsOf()).toStrictEqual([
      { disease: "measles", kind: "declined", createdAt: "2025-01-01" },
    ]);
  });

  test("keeps the day when only the date of a postponement changes", async () => {
    await seed(
      withRecords([
        {
          disease: "measles",
          kind: "postponedUntil",
          createdAt: "2025-01-01",
          until: "2026-01-01",
        },
      ]),
    );
    await record(postponed("2026-09-01"));
    expect(await declarationsOf()).toStrictEqual([
      { disease: "measles", kind: "postponedUntil", createdAt: "2025-01-01", until: "2026-09-01" },
    ]);
  });

  test("takes today for another kind, and drops the date of a postponement", async () => {
    await seed(
      withRecords([
        {
          disease: "measles",
          kind: "postponedUntil",
          createdAt: "2025-01-01",
          until: "2026-09-01",
        },
      ]),
    );
    await record({ kind: "declined" });
    expect(await declarationsOf()).toStrictEqual([
      { disease: "measles", kind: "declined", createdAt: "2026-03-01" },
    ]);
  });

  test("keeps the records in the order of the disease IDs", async () => {
    for (const disease of ["pertussis", "hib", "measles", "hepatitis-b", "hpv", "hib"]) {
      // oxlint-disable-next-line no-await-in-loop -- one after the other
      await record({ kind: "immune" }, disease);
    }
    expect((await declarationsOf()).map((other) => other.disease)).toStrictEqual([
      "hepatitis-b",
      "hib",
      "hpv",
      "measles",
      "pertussis",
    ]);
  });

  test("changes only the record of its disease", async () => {
    const other = { disease: "hpv", kind: "declined", createdAt: "2025-01-01" } as const;
    await seed({ ...full, declarations: [other, ...full.declarations] });
    await record({ kind: "declined" });
    expect(await records()).toStrictEqual([
      {
        ...full,
        declarations: [other, { disease: "measles", kind: "declined", createdAt: "2026-03-01" }],
      },
    ]);
  });

  test("by two connections keeps both diseases", async () => {
    const other = await openPage();
    await Promise.all([guest.listProfiles(), other.listProfiles()]);
    await Promise.all([
      other.saveDeclaration(id(1), "pertussis", { kind: "immune" }),
      record({ kind: "declined" }),
    ]);
    expect(await declarationsOf()).toStrictEqual([
      { disease: "measles", kind: "declined", createdAt: "2026-03-01" },
      { disease: "pertussis", kind: "immune", createdAt: "2026-03-01" },
    ]);
  });

  test("twice, as a double tap does, is as once", async () => {
    await Promise.all([record({ kind: "unknown" }), record({ kind: "unknown" })]);
    expect(await declarationsOf()).toStrictEqual([
      { disease: "measles", kind: "unknown", createdAt: "2026-03-01" },
    ]);
  });

  test.each(["unknown", "confirmedNotVaccinated"] as const)(
    "refuses a new %s beside a dose that another tab added, and writes nothing",
    async (kind) => {
      const other = await openPage();
      await other.createDose(id(1), id(7), entered);
      const before = await records();
      await expect(record({ kind })).rejects.toMatchObject(failure("diseaseHasDose"));
      expect(await records()).toStrictEqual(before);
    },
  );

  test.each(["unknown", "confirmedNotVaccinated"] as const)(
    "refuses %s in place of another record beside a dose",
    async (kind) => {
      await seed(full);
      await expect(record({ kind })).rejects.toMatchObject(failure("diseaseHasDose"));
      expect(await records()).toStrictEqual([full]);
    },
  );

  test("refuses a history record beside a dose of a combined vaccine", async () => {
    const combined = { ...full, doses: [{ ...full.doses[0]!, diseases: ["hib", "measles"] }] };
    await seed({ ...combined, declarations: [] });
    await expect(record({ kind: "unknown" })).rejects.toMatchObject(failure("diseaseHasDose"));
  });

  test.each(["unknown", "confirmedNotVaccinated"] as const)(
    "saves a stored %s again beside a dose",
    async (kind) => {
      const stored: GuestProfile = {
        ...full,
        declarations: [{ disease: "measles", kind, createdAt: "2025-01-01" }],
      };
      await seed(stored);
      await record({ kind });
      expect(await records()).toStrictEqual([stored]);
    },
  );

  test.each(["immune", "doctorAdvisedAgainst", "declined"] as const)(
    "stores %s beside a dose",
    async (kind) => {
      await guest.createDose(id(1), id(7), entered);
      await record({ kind });
      expect((await declarationsOf())[0]?.kind).toBe(kind);
    },
  );

  test("stores a history record beside a dose of another disease", async () => {
    await guest.createDose(id(1), id(7), entered);
    await record({ kind: "unknown" }, "hpv");
    expect((await declarationsOf())[0]?.kind).toBe("unknown");
  });

  test("of a profile that another tab deleted does not bring it back", async () => {
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(record({ kind: "immune" })).rejects.toMatchObject(failure("notFound"));
    expect(await records()).toStrictEqual([]);
  });
});

describe("deleting a record of a disease", () => {
  const hpv = { disease: "hpv", kind: "declined", createdAt: "2025-01-01" } as const;

  test("removes that one, and keeps the rest of the record", async () => {
    await seed({ ...full, declarations: [hpv, ...full.declarations] });
    await guest.deleteDeclaration(id(1), "measles");
    expect(await records()).toStrictEqual([{ ...full, declarations: [hpv] }]);
  });

  test("leaves an empty list after the last one", async () => {
    await seed(full);
    await guest.deleteDeclaration(id(1), "measles");
    expect(await records()).toStrictEqual([{ ...full, declarations: [] }]);
  });

  test("that is gone is no error, and writes nothing", async () => {
    await seed(full);
    const put = vi.spyOn(IDBObjectStore.prototype, "put");
    await guest.deleteDeclaration(id(1), "hpv");
    expect(put).not.toHaveBeenCalled();
    expect(await records()).toStrictEqual([full]);
  });

  test("of a profile that another tab deleted does not bring it back", async () => {
    await seed(full);
    const other = await openPage();
    await other.deleteProfile(id(1));
    await expect(guest.deleteDeclaration(id(1), "measles")).rejects.toMatchObject(
      failure("notFound"),
    );
    expect(await records()).toStrictEqual([]);
  });
});

test("the profile form, the doses, the history button and the pregnancy keep the records", async () => {
  await seed(full);
  const writes = [
    () => guest.updateProfile(id(1), { ...family, historyStatus: "notFinished" }),
    () => guest.createDose(id(1), id(7), entered),
    () => guest.updateDose(id(1), id(7), bare),
    () => guest.deleteDose(id(1), id(7)),
    () => guest.finishHistory(id(1)),
    () => guest.savePregnancy(id(1), pregnant("2026-09-01")),
    () => guest.removePregnancy(id(1)),
  ];
  for (const write of writes) {
    // oxlint-disable-next-line no-await-in-loop -- one after the other
    await write();
    // oxlint-disable-next-line no-await-in-loop -- read after its write
    expect(await declarationsOf()).toStrictEqual(full.declarations);
  }
});

/**
 * The nth next request of this kind succeeds, and its transaction then does not
 * commit, as when the disk is full.
 */
function failCommit(method: "add" | "put" | "delete" | "clear", nth = 1) {
  const prototype = IDBObjectStore.prototype;
  const real = Reflect.get(prototype, method);
  let left = nth;
  Reflect.set(prototype, method, function (this: IDBObjectStore, ...args: unknown[]) {
    left -= 1;
    if (left > 0) return Reflect.apply(real, this, args);
    Reflect.set(prototype, method, real);
    const request: EventTarget = Reflect.apply(real, this, args);
    request.addEventListener("success", () => this.transaction.abort());
    return request;
  });
}

describe("when storage fails", () => {
  test.each([
    ["create", "add", () => guest.createProfile(id(2), me)],
    ["update", "put", () => guest.updateProfile(id(1), { ...family, nickname: "Na" })],
    ["delete", "delete", () => guest.deleteProfile(id(1))],
    ["delete all", "clear", () => guest.deleteAll()],
  ] as const)("a %s that does not commit is not done", async (_, method, write) => {
    await guest.createProfile(id(1), family);
    failCommit(method);
    await expect(write()).rejects.toMatchObject(failure("storage"));
    expect(await records()).toStrictEqual([storedFamily]);
    await write();
  });

  test.each([
    ["new dose", () => guest.createDose(id(1), id(8), bare)],
    ["changed dose", () => guest.updateDose(id(1), id(7), bare)],
    ["deleted dose", () => guest.deleteDose(id(1), id(7))],
    ["finished history", () => guest.finishHistory(id(1))],
  ])("a %s that does not commit is not done", async (_, write) => {
    await guest.createProfile(id(1), family);
    await guest.createDose(id(1), id(7), entered);
    const before = await records();
    failCommit("put");
    await expect(write()).rejects.toMatchObject(failure("storage"));
    expect(await records()).toStrictEqual(before);
    await write();
    expect(await records()).not.toStrictEqual(before);
  });

  test.each([
    ["saved pregnancy status", () => guest.savePregnancy(id(1), planning)],
    ["removed pregnancy status", () => guest.removePregnancy(id(1))],
  ])("a %s that does not commit is not done", async (_, write) => {
    await seed(full);
    failCommit("put");
    await expect(write()).rejects.toMatchObject(failure("storage"));
    expect(await records()).toStrictEqual([full]);
    await write();
    expect(await records()).not.toStrictEqual([full]);
  });

  test.each([
    ["saved record", () => guest.saveDeclaration(id(1), "measles", { kind: "declined" })],
    ["deleted record", () => guest.deleteDeclaration(id(1), "measles")],
  ])("a %s that does not commit is not done", async (_, write) => {
    await seed(full);
    failCommit("put");
    await expect(write()).rejects.toMatchObject(failure("storage"));
    expect(await records()).toStrictEqual([full]);
    await write();
    expect(await records()).not.toStrictEqual([full]);
  });

  test("a failed read says so", async () => {
    vi.spyOn(IDBObjectStore.prototype, "getAll").mockImplementationOnce(() => {
      throw new DOMException("broken", "UnknownError");
    });
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("storage"));
    expect(await guest.listProfiles()).toStrictEqual([]);
  });

  test("a failed open is forgotten", async () => {
    vi.spyOn(factory, "open").mockImplementationOnce(() => {
      throw new DOMException("no storage", "UnknownError");
    });
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("storage"));
    expect(await guest.listProfiles()).toStrictEqual([]);
  });

  test("a connection that the browser closed is forgotten", async () => {
    const connection = captureConnection();
    await guest.createProfile(id(1), family);
    // Its type asks for the class, and it takes a database.
    Reflect.apply(forceCloseDatabase, undefined, [connection()]);
    await nextTask();
    expect(await guest.listProfiles()).toStrictEqual([storedFamily]);
  });

  // As above, but with no close event.
  test("a connection that stops working is forgotten", async () => {
    const connection = captureConnection();
    await guest.createProfile(id(1), family);
    connection().close();
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("storage"));
    expect(await guest.listProfiles()).toStrictEqual([storedFamily]);
  });
});

describe("the disclaimer", () => {
  test("is accepted once stored, also for a new page", async () => {
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
    await guest.acceptDisclaimer();
    expect(await meta()).toStrictEqual([["disclaimerVersionAccepted"], ["1"]]);
    guest = await openPage();
    expect(await guest.hasAcceptedDisclaimer()).toBe(true);
  });

  test("of an older version is not accepted, until this one is", async () => {
    await guest.listProfiles();
    const db = await openDB("vaxbook");
    await db.put("meta", "0", "disclaimerVersionAccepted");
    db.close();
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
    await guest.acceptDisclaimer();
    expect(await guest.hasAcceptedDisclaimer()).toBe(true);
  });

  test("that could not be stored is not accepted", async () => {
    failCommit("put");
    await expect(guest.acceptDisclaimer()).rejects.toMatchObject(failure("storage"));
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
  });
});

/** Layout version 1 as the first release made it. The connection ignores a newer layout. */
const openVersion1 = () =>
  openDB("vaxbook", 1, {
    upgrade: (db) => void db.createObjectStore("profiles", { keyPath: "id" }),
  });

/** How a call ended after this long, or "waiting". */
async function after(milliseconds: number, call: Promise<unknown>) {
  const result = call.then(
    (value) => value,
    (error: unknown) => error,
  );
  await tasks();
  await vi.advanceTimersByTimeAsync(milliseconds);
  await tasks();
  return Promise.race([result, Promise.resolve("waiting")]);
}

describe("a store of version 1", () => {
  test("keeps every profile unchanged in version 2", async () => {
    const stored: GuestProfile[] = [
      { ...full, pregnancy: { status: "pregnant", dueDate: "2026-06-01", setAt: "2026-01-02" } },
      { ...storedFamily, id: id(2) },
    ];
    const old = await openVersion1();
    for (const profile of stored) {
      // oxlint-disable-next-line no-await-in-loop -- one after the other
      await old.put("profiles", profile);
    }
    old.close();
    expect(await guest.listProfiles()).toStrictEqual(stored);
    expect(await records()).toStrictEqual(stored);
    expect(await meta()).toStrictEqual([[], []]);
    expect(await guest.hasAcceptedDisclaimer()).toBe(false);
  });

  describe("that an older tab holds", () => {
    let old: Awaited<ReturnType<typeof openVersion1>>;
    beforeEach(async () => {
      old = await openVersion1();
      await old.put("profiles", storedFamily);
      vi.useFakeTimers({ toFake: ["Date", "setTimeout"], now: new Date("2026-02-28T18:00:00Z") });
    });
    afterEach(() => old.close());

    test("fails instead of waiting, and works once that tab is closed", async () => {
      const open = vi.spyOn(factory, "open");
      const stopped = guest.createProfile(id(2), me);
      expect(await after(1000, stopped)).toMatchObject(failure("blocked"));
      // Trying again changes nothing while the tab is there.
      expect(await after(1000, guest.listProfiles())).toMatchObject(failure("blocked"));

      // Trying again right after the tab was closed, and before the upgrade.
      const again = guest.listProfiles();
      old.close();
      expect(await after(0, again)).toStrictEqual([storedFamily]);
      expect(open).toHaveBeenCalledTimes(1);
      // The refused write did not come after all.
      expect(await guest.listProfiles()).toStrictEqual([storedFamily]);
    });

    test("does not matter if that tab lets go in a moment", async () => {
      const call = guest.listProfiles();
      expect(await after(900, call)).toBe("waiting");
      old.close();
      expect(await after(0, call)).toStrictEqual([storedFamily]);
    });

    // The browser tells only the first waiting page that it is blocked.
    test("fails also in a second page that waits behind the first", async () => {
      const first = after(1000, guest.listProfiles());
      const other = await openPage();
      expect(await first).toMatchObject(failure("blocked"));
      const second = other.listProfiles();
      expect(await after(4999, second)).toBe("waiting");
      expect(await after(1001, second)).toMatchObject({ kind: "blocked" });
      old.close();
      expect(await after(0, other.listProfiles())).toStrictEqual([storedFamily]);
    });
  });
});

describe("when a newer layout is open", () => {
  test("closes its connection and asks for a reload from then on", async () => {
    await guest.createProfile(id(1), family);
    const blocked = vi.fn<() => void>();
    const newer = await openDB("vaxbook", 3, { blocked });
    expect(blocked).not.toHaveBeenCalled();
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("reload"));
    newer.close();
    await expect(guest.createProfile(id(2), me)).rejects.toMatchObject(failure("reload"));
    await expect(guest.deleteAll()).rejects.toMatchObject(failure("reload"));
  });

  test("asks for a reload also in a page opened after it", async () => {
    const newer = await openDB("vaxbook", 3);
    newer.close();
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("reload"));
  });
});
