/**
 * The advice for one profile, in the words of the user: what goes into the engine
 * and what its answer says (spec F05.13). Pure functions, which read neither the
 * clock nor the network.
 */
export { type AdviceGroup, type AdviceItem, groupAdvice } from "./groups";
export {
  informationOnlyAnnouncement,
  informationOnlyDiseases,
  informationOnlyLine,
  informationOnlyNotice,
  isInformationOnly,
} from "./information-only";
export { toInput } from "./input";
export { doseVaccineName, notInCatalog, vaccineNotInCatalog } from "./item";
export {
  acknowledgedKinds,
  type MissingChoice,
  type RecordChoices,
  recordChoices,
  recordNames,
  recordsNotInCatalog,
  recordText,
} from "./records";
export { newWarnings, nothingLeftToEnter } from "./saves";
