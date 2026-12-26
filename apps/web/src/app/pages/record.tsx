import {
  type ActionFunctionArgs,
  type LoaderFunctionArgs,
  replace,
  useLoaderData,
} from "react-router";
import { acknowledgedKinds, recordChoices, recordNames } from "../../advice";
import { dateText } from "../../advice/item";
import {
  type DeclarationKind,
  deleteDeclaration,
  getProfile,
  type GuestDeclaration,
  type GuestProfile,
  hasAcceptedDisclaimer,
  saveDeclaration,
} from "../../guest";
import { Page } from "../page";
import { announce } from "../status";
import { failed, saveFailure } from "../store-failure";
import { judgedSave } from "./judged-save";
import { keptEngine, useEngineStart } from "./load-engine";
import { Nickname } from "./nickname";
import { NotFoundPage } from "./not-found";
import { refused, textOf, typedDate, wrongDate } from "./read-form";
import { deleted, RecordForm, type RecordErrors, title } from "./record-form";
import { knownSnapshot, notInCatalog, useDiseases } from "./use-diseases";

const idsOf = ({ params }: Pick<LoaderFunctionArgs, "params">) => ({
  id: params.id ?? "",
  disease: params.disease ?? "",
});

export async function loader(args: LoaderFunctionArgs) {
  const { id, disease } = idsOf(args);
  const [profile, accepted] = await Promise.all([getProfile(id), hasAcceptedDisclaimer()]);
  return { profile, disease, accepted };
}

const isKind = (value: string): value is DeclarationKind => Object.hasOwn(recordNames, value);

/** The choices that the page showed, or nothing without the list of diseases. */
function shownChoices(disease: string) {
  const snapshot = knownSnapshot();
  // A dose takes away only choices that the texts below do not ask about.
  return snapshot && recordChoices(disease, { doses: [] }, snapshot);
}

function savedText({ disease, kind, until = "" }: GuestDeclaration) {
  const { name, offered = [] } = shownChoices(disease) ?? {};
  if (!name) return "Đã lưu ghi nhận.";
  const date = kind === "postponedUntil" ? `: hoãn đến ${dateText(until)}` : "";
  const group =
    offered.includes(kind) && acknowledgedKinds.includes(kind)
      ? " Bệnh này nằm trong nhóm “Đã ghi nhận” ở phần cuối trang gợi ý."
      : "";
  return `Đã lưu ghi nhận về ${name}${date}.${group}`;
}

function deletedText(disease: string) {
  const { name, offered = [] } = shownChoices(disease) ?? {};
  if (!name) return "Đã xoá ghi nhận.";
  const effect = offered.length > 0 ? " Gợi ý cho bệnh này tính như khi chưa ghi nhận gì." : "";
  return `Đã xoá ghi nhận về ${name}.${effect}`;
}

export async function action(args: ActionFunctionArgs) {
  const { id, disease } = idsOf(args);
  const { signal } = args.request;
  const form = await args.request.formData();
  const kind = textOf(form, "kind");
  try {
    if (kind === deleted) {
      await deleteDeclaration(id, disease);
      announce(deletedText(disease));
    } else if (isKind(kind)) {
      const { judge, tell } = judgedSave(keptEngine, { signal });
      const saved = await saveDeclaration(
        id,
        disease,
        kind === "postponedUntil" ? { kind, until: typedDate(form) } : { kind },
        judge,
      );
      if ("error" in saved) {
        const until = wrongDate(saved.error, form, {
          incomplete: "Hãy nhập đủ ngày, tháng, năm.",
          notReal: "Ngày này không có thật. Hãy kiểm tra lại.",
          outOfRange: "Ngày hoãn phải sau hôm nay và trước năm 2200.",
        });
        return refused<RecordErrors>({ until });
      }
      // Else a later page would show it.
      if (!signal.aborted) announce(tell(savedText(saved.declaration), saved));
    } else {
      return refused<RecordErrors>({ kind: "Hãy chọn một mục." });
    }
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace(`/ho-so/${id}`);
}

function Contents({ profile, disease }: { profile: GuestProfile; disease: string }) {
  const { snapshot, notice, layout } = useDiseases();
  const choices = snapshot && recordChoices(disease, profile, snapshot);
  const record = profile.declarations.find((other) => other.disease === disease);
  if (choices?.offered.length === 0 && !record) return <NotFoundPage />;
  return (
    <Page title={title}>
      <Nickname>{profile.nickname}</Nickname>
      {choices && (
        <p className="mt-1 text-xl font-bold wrap-anywhere">{choices.name ?? notInCatalog}</p>
      )}
      <RecordForm
        profileId={profile.id}
        record={record}
        choices={choices}
        notice={notice}
        layout={layout}
      />
    </Page>
  );
}

/** What a profile records about one disease that is not a dose (spec F04.6). */
export function Component() {
  const { profile, disease, accepted } = useLoaderData<typeof loader>();
  useEngineStart(accepted);
  // The key keeps the choice about one disease out of the form of another.
  return <Contents key={`${profile.id} ${disease}`} profile={profile} disease={disease} />;
}
