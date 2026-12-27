/**
 * The guest's data on this device (SAD §6.3). Only this module touches
 * IndexedDB. Every failure of its store is a `GuestStoreError`.
 */
export { type HistoryAnswer, type Question, saveAnswer } from "./answers";
export { makeDataFile } from "./data-file";
export {
  type BirthDate,
  certainlyUnder10,
  checkBirthDate,
  checkDoseDate,
  checkDueDate,
  type DateError,
  type DateParts,
  type DoseDate,
  type DoseDateError,
  type DueDateError,
} from "./date";
export {
  type DeclarationInput,
  type DeclarationKind,
  deleteDeclaration,
  type GuestDeclaration,
  saveDeclaration,
} from "./declarations";
export { acceptDisclaimer, disclaimer, hasAcceptedDisclaimer } from "./disclaimer";
export {
  createDose,
  deleteDose,
  type DoseInput,
  type DoseVaccine,
  getDose,
  updateDose,
} from "./doses";
export { GuestStoreError, type GuestStoreErrorKind } from "./errors";
export { type FileOwner, type OpenedDataFile, openDataFile } from "./open-data-file";
export { type PregnancyInput, removePregnancy, savePregnancy } from "./pregnancy";
export {
  cleanText,
  createProfile,
  deleteAll,
  deleteProfile,
  finishHistory,
  getProfile,
  type GuestDose,
  type GuestProfile,
  type Judge,
  type Judged,
  listProfiles,
  newID,
  type NewProfile,
  type ProfileChanges,
  updateProfile,
} from "./profiles";
