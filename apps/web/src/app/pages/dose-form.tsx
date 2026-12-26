import { type ReactNode, useState } from "react";
import { useActionData } from "react-router";
import type { GuestDose } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { DateField } from "./date-field";
import { type DoseErrors, historyOf, numberBox, precisions } from "./save-dose";
import { SaveForm } from "./save-form";
import { useDiseases, withMissing } from "./use-diseases";

const places = ["TCMR", "VNVC", "Long Châu", "Nước ngoài"];

/** The fields of a dose record (spec F04.1), empty or those of `dose`. */
export function DoseForm({
  profileId,
  dose,
  children,
}: {
  profileId: string;
  dose?: GuestDose;
  children?: ReactNode;
}) {
  const errors = useActionData<{ errors?: DoseErrors }>()?.errors ?? {};
  const own = dose?.diseases ?? [];
  const [chosen, setChosen] = useState(own);
  const { diseases, notice, layout } = useDiseases();
  const offered = diseases && withMissing(diseases, own);
  const field = (name: "freeProduct" | "place" | "lot") => ({
    id: name,
    name,
    autoComplete: "off",
    defaultValue: dose?.[name],
    className: "field mt-2 w-full",
  });
  return (
    <SaveForm cancel={historyOf(profileId)} layout={layout}>
      {children}
      <fieldset
        aria-describedby="diseases-hint"
        // Takes the focus while there is no box to tick.
        tabIndex={-1}
        data-wrong={errors.diseases && !offered ? true : undefined}
      >
        <legend className="font-bold">Bệnh</legend>
        <p id="diseases-hint" className="text-base text-muted-foreground">
          Chọn mọi bệnh mà mũi này phòng.
        </p>
        {errors.diseases && <ErrorText id="diseases-error">{errors.diseases}</ErrorText>}
        {notice}
        {offered?.map(({ id, name }) => (
          <Choice
            key={id}
            type="checkbox"
            name="disease"
            value={id}
            checked={chosen.includes(id)}
            onChange={() =>
              setChosen(
                chosen.includes(id) ? chosen.filter((other) => other !== id) : [...chosen, id],
              )
            }
            aria-invalid={errors.diseases ? true : undefined}
            aria-describedby={errors.diseases && "diseases-error"}
          >
            {name}
          </Choice>
        ))}
        {/* Without the names a stored dose can still be saved, with the diseases it has. */}
        {!offered &&
          own.map((id) => (
            <span key={id}>
              <input type="hidden" name="disease" value={id} />
              <input type="hidden" name={numberBox(id)} value={dose?.doseNumbers?.[id] ?? ""} />
            </span>
          ))}
      </fieldset>

      <DateField legend="Ngày tiêm" precisions={precisions} date={dose?.date} error={errors.date} />

      <div>
        <label htmlFor="freeProduct" className="font-bold">
          Tên vaccine
        </label>
        <input {...field("freeProduct")} />
      </div>

      {offered?.map(({ id, name }) => {
        const box = numberBox(id);
        const error = errors.doseNumbers?.[id];
        const shown = chosen.includes(id);
        // Hidden and not gone, so that a disease ticked again has its number. The
        // action does not read that of an unticked one.
        return (
          <div key={id} hidden={!shown}>
            <label htmlFor={box} className="font-bold">
              Mũi thứ mấy, {name}
            </label>
            {error && <ErrorText id={`${box}-error`}>{error}</ErrorText>}
            <input
              id={box}
              name={box}
              inputMode="numeric"
              autoComplete="off"
              defaultValue={dose?.doseNumbers?.[id]}
              aria-invalid={error ? true : undefined}
              aria-describedby={error && `${box}-error`}
              className="field mt-2 block w-24"
            />
          </div>
        );
      })}

      <div>
        <label htmlFor="place" className="font-bold">
          Nơi tiêm
        </label>
        <input {...field("place")} list="places" />
        <datalist id="places">
          {places.map((place) => (
            <option key={place}>{place}</option>
          ))}
        </datalist>
      </div>

      <div>
        <label htmlFor="lot" className="font-bold">
          Số lô
        </label>
        <input {...field("lot")} />
      </div>

      <div>
        <label htmlFor="note" className="font-bold">
          Ghi chú
        </label>
        <textarea
          id="note"
          name="note"
          rows={3}
          autoComplete="off"
          defaultValue={dose?.note}
          className="field mt-2 block w-full"
        />
      </div>
    </SaveForm>
  );
}
