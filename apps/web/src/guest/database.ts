import { type DBSchema, type IDBPDatabase, type IDBPObjectStore, openDB } from "idb";
import { GuestStoreError } from "./errors";
import type { GuestProfile } from "./profiles";

interface Schema extends DBSchema {
  profiles: { key: string; value: GuestProfile };
  meta: { key: "disclaimerVersionAccepted"; value: string };
}

type Name = "profiles" | "meta";
export type Store<StoreName extends Name, Mode extends IDBTransactionMode> = IDBPObjectStore<
  Schema,
  Name[],
  StoreName,
  Mode
>;

interface Connection {
  opening: Promise<IDBPDatabase<Schema>>;
  /** Resolves once an older tab seems to hold the store. It means nothing after `opening`. */
  held: Promise<void>;
}

// The browser tells a page that it is blocked, but not one that waits behind
// another page's upgrade. That one gives up after this time.
const silentWait = 5000;
// What each call still waits then, as the older tab can be closing: "Thử lại"
// ("Try again") works right after the user has closed it.
const lastWait = 1000;

const pause = (milliseconds: number) =>
  new Promise<void>((resolve) => setTimeout(resolve, milliseconds));

let connection: Connection | undefined;
// Set once a newer layout wants the database. This page is then too old for it.
let outdated = false;

function connect(): Connection {
  if (connection) return connection;
  let hold: () => void;
  const held = new Promise<void>((resolve) => {
    hold = resolve;
    setTimeout(resolve, silentWait);
  });
  const opening = openDB<Schema>("vaxbook", 2, {
    // Step by step from the layout of the device, as guest data has no backup.
    upgrade(db, oldVersion) {
      if (oldVersion < 1) db.createObjectStore("profiles", { keyPath: "id" });
      if (oldVersion < 2) db.createObjectStore("meta");
    },
    blocked: () => hold(),
    // The newer layout waits until this connection closes.
    blocking() {
      outdated = true;
      void opening.then((db) => db.close());
    },
    // The browser closed the connection.
    terminated() {
      if (connection?.opening === opening) connection = undefined;
    },
  });
  connection = { opening, held };
  return connection;
}

/**
 * The open store, or the failure `blocked`. A request to open cannot be taken
 * back, so it stays, and the next call waits for the same one.
 */
const opened = ({ opening, held }: Connection) =>
  Promise.race([
    opening,
    held
      .then(() => pause(lastWait))
      .then(() => {
        throw new GuestStoreError("blocked", "an older tab holds the store");
      }),
  ]);

/**
 * Runs one transaction on both stores, and resolves once it has completed: only
 * then is a write done. `run` may await the stores' requests and nothing else,
 * or the browser ends the transaction under it.
 */
export async function transaction<Mode extends IDBTransactionMode, T>(
  mode: Mode,
  run: (profiles: Store<"profiles", Mode>, meta: Store<"meta", Mode>) => Promise<T>,
): Promise<T> {
  if (outdated) throw new GuestStoreError("reload", "a newer layout is open");
  let current: Connection | undefined;
  let db: IDBPDatabase<Schema> | undefined;
  try {
    current = connect();
    db = await opened(current);
    const tx = db.transaction(["profiles", "meta"], mode);
    // A failed request rejects this too, before anything here awaits it.
    tx.done.catch(() => {});
    const result = await run(tx.objectStore("profiles"), tx.objectStore("meta"));
    await tx.done;
    return result;
  } catch (cause) {
    // A refusal by run, or `blocked`: the connection stays as it is.
    if (cause instanceof GuestStoreError) throw cause;
    // The browser can lose a connection without saying so, hence a new one for
    // the next call, whatever failed here.
    if (connection === current) connection = undefined;
    db?.close();
    const newer = outdated || (cause instanceof Error && cause.name === "VersionError");
    throw new GuestStoreError(newer ? "reload" : "storage", "the store failed", { cause });
  }
}
