import { useState } from "react";
import type { AdviceItem } from "../../advice";
import { type HistoryAnswer, newID } from "../../guest";
import { smallButton } from "../button";
import type { Answer } from "./answer";

const buttons: [HistoryAnswer, string][] = [
  ["given", "Đã tiêm"],
  ["confirmedNotVaccinated", "Chưa tiêm"],
  ["unknown", "Không nhớ"],
];

/** The question of an item that asks, with an answer on each button (spec F03.6). */
export function QuickButtons(props: {
  item: AdviceItem;
  question: string;
  onAnswer: (answer: Answer) => void;
}) {
  const { item, question, onAnswer } = props;
  // One for as long as the question shows, so a question that is asked again
  // after its answer was undone has another.
  const [doseId] = useState(newID);
  return (
    <fieldset className="min-w-0 pb-1">
      <legend>{question}</legend>
      <div className="mt-2 flex flex-wrap gap-2">
        {buttons.map(([answer, text]) => (
          <button
            key={answer}
            type="button"
            aria-label={`${text}, ${item.name}`}
            className={smallButton}
            onClick={() =>
              onAnswer({
                disease: item.id,
                name: item.name,
                answer,
                doseId,
                record: item.question?.record,
              })
            }
          >
            {text}
          </button>
        ))}
      </div>
    </fieldset>
  );
}
