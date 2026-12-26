import { v7 } from "uuid";
import type { components } from "../contracts/openapi.gen";
import { todayInVietnam } from "../today";
import { type Store, transaction } from "./database";
import { acceptedIn } from "./disclaimer";
import { GuestStoreError } from "./errors";

/** A stored dose record. The contract leaves the dose numbers untyped (SAD §8). */
export type GuestDose = Omit<components["schemas"]["Dose"], "doseNumbers"> & {
  doseNumbers?: Record<string, number>;
};

/** A stored profile with everything under it, as the data file has it (SAD §6.3). */
export type GuestProfile = Omit<components["schemas"]["DataFileProfile"], "doses"> & {
  doses: GuestDose[];
};

type Fields = Pick<GuestProfile, "nickname" | "birth" | "sex">;

/** What the form for a new profile gives. */
export type NewProfile = Fields & Pick<GuestProfile, "is_self" | "historyStatus">;

/** What the form for an existing profile gives. */
export type ProfileChanges = Fields & {
  /**
   * Only when the user changed it in this form, so that a form opened before
   * another tab changed the status cannot undo that.
   */
  historyStatus?: GuestProfile["historyStatus"];
};

/** Text as it is stored: without U+0000, which the API refuses, and trimmed. */
export const cleanText = (text: string) => text.replaceAll("\u0000", "").trim();

/** The members of a form as they are stored. A blank optional one is left out. */
const fields = ({ nickname, birth: { precision, value }, sex }: Fields): Fields => ({
  nickname: cleanText(nickname),
  birth: value ? { precision, value } : { precision },
  ...(sex ? { sex } : {}),
});

/** A UUIDv7. A form makes one when it opens, so that saving it twice stores one record. */
export const newID = (): string => v7();

/** Every profile, in the order of their IDs. */
export const listProfiles = (): Promise<GuestProfile[]> =>
  transaction("readonly", (store) => store.getAll());

/** The profile that a read gave, or the error that there is none. */
export function found(profile: GuestProfile | undefined): GuestProfile {
  if (!profile) throw new GuestStoreError("notFound", "no such profile");
  return profile;
}

export const getProfile = (id: string): Promise<GuestProfile> =>
  transaction("readonly", async (store) => found(await store.get(id)));

/**
 * Stores a new profile. If the ID is already stored, an earlier call saved it, so
 * this one changes nothing and gives the stored profile.
 */
export function createProfile(id: string, profile: NewProfile): Promise<GuestProfile> {
  const created: GuestProfile = {
    id,
    ...fields(profile),
    is_self: profile.is_self,
    historyStatus: profile.historyStatus,
    historyStatusAt: todayInVietnam(),
    doses: [],
    declarations: [],
  };
  return transaction("readwrite", async (store) => {
    // Read in the transaction that writes, so that two tabs cannot both add "Me".
    const all = await store.getAll();
    const saved = all.find((other) => other.id === id);
    if (saved) return saved;
    if (created.is_self && all.some((other) => other.is_self)) {
      throw new GuestStoreError("selfExists", 'there is a "Me" profile already');
    }
    await store.add(created);
    return created;
  });
}

/**
 * Replaces the nickname, the birth date and the sex. `historyStatusAt` follows
 * the server (`Service.Update`): a new status takes today, the same one keeps
 * its day.
 */
export const updateProfile = (id: string, changes: ProfileChanges): Promise<GuestProfile> =>
  transaction("readwrite", async (store) => {
    const { sex: _, ...stored } = found(await store.get(id));
    const { historyStatus } = changes;
    const updated: GuestProfile = {
      ...stored,
      ...fields(changes),
      ...(historyStatus && historyStatus !== stored.historyStatus
        ? { historyStatus, historyStatusAt: todayInVietnam() }
        : {}),
    };
    await store.put(updated);
    return updated;
  });

/**
 * The profile once its history is finished. Only a status that is still
 * `notFinished` changes, so a page opened before another tab changed it cannot
 * undo that.
 */
const finished = (profile: GuestProfile): GuestProfile =>
  profile.historyStatus === "notFinished"
    ? { ...profile, historyStatus: "finished", historyStatusAt: todayInVietnam() }
    : profile;

/**
 * Judges a save that can lead out of "Chưa nhập xong" ("Not finished entering",
 * spec F03.6). It gets the stored profile and the one about to be stored, and
 * true means that the profile leaves. It is synchronous, or the transaction would
 * end before the write.
 */
export type Judge = (before: GuestProfile, after: GuestProfile) => boolean;

/** Present on the result of a save by which the profile left "Chưa nhập xong". */
export interface Judged {
  finishedHistory?: true;
}

/**
 * Stores such a save in one put, with the new status if it leads to the exit. No
 * judge is asked before the disclaimer is accepted (F02.2), which is read here as
 * another tab can have deleted it.
 */
export async function putJudged(
  profiles: Store<"profiles", "readwrite">,
  meta: Store<"meta", "readwrite">,
  before: GuestProfile,
  after: GuestProfile,
  judge: Judge | undefined,
): Promise<Judged> {
  let leaves = false;
  if (judge && (await acceptedIn(meta))) {
    try {
      leaves = judge(before, after);
    } catch {
      // The save is the user's and must not be lost, and the safe side is to stay.
    }
  }
  const stored = leaves ? finished(after) : after;
  await profiles.put(stored);
  return stored === after ? {} : { finishedHistory: true };
}

/** "Tôi đã nhập xong" ("I have finished entering"). */
export const finishHistory = (id: string): Promise<GuestProfile> =>
  transaction("readwrite", async (store) => {
    const stored = found(await store.get(id));
    const done = finished(stored);
    if (done !== stored) await store.put(done);
    return done;
  });

/** Deletes a profile. One that is already gone is no error. */
export const deleteProfile = (id: string): Promise<void> =>
  transaction("readwrite", (store) => store.delete(id));

/** Deletes everything stored on the device, the accepted disclaimer too (spec F01.2). */
export const deleteAll = (): Promise<void> =>
  transaction("readwrite", async (profiles, meta) => {
    await profiles.clear();
    await meta.clear();
  });
