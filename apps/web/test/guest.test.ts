import "fake-indexeddb/auto";
import { forceCloseDatabase, IDBFactory, IDBObjectStore } from "fake-indexeddb";
import { openDB } from "idb";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { GuestProfile, NewProfile } from "../src/guest";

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

describe("creating a profile", () => {
  test("stores a whole DataFileProfile in one store of version 1", async () => {
    expect(await guest.createProfile(id(1), family)).toStrictEqual(storedFamily);
    expect(await records()).toStrictEqual([storedFamily]);
    const db = await openDB("vaxbook");
    expect([db.version, [...db.objectStoreNames]]).toStrictEqual([1, ["profiles"]]);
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

  test("all leaves nothing", async () => {
    await guest.deleteAll();
    expect(await records()).toStrictEqual([]);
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

/**
 * The next request of this kind succeeds, and its transaction then does not
 * commit, as when the disk is full.
 */
function failCommit(method: "add" | "put" | "delete" | "clear") {
  const prototype = IDBObjectStore.prototype;
  const real = Reflect.get(prototype, method);
  Reflect.set(prototype, method, function (this: IDBObjectStore, ...args: unknown[]) {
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

describe("when a newer layout is open", () => {
  test("closes its connection and asks for a reload from then on", async () => {
    await guest.createProfile(id(1), family);
    const blocked = vi.fn<() => void>();
    const newer = await openDB("vaxbook", 2, { blocked });
    expect(blocked).not.toHaveBeenCalled();
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("reload"));
    newer.close();
    await expect(guest.createProfile(id(2), me)).rejects.toMatchObject(failure("reload"));
    await expect(guest.deleteAll()).rejects.toMatchObject(failure("reload"));
  });

  test("asks for a reload also in a page opened after it", async () => {
    const newer = await openDB("vaxbook", 2);
    newer.close();
    await expect(guest.listProfiles()).rejects.toMatchObject(failure("reload"));
  });
});
