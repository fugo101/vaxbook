import { data } from "react-router";
import { GuestStoreError, type GuestStoreErrorKind } from "../guest";

/** For a page that is older than the server or the store. */
export const newVersion = "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.";
const oldTab =
  "VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.";

/**
 * What a page says when the store refuses to save or to delete (spec F01.2). Not
 * `questionGone`: only an answer can raise it, and its text names the disease.
 */
export const saveFailure: Record<Exclude<GuestStoreErrorKind, "questionGone">, string> = {
  storage: "Chưa lưu được. Nội dung bạn nhập vẫn còn trên trang này. Hãy thử lại.",
  reload: `Chưa lưu được. ${newVersion} Nội dung bạn nhập trên trang này sẽ mất khi tải lại.`,
  blocked: `Chưa lưu được. ${oldTab}`,
  notFound: "Chưa lưu được vì hồ sơ này đã bị xoá.",
  doseNotFound: "Chưa lưu được vì mũi tiêm này đã bị xoá.",
  diseaseHasDose: "Chưa lưu được vì bệnh này đã có mũi tiêm trong “Lịch sử tiêm”.",
  selfExists: "Thiết bị này đã có hồ sơ của bạn.",
};
/** For a button that saves, on a page with nothing typed. */
export const buttonFailure = {
  storage: "Chưa lưu được. Hãy thử lại.",
  reload: `Chưa lưu được. ${newVersion}`,
  blocked: saveFailure.blocked,
  notFound: saveFailure.notFound,
};
export const deleteFailure = {
  storage: "Chưa xoá được. Hãy thử lại.",
  reload: `Chưa xoá được. ${newVersion}`,
  blocked: `Chưa xoá được. ${oldTab}`,
};
export const downloadFailure = {
  storage: "Chưa tạo được tệp. Hãy thử lại.",
  reload: `Chưa tạo được tệp. ${newVersion}`,
  blocked: `Chưa tạo được tệp. ${oldTab}`,
};

/**
 * The answer of an action whose store call failed. It is returned and not thrown: an
 * error page would replace the form with what was typed in it.
 */
export function failed(error: unknown, texts: Partial<Record<GuestStoreErrorKind, string>>) {
  const failure = error instanceof GuestStoreError && texts[error.kind];
  if (!failure) throw error;
  return data({ failure }, { status: 500 });
}
