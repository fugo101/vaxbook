import { useId } from "react";
import {
  type ActionFunctionArgs,
  Form,
  Link,
  type LoaderFunctionArgs,
  replace,
  useActionData,
  useLoaderData,
} from "react-router";
import { doseVaccineName, notInCatalog, vaccineNotInCatalog } from "../../advice";
import type { Snapshot } from "../../contracts/ruleset.gen";
import { finishHistory, getProfile, type GuestDose } from "../../guest";
import { primaryButton, secondaryButton, textLink } from "../button";
import { useTakesTaps } from "../double-tap";
import { ErrorText } from "../error-text";
import { Page } from "../page";
import { announce } from "../status";
import { buttonFailure, failed } from "../store-failure";
import { Nickname } from "./nickname";
import { historyOf } from "./save-dose";
import { useDiseases, withMissing } from "./use-diseases";

export const loader = ({ params }: LoaderFunctionArgs) => getProfile(params.id ?? "");

/** "Tôi đã nhập xong" ("I have finished entering"), the only thing this page changes. */
export async function action({ params }: ActionFunctionArgs) {
  const id = params.id ?? "";
  try {
    const { nickname, historyStatus } = await finishHistory(id);
    // Else another tab chose a status in the meantime, which stays.
    if (historyStatus === "finished") announce(`Đã lưu hồ sơ “${nickname}”.`);
  } catch (error) {
    return failed(error, buttonFailure);
  }
  return replace(historyOf(id));
}

/** The dates as text put a day before its month, that before its year, and no date last. */
function newestFirst(a: GuestDose, b: GuestDose) {
  const [dateA = "", dateB = ""] = [a.date.value, b.date.value];
  if (dateA === dateB) return a.id < b.id ? 1 : -1;
  return dateA < dateB ? 1 : -1;
}

/** 15/03/2020, 03/2020 or 2020. */
const dateText = ({ value }: GuestDose["date"]) =>
  value ? value.split("-").toReversed().join("/") : "Không nhớ ngày";

function Dose({ dose, names, snapshot }: { dose: GuestDose; names?: string; snapshot?: Snapshot }) {
  const id = useId();
  const vaccine = doseVaccineName(dose, snapshot);
  return (
    <li className="flex items-start justify-between gap-4 py-3">
      <div className="min-w-0 wrap-anywhere">
        <div id={`${id}what`}>
          {names && <p className="font-bold">{names}</p>}
          <p>{dateText(dose.date)}</p>
        </div>
        {vaccine && (
          <p className="text-muted-foreground">
            {vaccine.kind === "missing" ? vaccineNotInCatalog : vaccine.name}
            {vaccine.kind === "catalog" && vaccine.retired && ` (${notInCatalog})`}
          </p>
        )}
      </div>
      <Link
        id={`${id}edit`}
        to={dose.id}
        aria-labelledby={`${id}edit ${id}what`}
        className={`${textLink} -mt-2.5`}
      >
        Sửa
      </Link>
    </li>
  );
}

/** The dose records of a profile (spec F04.1). */
export function Component() {
  const profile = useLoaderData<typeof loader>();
  const { id, nickname, historyStatus, doses } = profile;
  const failure = useActionData<{ failure?: string }>()?.failure;
  const { snapshot, diseases, notice, layout } = useDiseases();
  // Here comes the second tap of a double tap on "Lưu" in the form before, or on
  // "Tôi đã nhập xong", which goes away. The names of the diseases move the page too.
  const profileSeen = useTakesTaps(profile);
  const layoutSeen = useTakesTaps(layout);

  function namesOf({ diseases: own, doseNumbers }: GuestDose) {
    if (!diseases) return undefined;
    const numbers = new Map(Object.entries(doseNumbers ?? {}));
    return withMissing(diseases, own)
      .filter((disease) => own.includes(disease.id))
      .map((disease) => {
        const number = numbers.get(disease.id);
        return number ? `${disease.name} (mũi ${number})` : disease.name;
      })
      .join(", ");
  }

  const unfinished = historyStatus === "notFinished";
  // The key moves the focus to the heading when "Tôi đã nhập xong" goes away with it.
  return (
    <Page key={`${id} ${unfinished}`} title="Lịch sử tiêm">
      <Nickname>{nickname}</Nickname>
      <div className={profileSeen && layoutSeen ? "" : "pointer-events-none"}>
        {doses.length > 0 && <div className="mt-6">{notice}</div>}
        {doses.length === 0 ? (
          <p className="mt-6">Chưa có mũi tiêm nào.</p>
        ) : (
          <ul className="mt-6 divide-y divide-border border-y border-border">
            {doses.toSorted(newestFirst).map((dose) => (
              <Dose key={dose.id} dose={dose} names={namesOf(dose)} snapshot={snapshot} />
            ))}
          </ul>
        )}
        <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
          <Link to="moi" className={primaryButton}>
            Thêm mũi tiêm
          </Link>
          {unfinished && (
            <Form method="post">
              <button type="submit" className={`${secondaryButton} w-full`}>
                Tôi đã nhập xong
              </button>
              {failure && <ErrorText>{failure}</ErrorText>}
            </Form>
          )}
        </div>
        <div className="mt-6 flex flex-wrap gap-x-6">
          <Link to={`/ho-so/${id}`} className={textLink}>
            Gợi ý tiêm
          </Link>
          <Link to={`/ho-so/${id}/sua`} className={textLink}>
            Sửa hồ sơ
          </Link>
          <Link to="/ho-so" className={textLink}>
            Về danh sách hồ sơ
          </Link>
        </div>
      </div>
    </Page>
  );
}
