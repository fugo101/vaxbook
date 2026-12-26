import { useEffect, useRef, useState } from "react";
import { notInCatalog } from "../../advice";
import type { Disease, Snapshot } from "../../contracts/ruleset.gen";
import { loadSnapshot } from "../../ruleset";
import { secondaryButton } from "../button";
import { ErrorText } from "../error-text";

type Diseases = readonly Disease[];

// Kept from an earlier page, so that the next one has the names at once and does
// not show the notice for a moment.
let known: Snapshot | undefined;

/** The rule set of the pages, if one has loaded. An action asks here, as a save waits for no network. */
export const knownSnapshot = () => known;

/**
 * The rule set and its diseases, once they are there, and the notice that says why
 * they are not. They come over the network, so a page never waits for them to show
 * what is on the device (spec F04.1 "Without the disease list").
 */
export function useDiseases() {
  const [snapshot, setSnapshot] = useState(known);
  const [failed, setFailed] = useState(false);
  const notice = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (snapshot || failed) return;
    loadSnapshot().then(
      (loaded) => {
        known = loaded;
        setSnapshot(loaded);
      },
      () => setFailed(true),
    );
  }, [snapshot, failed]);

  function retry() {
    setFailed(false);
    // The button goes away with its message, and the focus would be lost.
    notice.current?.focus();
  }

  const loading = !snapshot && !failed;
  return {
    snapshot,
    diseases: snapshot?.diseases,
    /** Changes when the notice, or what the list brings, moves the rest of the page. */
    layout: loading ? "loading" : failed ? "failed" : "loaded",
    notice: (
      <div ref={notice} tabIndex={-1} className="outline-none">
        <p aria-live="polite">{loading && "Đang tải danh sách bệnh…"}</p>
        {failed && (
          <>
            <ErrorText>
              Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này.
            </ErrorText>
            <button type="button" className={`${secondaryButton} mt-3`} onClick={retry}>
              Thử lại
            </button>
          </>
        )}
      </div>
    ),
  };
}

export { notInCatalog };

/** The diseases that a dose can have: those offered, and its own that the rule set has no more. */
export const withMissing = (diseases: Diseases, own: string[]): Pick<Disease, "id" | "name">[] => [
  ...diseases,
  ...own
    .filter((id) => !diseases.some((disease) => disease.id === id))
    .map((id) => ({ id, name: notInCatalog })),
];
