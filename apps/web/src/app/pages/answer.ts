import { data } from "react-router";
import { GuestStoreError, type HistoryAnswer, type Question, saveAnswer } from "../../guest";
import { announce } from "../status";
import { buttonFailure, failed } from "../store-failure";
import { judgedSave } from "./judged-save";
import { keptEngine } from "./load-engine";

/** What a quick button sends to the action of its page (spec F03.6). */
export interface Answer extends Question {
  disease: string;
  /** The name of the disease, for the text about the answer. */
  name: string;
  answer: HistoryAnswer;
}

/**
 * What became of an answer: `saved`; `gone`, when the question no longer stood;
 * or `refused` by the store, and the question is still there.
 */
export interface Outcome {
  disease: string;
  kind: "saved" | "gone" | "refused";
  text: string;
  /** The profile left "Chưa nhập xong" ("Not finished entering") by this answer. */
  finishedHistory?: true;
}

/** In the words of spec F05.14. */
const savedTexts: Record<HistoryAnswer, (name: string) => string> = {
  given: (name) =>
    `Đã lưu một mũi tiêm phòng ${name}, không nhớ ngày. Nếu biết ngày tiêm, hãy sửa trong “Lịch sử tiêm”.`,
  confirmedNotVaccinated: (name) => `Đã ghi về ${name}: chưa tiêm mũi nào.`,
  unknown: (name) => `Đã ghi về ${name}: không nhớ đã tiêm hay chưa.`,
};

/** Stores an answer. After `saved` and `gone` the page reads the device again. */
export async function storeAnswer(
  profileId: string,
  { disease, name, answer, ...question }: Answer,
) {
  const outcome = (kind: Outcome["kind"], text: string): Outcome => ({ disease, kind, text });
  try {
    const { judge, tell } = judgedSave(keptEngine);
    const saved = await saveAnswer(profileId, disease, answer, question, judge);
    const text = tell(savedTexts[answer](name), saved);
    // For the next page, when the user leaves this one meanwhile: that does not abort
    // the save, and the profile can have changed its status.
    announce(text);
    return { ...outcome("saved", text), ...saved };
  } catch (error) {
    if (error instanceof GuestStoreError && error.kind === "questionGone") {
      return outcome(
        "gone",
        `Chưa lưu, vì thông tin về ${name} vừa thay đổi ở một thẻ khác. Hãy xem lại gợi ý.`,
      );
    }
    const { failure } = failed(error, buttonFailure).data;
    // The router reads nothing again after an error status, so the question stays.
    return data(outcome("refused", failure), { status: 500 });
  }
}
