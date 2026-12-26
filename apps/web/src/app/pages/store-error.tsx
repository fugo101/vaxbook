import { useRevalidator, useRouteError } from "react-router";
import { GuestStoreError } from "../../guest";
import { primaryButton } from "../button";
import { Page } from "../page";
import { NotFoundPage } from "./not-found";

/** In place of a page whose loader failed: the store could not be read (spec F01.2). */
export function StoreErrorPage() {
  const error = useRouteError();
  const { revalidate } = useRevalidator();
  if (!(error instanceof GuestStoreError)) throw error;
  if (error.kind === "notFound" || error.kind === "doseNotFound") return <NotFoundPage />;
  // The keys make each page a new one, whose heading takes the focus.
  if (error.kind === "reload") {
    return (
      <Page key="reload" title="VaxBook đã có bản mới">
        <p className="mt-4">Hãy tải lại trang để tiếp tục.</p>
        <button
          type="button"
          className={`${primaryButton} mt-8`}
          onClick={() => window.location.reload()}
        >
          Tải lại trang
        </button>
      </Page>
    );
  }
  const blocked = error.kind === "blocked";
  return (
    <Page
      key={error.kind}
      title={
        blocked
          ? "VaxBook đang mở ở một thẻ khác với bản cũ"
          : "Không đọc được dữ liệu trên thiết bị này"
      }
    >
      {blocked && <p className="mt-4">Hãy đóng các thẻ VaxBook khác rồi thử lại.</p>}
      <button type="button" className={`${primaryButton} mt-8`} onClick={() => void revalidate()}>
        Thử lại
      </button>
    </Page>
  );
}
