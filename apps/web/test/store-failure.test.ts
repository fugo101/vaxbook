import { expect, test } from "vitest";
import {
  buttonFailure,
  deleteFailure,
  downloadFailure,
  failed,
  saveFailure,
} from "../src/app/store-failure";
import { GuestStoreError } from "../src/guest";

// A page has read the store before it writes, so only a connection that the browser
// lost in between can end this way. Without its text, an error page would replace
// what was typed (spec F01.2).
test.each([
  [
    "a form",
    saveFailure,
    "Chưa lưu được. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
  ],
  [
    "a button that saves",
    buttonFailure,
    "Chưa lưu được. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
  ],
  [
    "a delete dialog",
    deleteFailure,
    "Chưa xoá được. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
  ],
])("%s says that an older tab holds the store", (_, texts, failure) => {
  const error = new GuestStoreError("blocked", "an older tab holds the store");
  expect(failed(error, texts)).toMatchObject({ data: { failure }, init: { status: 500 } });
});

test.each([
  ["storage", "Chưa tạo được tệp. Hãy thử lại."],
  ["reload", "Chưa tạo được tệp. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục."],
  [
    "blocked",
    "Chưa tạo được tệp. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
  ],
] as const)("a download reports a %s failure", (kind, failure) => {
  expect(failed(new GuestStoreError(kind, "the read failed"), downloadFailure)).toMatchObject({
    data: { failure },
    init: { status: 500 },
  });
});
