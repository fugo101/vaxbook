/**
 * What to tell the user:
 *
 * - `storage`: the device could not read or write, so nothing changed.
 * - `reload`: a newer layout of the store is open, so this page is too old and
 *   has to be reloaded.
 * - `blocked`: another tab holds an older layout open, so nothing was read or
 *   written. It works again once that tab is closed.
 * - `notFound`: there is no such profile, or another tab has deleted it.
 * - `doseNotFound`: the profile has no such dose, or another tab has deleted it.
 * - `selfExists`: the device already has a "Me" profile (F03.2).
 */
export type GuestStoreErrorKind =
  | "storage"
  | "reload"
  | "blocked"
  | "notFound"
  | "doseNotFound"
  | "selfExists";

/** The only error of the store. */
export class GuestStoreError extends Error {
  override readonly name = "GuestStoreError";
  readonly kind: GuestStoreErrorKind;

  constructor(kind: GuestStoreErrorKind, message: string, options?: ErrorOptions) {
    super(message, options);
    this.kind = kind;
  }
}
