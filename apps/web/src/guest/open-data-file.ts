import { transaction } from "./database";
import { readDataFile, sameContent } from "./read-data-file";

export type FileOwner = "mine" | "someoneElse";

export interface OpenedDataFile {
  kind: "opened";
  day: string;
  addedProfiles: number;
  addedDoses: number;
  alreadyThere: string[];
  becameFamily?: string;
  kept: { nickname: string; deviceDoses: number; fileDoses: number }[];
}

type Result = OpenedDataFile | { kind: "refused" } | { kind: "question" } | { kind: "aborted" };

/** Adds profiles in one transaction and keeps every stored profile (spec F01.7, SAD §6.3). */
export async function openDataFile(
  bytes: BufferSource,
  answer?: FileOwner,
  signal?: AbortSignal,
): Promise<Result> {
  if (signal?.aborted) return { kind: "aborted" };
  const file = readDataFile(bytes);
  if (!file) return { kind: "refused" };

  return transaction("readwrite", async (store) => {
    const stored = await store.getAll();
    if (signal?.aborted) return { kind: "aborted" };
    const byId = new Map(stored.map((profile) => [profile.id, profile]));
    const added = file.profiles.filter(({ id }) => !byId.has(id));
    const storedDoses = new Set(
      stored.flatMap(({ doses }) => (Array.isArray(doses) ? doses.map((dose) => dose?.id) : [])),
    );
    if (added.some(({ doses }) => doses.some(({ id }) => storedDoses.has(id)))) {
      return { kind: "refused" };
    }

    const self = added.find(({ is_self }) => is_self);
    const hasSelf = stored.some(({ is_self }) => is_self);
    if (self && !hasSelf && answer === undefined) return { kind: "question" };
    const staysSelf = !hasSelf && answer === "mine";

    const summary: OpenedDataFile = {
      kind: "opened",
      day: file.day,
      addedProfiles: added.length,
      addedDoses: added.reduce((count, { doses }) => count + doses.length, 0),
      alreadyThere: [],
      kept: [],
    };
    if (self && !staysSelf) summary.becameFamily = self.nickname;
    for (const incoming of file.profiles) {
      const saved = byId.get(incoming.id);
      if (!saved) continue;
      if (sameContent(saved, incoming)) summary.alreadyThere.push(saved.nickname);
      else {
        summary.kept.push({
          nickname: typeof saved.nickname === "string" ? saved.nickname : incoming.nickname,
          deviceDoses: Array.isArray(saved.doses) ? saved.doses.length : 0,
          fileDoses: incoming.doses.length,
        });
      }
    }

    // A request error aborts IndexedDB; a synchronous add failure needs an explicit abort.
    try {
      await Promise.all(
        added.map(async (profile) =>
          store.add(profile === self ? { ...profile, is_self: staysSelf } : profile),
        ),
      );
    } catch (error) {
      try {
        store.transaction.abort();
      } catch {
        // IndexedDB has already aborted.
      }
      throw error;
    }
    return summary;
  });
}
