import { useState } from "react";
import type { BirthDate } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { precisions, type ProfileErrors } from "./read-profile";

const parts = [
  { name: "day", label: "Ngày", shownFor: ["day"], width: "w-18" },
  { name: "month", label: "Tháng", shownFor: ["day", "month"], width: "w-18" },
  { name: "year", label: "Năm", shownFor: ["day", "month", "year"], width: "w-24" },
] as const;

/**
 * A birth date at one of four levels (ACCESSIBILITY.md "Imprecise dates"). A box
 * that the level does not need stays in the page, hidden and disabled: it keeps
 * its text and is not sent.
 */
export function BirthDateField(props: {
  birth?: BirthDate;
  autofill: boolean;
  error?: ProfileErrors["birth"];
}) {
  const { precision: stored = "day", value = "" } = props.birth ?? {};
  const [year, month, day] = value.split("-");
  const typed = { year, month, day };
  const [precision, setPrecision] = useState<string>(stored);
  return (
    <fieldset>
      <legend className="font-bold">Ngày sinh</legend>
      {Object.entries(precisions).map(([level, label]) => (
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
      {props.error && <ErrorText id="birth-error">{props.error.text}</ErrorText>}
      <p
        id="birth-hint"
        hidden={precision === "none"}
        className="mt-2 text-base text-muted-foreground"
      >
        Năm gồm 4 chữ số.
      </p>
      <div className="mt-2 flex flex-wrap gap-4">
        {parts.map(({ name, label, shownFor, width }) => {
          const shown = shownFor.some((level) => level === precision);
          const wrong = props.error?.wrong.includes(name);
          return (
            <label key={name} hidden={!shown}>
              {label}
              <input
                name={name}
                disabled={!shown}
                inputMode="numeric"
                autoComplete={props.autofill ? `bday-${name}` : "off"}
                defaultValue={typed[name]}
                aria-invalid={wrong ? true : undefined}
                aria-describedby={wrong ? "birth-hint birth-error" : "birth-hint"}
                className={`field mt-1 block ${width}`}
              />
            </label>
          );
        })}
      </div>
    </fieldset>
  );
}
