import { Link, replace, useLoaderData } from "react-router";
import { deleteAll, listProfiles } from "../../guest";
import { secondaryButton } from "../button";
import { ConfirmDialog } from "../confirm-dialog";
import { Page } from "../page";
import { announce } from "../status";
import { deleteFailure, failed } from "../store-failure";
import { StorageNotice } from "./storage-notice";

export const loader = listProfiles;

/** Deletes everything, the only thing this page changes. */
export async function action() {
  try {
    await deleteAll();
  } catch (error) {
    return failed(error, deleteFailure);
  }
  announce("Đã xoá toàn bộ dữ liệu trên thiết bị này.");
  return replace("/");
}

/** The profiles on this device, the landing page for now (spec F03.4). */
export function Component() {
  const profiles = useLoaderData<typeof loader>();
  return (
    <Page title="Hồ sơ tiêm chủng">
      {profiles.length === 0 ? (
        <p className="mt-6">Chưa có hồ sơ nào.</p>
      ) : (
        <ul className="mt-6 divide-y divide-border border-y border-border">
          {profiles.map(({ id, nickname }) => (
            <li key={id} className="flex items-center justify-between gap-4 py-2">
              <span className="font-bold wrap-anywhere">{nickname}</span>
              <Link
                to={`/ho-so/${id}/sua`}
                aria-label={`Sửa hồ sơ “${nickname}”`}
                className="inline-flex min-h-12 min-w-12 flex-none items-center justify-center font-bold text-primary underline underline-offset-4 hover:text-foreground"
              >
                Sửa
              </Link>
            </li>
          ))}
        </ul>
      )}
      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
        <Link to="/ho-so/moi?cho=nguoi-than" className={secondaryButton}>
          + Thêm người thân
        </Link>
        {!profiles.some((profile) => profile.is_self) && (
          <Link to="/ho-so/moi?cho=ban-than" className={secondaryButton}>
            + Thêm hồ sơ của bạn
          </Link>
        )}
      </div>
      <StorageNotice />
      {profiles.length > 0 && (
        <div className="mt-6">
          <ConfirmDialog
            button="Xoá toàn bộ dữ liệu trên thiết bị này"
            title="Xoá toàn bộ dữ liệu trên thiết bị này?"
            text="Mọi hồ sơ và lịch sử tiêm trên thiết bị này sẽ bị xoá và không khôi phục được."
            confirm="Xoá toàn bộ"
          />
        </div>
      )}
    </Page>
  );
}
