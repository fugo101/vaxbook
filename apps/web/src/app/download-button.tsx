import { type RefObject, useRef, useState } from "react";
import { useFetcher } from "react-router";
import { secondaryButton } from "./button";
import { isSecondTap } from "./double-tap";
import { ErrorText } from "./error-text";
import { type action, dataFilePath } from "./pages/data-file";

export function useDownload(openedAt?: RefObject<number>) {
  const fetcher = useFetcher<typeof action>();
  const lastTap = useRef(-Infinity);
  const busy = fetcher.state !== "idle";

  return {
    busy,
    result: fetcher.data,
    reset: fetcher.reset,
    start() {
      if (busy || isSecondTap(lastTap.current) || (openedAt && isSecondTap(openedAt.current))) {
        return false;
      }
      lastTap.current = performance.now();
      void fetcher.submit(null, {
        method: "post",
        action: dataFilePath,
        defaultShouldRevalidate: false,
      });
      return true;
    },
  };
}

export function DownloadButton({
  download,
  label,
  className = "",
}: {
  download: ReturnType<typeof useDownload>;
  label: string;
  className?: string;
}) {
  return (
    <button
      type="button"
      className={`${secondaryButton} ${className}`}
      onClick={(event) => {
        if (download.start()) event.currentTarget.focus();
      }}
    >
      {label}
    </button>
  );
}

export function DownloadResult({ result }: Pick<ReturnType<typeof useDownload>, "result">) {
  // A fresh result with the same text must be announced again.
  const [shown, setShown] = useState({ result, turn: 0 });
  if (shown.result !== result) setShown({ result, turn: shown.turn + 1 });

  return (
    <div aria-live="polite" aria-atomic="true" className="wrap-anywhere">
      {result && (
        <div key={shown.turn} className="mt-3">
          {"failure" in result ? (
            <ErrorText announce={false}>{result.failure}</ErrorText>
          ) : (
            <p>Đã tạo tệp {result.name}. Hãy kiểm tra xem tệp đã được lưu chưa.</p>
          )}
        </div>
      )}
    </div>
  );
}
