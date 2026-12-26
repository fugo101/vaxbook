import { type ReactNode, useState } from "react";
import { Link, useActionData } from "react-router";
import { type MissingChoice, type RecordChoices, recordNames } from "../../advice";
import type { DeclarationKind, GuestDeclaration } from "../../guest";
import { textLink } from "../button";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { DateField } from "./date-field";
import type { WrongDate } from "./read-form";
import { historyOf } from "./save-dose";
import { SaveForm } from "./save-form";

export interface RecordErrors {
  kind?: string;
  until?: WrongDate;
}

/** The value of the choice that deletes the record, beside those of the kinds. */
export const deleted = "deleted";

export const title = "Ghi nhận về một bệnh";

const untilDeleted =
  "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận.";

/** What each choice does, in the words of spec F04.6. */
const effects: Record<DeclarationKind, string> = {
  confirmedNotVaccinated:
    "Gợi ý tính như chưa tiêm mũi nào phòng bệnh này, nên có thể hiện là quá hạn.",
  unknown:
    "Mũi đến hạn trước khi ghi nhận không còn hiện là quá hạn, và các mũi sau có thể không hiện. Hãy hỏi bác sĩ, hoặc thêm mũi tiêm khi tìm được sổ tiêm.",
  immune: untilDeleted,
  doctorAdvisedAgainst: untilDeleted,
  postponedUntil:
    "Bệnh này không còn hiện là đến hạn hay quá hạn cho đến ngày đó. Khi đó VaxBook tính lại nhưng không nhắc bạn, và có thể đã quá độ tuổi tiêm. Hãy hỏi bác sĩ trước khi hoãn.",
  declined: `${untilDeleted} VaxBook không hỏi lại. Một số vaccine có giới hạn tuổi tiêm, nên hãy hỏi bác sĩ.`,
};

/** Why the disease does not have every choice. */
const reasons: Record<MissingChoice, string> = {
  notInCatalog: "Ghi nhận này không được dùng cho gợi ý nào.",
  infoOnly: "VaxBook không tính lịch cho bệnh này, nên không ghi thêm được gì.",
  boosterRule: "Bệnh này có thể cần mũi nhắc lại, nên không ghi được “Đã có miễn dịch”.",
  doseRecord:
    "Bệnh này đã có mũi tiêm trong “Lịch sử tiêm”, nên không ghi được “Chưa tiêm mũi nào” và “Không nhớ đã tiêm hay chưa”.",
};

/**
 * The choices for a disease with this `record`, if any. `choices` is missing
 * without the list of diseases, and the record can still be changed or deleted.
 */
export function RecordForm(props: {
  profileId: string;
  record?: GuestDeclaration;
  choices?: RecordChoices;
  notice: ReactNode;
  layout: string;
}) {
  const { profileId, record, choices, notice, layout } = props;
  const errors = useActionData<{ errors?: RecordErrors }>()?.errors ?? {};
  const [chosen, setChosen] = useState<string | undefined>(record?.kind);
  const { offered = [], missing = [] } = choices ?? {};
  // A stored record can always be seen and deleted, also one that is not offered.
  const kinds = record && !offered.includes(record.kind) ? [record.kind, ...offered] : offered;
  const shown = [
    ...kinds.map((kind) => ({
      value: kind,
      label: recordNames[kind],
      // Without the list only a postponement can still get a new date, so it keeps its line.
      effect: (offered.includes(kind) || (!choices && kind === "postponedUntil")) && effects[kind],
    })),
    ...(record
      ? [
          {
            value: deleted,
            label: "Xoá ghi nhận này",
            // Without the list the warning stays: only a known disease can do without it.
            effect:
              choices?.offered.length !== 0 &&
              "Gợi ý cho bệnh này tính như khi chưa ghi nhận gì, nên có thể hiện là quá hạn.",
          },
        ]
      : []),
  ];
  return (
    <SaveForm cancel={`/ho-so/${profileId}`} canSave={shown.length > 0} layout={layout}>
      <div>
        <p>Nếu có mũi đã tiêm mà chưa nhập, hãy thêm mũi tiêm.</p>
        <Link to={`${historyOf(profileId)}/moi`} className={textLink}>
          Thêm mũi tiêm
        </Link>
      </div>
      <div className="space-y-3">
        {notice}
        {missing.map((reason) => (
          <p key={reason}>{reasons[reason]}</p>
        ))}
        {record && (
          <p>
            Mỗi bệnh chỉ có một ghi nhận. Ghi nhận mới thay thế ghi nhận cũ. Khi ghi nhận mới hết
            hạn hoặc bị xoá, ghi nhận cũ không trở lại.
          </p>
        )}
      </div>
      {shown.length > 0 && (
        <fieldset
          role="radiogroup"
          aria-label={title}
          aria-invalid={errors.kind ? true : undefined}
          aria-describedby={errors.kind && "kind-error"}
        >
          {errors.kind && <ErrorText id="kind-error">{errors.kind}</ErrorText>}
          {shown.map(({ value, label, effect }) => (
            <div key={value} className="py-1">
              <Choice
                type="radio"
                name="kind"
                value={value}
                checked={value === chosen}
                onChange={() => setChosen(value)}
                aria-describedby={effect ? `${value}-effect` : undefined}
              >
                {label}
              </Choice>
              {effect && (
                <p
                  id={`${value}-effect`}
                  className="-mt-1 ml-9 text-base leading-snug text-muted-foreground"
                >
                  {effect}
                </p>
              )}
              {/* Here and not after the last choice, which can be a screen away. */}
              {value === "postponedUntil" && (
                <div className={chosen === value ? "mt-3 mb-4 sm:ml-9" : ""}>
                  <DateField
                    legend="Hoãn đến ngày"
                    hidden={chosen !== value}
                    date={{ precision: "day", value: record?.until }}
                    error={errors.until}
                  />
                </div>
              )}
            </div>
          ))}
        </fieldset>
      )}
    </SaveForm>
  );
}
