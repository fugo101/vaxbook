import { certainlyUnder10, type GuestProfile } from "../../guest";

/**
 * Whether a profile is asked about a pregnancy (spec F05.6). A stored status can
 * always be seen and cleared.
 */
export const offersPregnancy = ({ pregnancy, sex, birth }: GuestProfile, today?: string): boolean =>
  pregnancy !== undefined || (sex !== "male" && !certainlyUnder10(birth, today));
