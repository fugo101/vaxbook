import { useEffect, useRef, useState } from "react";
import type { Disease } from "../../contracts/ruleset.gen";
import { loadDiseases } from "../../ruleset";
import { secondaryButton } from "../button";
import { ErrorText } from "../error-text";

type Diseases = readonly Disease[];

// Kept from an earlier page, so that the next one has the names at once and does
// not show the notice for a moment.
let known: Diseases | undefined;

/**
 * The diseases of the rule set, once they are there, and the notice that says why
 * they are not. They come over the network, so a page never waits for them to show
 * what is on the device (spec F04.1 "Without the disease list").
 */
export function useDiseases() {
  const [diseases, setDiseases] = useState(known);
  const [failed, setFailed] = useState(false);
  const notice = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (diseases || failed) return;
    loadDiseases().then(
      (loaded) => {
        known = loaded;
        setDiseases(loaded);
      },
      () => setFailed(true),
    );
  }, [diseases, failed]);

  function retry() {
    setFailed(false);
    // The button goes away with its message, and the focus would be lost.
    notice.current?.focus();
  }

  return {
    diseases,
    notice: (
      <div ref={notice} tabIndex={-1} className="outline-none">
        <p aria-live="polite">{!diseases && !failed && "Đang tải danh sách bệnh…"}</p>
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

/** The diseases that a dose can have: those offered, and its own that the rule set has no more. */
export const withMissing = (diseases: Diseases, own: string[]): Pick<Disease, "id" | "name">[] => [
  ...diseases,
  ...own
    .filter((id) => !diseases.some((disease) => disease.id === id))
    .map((id) => ({ id, name: "Không còn trong danh mục" })),
];
