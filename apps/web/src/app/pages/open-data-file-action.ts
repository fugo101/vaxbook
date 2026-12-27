import { type ActionFunctionArgs, data, replace } from "react-router";
import { openDataFile } from "../../guest";
import { announce } from "../status";
import { buttonFailure, failed } from "../store-failure";
import { openSummary } from "./open-data-file-summary";
import { refused, textOf } from "./read-form";

export const fileField = "data-file";
export const selectionField = "selection";
export const ownerField = "file-owner";
export const shownField = "owner-question";
const fileError =
  "Không đọc được tệp này. Hãy chọn tệp đã tải về từ VaxBook. Nếu đã chọn đúng tệp, hãy tải lại trang rồi thử lại.";
const ownerError = "Hãy chọn một mục.";
export type Feedback = {
  selection: string;
  question?: boolean;
  newQuestion?: boolean;
  failure?: string;
  errors?: { file?: string; owner?: string };
};

export async function action({ request }: Pick<ActionFunctionArgs, "request">) {
  const form = await request.formData();
  const selection = textOf(form, selectionField);
  const file = form.get(fileField);
  const invalid = (message: string) => {
    const feedback = refused({ file: message });
    return data({ ...feedback.data, selection } satisfies Feedback, feedback.init ?? undefined);
  };
  if (file === null) return invalid("Hãy chọn tệp.");
  if (typeof file === "string") return invalid(fileError);

  const bytes = await file.arrayBuffer();
  const question = form.has(shownField);
  const owner = textOf(form, ownerField);
  const answer = owner === "mine" || owner === "someoneElse" ? owner : undefined;
  try {
    const result = await openDataFile(bytes, answer, request.signal);
    if (request.signal.aborted || result.kind === "aborted") return null;
    if (result.kind === "refused") return invalid(fileError);
    if (result.kind === "question") {
      if (!question) return { selection, question: true, newQuestion: true } satisfies Feedback;
      const feedback = refused({ owner: ownerError });
      return data(
        { ...feedback.data, selection, question } satisfies Feedback,
        feedback.init ?? undefined,
      );
    }
    announce(openSummary(result));
    return replace("/ho-so");
  } catch (error) {
    if (request.signal.aborted) return null;
    const feedback = failed(error, buttonFailure);
    return data(
      { ...feedback.data, selection, question } satisfies Feedback,
      feedback.init ?? undefined,
    );
  }
}
