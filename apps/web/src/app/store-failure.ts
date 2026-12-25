import { data } from "react-router";
import { GuestStoreError, type GuestStoreErrorKind } from "../guest";

const newVersion = "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.";

/** What a page says when the store refuses to save or to delete (spec F01.2). */
export const saveFailure: Record<GuestStoreErrorKind, string> = {
  storage: "Chưa lưu được. Nội dung bạn nhập vẫn còn trên trang này. Hãy thử lại.",
  reload: `Chưa lưu được. ${newVersion} Nội dung bạn nhập trên trang này sẽ mất khi tải lại.`,
  notFound: "Chưa lưu được vì hồ sơ này đã bị xoá.",
  doseNotFound: "Chưa lưu được vì mũi tiêm này đã bị xoá.",
  selfExists: "Thiết bị này đã có hồ sơ của bạn.",
};
/** For a button that saves, on a page with nothing typed. */
export const buttonFailure = {
  storage: "Chưa lưu được. Hãy thử lại.",
  reload: `Chưa lưu được. ${newVersion}`,
  notFound: saveFailure.notFound,
};
export const deleteFailure = {
  storage: "Chưa xoá được. Hãy thử lại.",
  reload: `Chưa xoá được. ${newVersion}`,
};

/**
 * The answer of an action whose write failed. It is returned and not thrown: an
 * error page would replace the form with what was typed in it.
 */
export function failed(error: unknown, texts: Partial<Record<GuestStoreErrorKind, string>>) {
  const failure = error instanceof GuestStoreError && texts[error.kind];
  if (!failure) throw error;
  return data({ failure }, { status: 500 });
}
