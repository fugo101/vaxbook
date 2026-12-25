import { useState } from "react";
import type { DateParts } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import type { WrongDate } from "./read-form";

const parts = [
  { name: "day", label: "Ngày", shownFor: ["day"], width: "w-18" },
  { name: "month", label: "Tháng", shownFor: ["day", "month"], width: "w-18" },
  { name: "year", label: "Năm", shownFor: ["day", "month", "year"], width: "w-24" },
] as const;

/**
 * A date at one of the `precisions`, which have their labels as values
 * (ACCESSIBILITY.md "Imprecise dates"), or a full date without them. A box that
 * the level does not need, or every box of a `hidden` field, stays in the page,
 * hidden and disabled: it keeps its text and is not sent.
 */
export function DateField(props: {
  legend: string;
  precisions?: Record<string, string>;
  hidden?: boolean;
  date?: { precision: string; value?: string };
  /** The autofill token of each box. */
  autofill?: DateParts;
  error?: WrongDate;
}) {
  const { precision: stored = "day", value = "" } = props.date ?? {};
  const [year, month, day] = value.split("-");
  const typed = { year, month, day };
  const [precision, setPrecision] = useState(stored);
  const shown = parts.filter(({ shownFor }) => shownFor.some((level) => level === precision));
  return (
    <fieldset hidden={props.hidden} disabled={props.hidden}>
      <legend className="font-bold">{props.legend}</legend>
      {Object.entries(props.precisions ?? {}).map(([level, label]) => (
        <Choice
          key={level}
          type="radio"
          name="precision"
          value={level}
          checked={level === precision}
          onChange={() => setPrecision(level)}
        >
          {label}
        </Choice>
      ))}
      {props.error && <ErrorText id="date-error">{props.error.text}</ErrorText>}
      <p
        id="date-hint"
        hidden={shown.length === 0}
        className="mt-2 text-base text-muted-foreground"
      >
        Năm gồm 4 chữ số.
      </p>
      <div className="mt-2 flex flex-wrap gap-4">
        {parts.map((part) => {
          const { name, label, width } = part;
          const wrong = props.error?.wrong.includes(name);
          return (
            <label key={name} hidden={!shown.includes(part)}>
              {label}
              <input
                name={name}
                disabled={!shown.includes(part)}
                inputMode="numeric"
                autoComplete={props.autofill?.[name] ?? "off"}
                defaultValue={typed[name]}
                aria-invalid={wrong ? true : undefined}
                aria-describedby={wrong ? "date-hint date-error" : "date-hint"}
                className={`field mt-1 block ${width}`}
              />
            </label>
          );
        })}
      </div>
    </fieldset>
  );
}
