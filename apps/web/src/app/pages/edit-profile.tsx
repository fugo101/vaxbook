import {
  type ActionFunctionArgs,
  Link,
  type LoaderFunctionArgs,
  replace,
  useLoaderData,
} from "react-router";
import { certainlyUnder10, deleteProfile, getProfile, updateProfile } from "../../guest";
import { textLink } from "../button";
import { ConfirmDialog } from "../confirm-dialog";
import { Page } from "../page";
import { announce } from "../status";
import { deleteFailure, failed, saveFailure } from "../store-failure";
import { ProfileForm } from "./profile-form";
import { refused, textOf } from "./read-form";
import { readProfile } from "./read-profile";

export const loader = ({ params }: LoaderFunctionArgs) => getProfile(params.id ?? "");

export async function action({ request, params }: ActionFunctionArgs) {
  const id = params.id ?? "";
  const form = await request.formData();
  if (form.has("deleted")) {
    try {
      await deleteProfile(id);
    } catch (error) {
      return failed(error, deleteFailure);
    }
    announce(`Đã xoá hồ sơ “${textOf(form, "deleted")}”.`);
    return replace("/ho-so");
  }

  const read = readProfile(form);
  if ("errors" in read) return refused(read.errors);
  const { historyStatus, ...fields } = read.profile;
  // Only a status changed in this form is saved, or an old form would undo a
  // change from another tab.
  const changed = historyStatus !== form.get("openedStatus");
  try {
    const { nickname } = await updateProfile(id, changed ? read.profile : fields);
    announce(`Đã lưu hồ sơ “${nickname}”.`);
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace("/ho-so");
}

export function Component() {
  const profile = useLoaderData<typeof loader>();
  const { id, nickname, is_self, birth, sex, historyStatus, pregnancy } = profile;
  // Spec F05.6. A stored status can always be seen and cleared.
  const offersPregnancy = pregnancy || (sex !== "male" && !certainlyUnder10(birth));
  // The key keeps one profile's text out of another's form.
  return (
    <Page key={id} title="Sửa hồ sơ">
      <ProfileForm isSelf={is_self} profile={profile}>
        <input type="hidden" name="openedStatus" value={historyStatus} />
      </ProfileForm>
      {/* After "Lưu", as it leaves the form and what was typed there. */}
      {offersPregnancy && (
        <div className="mt-10 border-t border-border pt-4">
          <Link to={`/ho-so/${id}/mang-thai`} className={textLink}>
            Mang thai
          </Link>
        </div>
      )}
      <div className="mt-10 border-t border-border pt-6">
        <ConfirmDialog
          button="Xoá hồ sơ"
          title={`Xoá hồ sơ “${nickname}”?`}
          text="Toàn bộ lịch sử tiêm của hồ sơ này sẽ bị xoá và không khôi phục được."
          confirm="Xoá hồ sơ"
        >
          <input type="hidden" name="deleted" value={nickname} />
        </ConfirmDialog>
      </div>
    </Page>
  );
}
