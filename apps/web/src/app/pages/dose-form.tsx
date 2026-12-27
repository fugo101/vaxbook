import { Fragment, type ReactNode, useState } from "react";
import { useActionData } from "react-router";
import {
  doseVaccineName,
  informationOnlyAnnouncement,
  informationOnlyDiseases,
  informationOnlyNotice,
  notInCatalog,
  vaccineNotInCatalog,
} from "../../advice";
import type { Snapshot } from "../../contracts/ruleset.gen";
import type { GuestDose } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { DateField } from "./date-field";
import { changeDisease, doseDiseases, initialDiseaseChanges } from "./dose-diseases";
import { type DoseErrors, numberBox, precisions } from "./read-dose";
import { historyOf } from "./save-dose";
import { SaveForm } from "./save-form";
import { useDiseases, withMissing } from "./use-diseases";
import { otherVaccine, type VaccineChoice, vaccineChoiceOf, vaccineValue } from "./vaccine-choice";

const places = ["TCMR", "VNVC", "Long Châu", "Nước ngoài"];

function VaccineField({
  dose,
  snapshot,
  choice,
  onChange,
}: {
  dose?: GuestDose;
  snapshot?: Snapshot;
  choice: VaccineChoice;
  onChange: (choice: VaccineChoice) => void;
}) {
  const products = snapshot?.products ?? [];
  const hasActiveProduct = products.some((product) => !product.retired);
  const savedName = dose && doseVaccineName(dose, snapshot);
  const missing = savedName?.kind === "missing";
  const selectedName =
    choice.kind === "product" && choice.id === dose?.product ? savedName : undefined;
  const catalogLabel =
    selectedName?.kind === "missing"
      ? vaccineNotInCatalog
      : selectedName?.kind === "catalog" && selectedName.retired && notInCatalog;
  const describedBy = [hasActiveProduct && "vaccine-hint", catalogLabel && "vaccine-catalog-label"]
    .filter(Boolean)
    .join(" ");
  const typed = choice.kind === "typed";
  return (
    <div hidden={!snapshot && !typed && !dose?.product}>
      {snapshot && (
        <div>
          <label htmlFor="vaccine" className="font-bold">
            Tên vaccine
          </label>
          <select
            id="vaccine"
            name="vaccine"
            autoComplete="off"
            value={vaccineValue(choice)}
            onChange={(event) => {
              const next = vaccineChoiceOf(event.currentTarget.value);
              if (next) onChange(next);
            }}
            aria-describedby={describedBy || undefined}
            className="field mt-2 w-full"
          >
            <option value="">Không rõ tên vaccine</option>
            <option value={otherVaccine}>Vaccine khác (tự nhập)</option>
            {missing && dose?.product && (
              <option value={vaccineValue({ kind: "product", id: dose.product })}>
                Vaccine đã ghi
              </option>
            )}
            {products
              .filter((product) => !product.retired || product.id === dose?.product)
              .map(({ id, name }) => (
                <option key={id} value={vaccineValue({ kind: "product", id })}>
                  {name}
                </option>
              ))}
          </select>
          {catalogLabel && (
            <p id="vaccine-catalog-label" className="text-base text-muted-foreground">
              {catalogLabel}
            </p>
          )}
          {hasActiveProduct && (
            <p id="vaccine-hint" className="text-base text-muted-foreground">
              Khi chọn một vaccine trong danh sách, VaxBook đánh dấu sẵn ở dưới các bệnh mà vaccine
              đó phòng. Hãy đối chiếu với sổ tiêm.
            </p>
          )}
        </div>
      )}
      {!snapshot && dose?.product && (
        <p className="text-base text-muted-foreground">Tên vaccine đã lưu vẫn được giữ.</p>
      )}
      {/* Keep the same box when the catalog loads or the choice changes. */}
      <div hidden={!typed} className={snapshot ? "mt-4" : undefined}>
        {!snapshot && typed && <input type="hidden" name="vaccine" value={otherVaccine} />}
        <label htmlFor="freeProduct" className="font-bold">
          Nhập tên vaccine
        </label>
        {typed && hasActiveProduct && (
          <p id="free-product-hint" className="text-base text-muted-foreground">
            VaxBook không tự đối chiếu tên này. Nếu vaccine có trong danh sách ở trên, hãy chọn ở
            đó.
          </p>
        )}
        <input
          id="freeProduct"
          name="freeProduct"
          autoComplete="off"
          defaultValue={dose?.freeProduct}
          disabled={!typed}
          aria-describedby={typed && hasActiveProduct ? "free-product-hint" : undefined}
          className="field mt-2 w-full"
        />
      </div>
    </div>
  );
}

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
  const { snapshot, diseases, notice, layout } = useDiseases();
  const products = snapshot?.products ?? [];
  const [choice, setChoice] = useState<VaccineChoice>(() => {
    if (dose?.product) return { kind: "product", id: dose.product };
    return dose?.freeProduct ? { kind: "typed" } : { kind: "none" };
  });
  const [edits, setEdits] = useState<ReturnType<typeof initialDiseaseChanges>>();
  const [liveNotice, setLiveNotice] = useState("");
  const changes = edits ?? initialDiseaseChanges(dose, products);
  const chosen = doseDiseases(dose, products, choice, changes);
  const offered = diseases && withMissing(diseases, own);
  const noticed = informationOnlyDiseases(chosen, diseases);

  function announceChanges(nextChoice: VaccineChoice, nextChanges: typeof changes) {
    const next = doseDiseases(dose, products, nextChoice, nextChanges);
    const line = informationOnlyAnnouncement(chosen, next, diseases);
    if (line !== undefined) setLiveNotice(line);
  }

  function chooseVaccine(next: VaccineChoice) {
    announceChanges(next, changes);
    setChoice(next);
  }

  function toggleDisease(id: string, checked: boolean) {
    const next = changeDisease(changes, choice, id, checked);
    announceChanges(choice, next);
    setEdits(next);
  }

  const field = (name: "place" | "lot") => ({
    id: name,
    name,
    autoComplete: "off",
    defaultValue: dose?.[name],
    className: "field mt-2 w-full",
  });
  const numbers = new Map(Object.entries(dose?.doseNumbers ?? {}));
  const numberErrors = new Map(Object.entries(errors.doseNumbers ?? {}));
  return (
    <SaveForm cancel={historyOf(profileId)} layout={layout}>
      {children}
      <VaccineField dose={dose} snapshot={snapshot} choice={choice} onChange={chooseVaccine} />
      <fieldset
        aria-describedby="diseases-hint"
        // Takes the focus while there is no box to tick.
        tabIndex={-1}
        data-wrong={errors.diseases && !offered ? true : undefined}
      >
        <legend className="font-bold">Bệnh</legend>
        <p id="diseases-hint" className="text-base text-muted-foreground">
          Chọn mọi bệnh mà mũi này phòng. Nếu một buổi tiêm hai vaccine, hãy nhập thành hai mũi.
        </p>
        {errors.diseases && <ErrorText id="diseases-error">{errors.diseases}</ErrorText>}
        {notice}
        {offered && (
          <p aria-live="polite" aria-atomic="true" className="sr-only">
            {liveNotice}
          </p>
        )}
        {offered?.map(({ id, name }) => {
          const noticeId = noticed.some((disease) => disease.id === id)
            ? `disease-notice-${id}`
            : undefined;
          const describedBy = [errors.diseases && "diseases-error", noticeId]
            .filter(Boolean)
            .join(" ");
          return (
            <Fragment key={id}>
              <Choice
                type="checkbox"
                name="disease"
                value={id}
                checked={chosen.includes(id)}
                onChange={(event) => toggleDisease(id, event.currentTarget.checked)}
                aria-invalid={errors.diseases ? true : undefined}
                aria-describedby={describedBy || undefined}
              >
                {name}
              </Choice>
              {noticeId && (
                <p
                  id={noticeId}
                  className="mb-2 rounded-xl border-l-4 border-primary bg-secondary px-4 py-3 text-base leading-relaxed wrap-anywhere"
                >
                  {informationOnlyNotice}
                </p>
              )}
            </Fragment>
          );
        })}
        {/* Without the names a stored dose can still be saved, with the diseases it has. */}
        {!offered &&
          own.map((id) => (
            <span key={id}>
              <input type="hidden" name="disease" value={id} />
              <input type="hidden" name={numberBox(id)} value={numbers.get(id) ?? ""} />
            </span>
          ))}
      </fieldset>

      <DateField legend="Ngày tiêm" precisions={precisions} date={dose?.date} error={errors.date} />

      {offered?.map(({ id, name }) => {
        const box = numberBox(id);
        const error = numberErrors.get(id);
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
              defaultValue={numbers.get(id)}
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
