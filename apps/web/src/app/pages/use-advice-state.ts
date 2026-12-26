import { useEffect, useState } from "react";
import { useRevalidator } from "react-router";
import { todayInVietnam } from "../../today";
import { type AdviceState, isLoading, onDay, onRetry, onSettled } from "./advice-state";
import { keptEngine, loadEngine } from "./load-engine";

/**
 * Keeps the day and the engine current while the page is open. When the page
 * becomes visible it also reads the device again: another tab can have changed
 * the profile (spec F05.9).
 */
export function useAdviceState() {
  const [state, setState] = useState<AdviceState>(() => ({
    today: todayInVietnam(),
    engine: keptEngine(),
  }));

  const { revalidate } = useRevalidator();
  useEffect(() => {
    const checkDay = () => setState((old) => onDay(old, todayInVietnam()));
    function onVisibilityChange() {
      if (document.visibilityState !== "visible") return;
      checkDay();
      void revalidate();
    }
    const timer = setInterval(checkDay, 60_000);
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [revalidate]);

  const { today } = state;
  const loading = isLoading(state);
  useEffect(() => {
    if (!loading) return undefined;
    let wanted = true;
    void loadEngine(today).then((result) => {
      if (wanted) setState((old) => onSettled(old, result));
    });
    return () => {
      wanted = false;
    };
  }, [today, loading]);

  return { state, retry: () => setState(onRetry) };
}
