import { Link, replace, useLoaderData } from "react-router";
import { deleteAll, listProfiles } from "../../guest";
import { secondaryButton, textLink } from "../button";
import { ConfirmDialog } from "../confirm-dialog";
import { useTakesTaps } from "../double-tap";
import { Page } from "../page";
import { announce } from "../status";
import { deleteFailure, failed } from "../store-failure";
import { historyOf } from "./save-dose";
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
  // The second tap of a double tap on a link to this page would open a profile.
  const ready = useTakesTaps();
  return (
    <Page title="Hồ sơ tiêm chủng">
      <div className={ready ? "" : "pointer-events-none"}>
        {profiles.length === 0 ? (
          <p className="mt-6">Chưa có hồ sơ nào.</p>
        ) : (
          <ul className="mt-6 divide-y divide-border border-y border-border">
            {profiles.map(({ id, nickname, doses }) => (
              <li key={id} className="py-2 sm:flex sm:items-center sm:justify-between sm:gap-6">
                <div className="min-w-0">
                  <p className="font-bold wrap-anywhere">{nickname}</p>
                  <p className="text-base text-muted-foreground">{doses.length} mũi tiêm</p>
                </div>
                <div className="flex flex-none flex-wrap gap-x-6">
                  <Link
                    to={`/ho-so/${id}`}
                    aria-label={`Gợi ý tiêm của “${nickname}”`}
                    className={textLink}
                  >
                    Gợi ý tiêm
                  </Link>
                  <Link
                    to={historyOf(id)}
                    aria-label={`Lịch sử tiêm của “${nickname}”`}
                    className={textLink}
                  >
                    Lịch sử tiêm
                  </Link>
                  <Link
                    to={`/ho-so/${id}/sua`}
                    aria-label={`Sửa hồ sơ “${nickname}”`}
                    // Alone on a line of a narrow screen, the short text would stand indented.
                    className={`${textLink} max-sm:justify-start`}
                  >
                    Sửa
                  </Link>
                </div>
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
        <div className="mt-6">
          <ConfirmDialog
            button="Xoá toàn bộ dữ liệu trên thiết bị này"
            title="Xoá toàn bộ dữ liệu trên thiết bị này?"
            text="Mọi hồ sơ và lịch sử tiêm trên thiết bị này sẽ bị xoá và không khôi phục được."
            confirm="Xoá toàn bộ"
          />
        </div>
      </div>
    </Page>
  );
}
