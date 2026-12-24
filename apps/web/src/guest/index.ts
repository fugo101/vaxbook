/**
 * The guest's data on this device (SAD §6.3). Only this module touches
 * IndexedDB. Every failure of its store is a `GuestStoreError`.
 */
export { type BirthDate, checkBirthDate, type DateError, type DateParts } from "./date";
export { GuestStoreError, type GuestStoreErrorKind } from "./errors";
export {
  cleanText,
  createProfile,
  deleteAll,
  deleteProfile,
  getProfile,
  type GuestProfile,
  listProfiles,
  newID,
  type NewProfile,
  type ProfileChanges,
  updateProfile,
} from "./profiles";
