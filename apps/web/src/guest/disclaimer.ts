import { type Store, transaction } from "./database";

/**
 * What a guest accepts before any advice shows (spec F02.2). Another text needs
 * another version, here and in `consent.DisclaimerVersion` (SAD §6.1).
 */
export const disclaimer = {
  version: "1",
  text: "Tôi hiểu thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ",
};

const accepted = "disclaimerVersionAccepted";

/** Whether the current version is the accepted one, read in the caller's transaction. */
export const acceptedIn = async (meta: Pick<Store<"meta", "readonly">, "get">) =>
  (await meta.get(accepted)) === disclaimer.version;

/** Whether the current version was accepted on this device. An older one does not count. */
export const hasAcceptedDisclaimer = (): Promise<boolean> =>
  transaction("readonly", (_, meta) => acceptedIn(meta));

export const acceptDisclaimer = (): Promise<void> =>
  transaction("readwrite", async (_, meta) => {
    await meta.put(disclaimer.version, accepted);
  });
