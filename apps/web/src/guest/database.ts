import { type DBSchema, type IDBPDatabase, type IDBPObjectStore, openDB } from "idb";
import { GuestStoreError } from "./errors";
import type { GuestProfile } from "./profiles";

interface Schema extends DBSchema {
  profiles: { key: string; value: GuestProfile };
}

type Profiles<Mode extends IDBTransactionMode> = IDBPObjectStore<
  Schema,
  ["profiles"],
  "profiles",
  Mode
>;

let connection: Promise<IDBPDatabase<Schema>> | undefined;
// Set once a newer layout wants the database. This page is then too old for it.
let outdated = false;

function connect() {
  if (connection) return connection;
  const opening = openDB<Schema>("vaxbook", 1, {
    upgrade(db) {
      db.createObjectStore("profiles", { keyPath: "id" });
    },
    // The newer layout waits until this connection closes.
    blocking() {
      outdated = true;
      void opening.then((db) => db.close());
    },
    // The browser closed the connection.
    terminated() {
      if (connection === opening) connection = undefined;
    },
  });
  connection = opening;
  return opening;
}

/**
 * Runs one transaction on the profiles, and resolves once it has completed: only
 * then is a write done. `run` may await the store's requests and nothing else,
 * or the browser ends the transaction under it.
 */
export async function transaction<Mode extends IDBTransactionMode, T>(
  mode: Mode,
  run: (store: Profiles<Mode>) => Promise<T>,
): Promise<T> {
  if (outdated) throw new GuestStoreError("reload", "a newer layout is open");
  let current: Promise<IDBPDatabase<Schema>> | undefined;
  let db: IDBPDatabase<Schema> | undefined;
  try {
    current = connect();
    db = await current;
    const tx = db.transaction("profiles", mode);
    // A failed request rejects this too, before anything here awaits it.
    tx.done.catch(() => {});
    const result = await run(tx.store);
    await tx.done;
    return result;
  } catch (cause) {
    // A refusal by run, which says nothing about the connection.
    if (cause instanceof GuestStoreError) throw cause;
    // The browser can lose a connection without saying so, hence a new one for
    // the next call, whatever failed here.
    if (connection === current) connection = undefined;
    db?.close();
    const newer = outdated || (cause instanceof Error && cause.name === "VersionError");
    throw new GuestStoreError(newer ? "reload" : "storage", "the store failed", { cause });
  }
}
