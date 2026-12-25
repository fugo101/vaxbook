import { useEffect, useState } from "react";
import { useRevalidator } from "react-router";
import type { Engine } from "../../engine/engine";
import { todayInVietnam } from "../../today";
import {
  type AdviceState,
  type Failure,
  failureOf,
  isLoading,
  onDay,
  onRetry,
  onSettled,
} from "./advice-state";

// An import has no time limit of its own. The code is small, unlike the engine.
const codeTimeout = 30_000;

// Kept from an earlier page, so that the next one has its engine at once.
let engineModule: typeof import("../../engine") | undefined;

const importEngine = () =>
  Promise.race([
    import("../../engine"),
    new Promise<never>((_, reject) => {
      setTimeout(() => reject(new Error("the engine's code did not come")), codeTimeout);
    }),
  ]);

async function load(day: string): Promise<Engine | Failure> {
  if (!engineModule) {
    try {
      engineModule = await importEngine();
    } catch {
      return "code";
    }
  }
  return engineModule.loadEngine(day).catch(failureOf);
}

/**
 * Keeps the day and the engine current while the page is open. When the page
 * becomes visible it also reads the device again: another tab can have changed
 * the profile (spec F05.9).
 */
export function useAdviceState() {
  const [state, setState] = useState<AdviceState>(() => ({
    today: todayInVietnam(),
    engine: engineModule?.keptEngine(),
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
    void load(today).then((result) => {
      if (wanted) setState((old) => onSettled(old, result));
    });
    return () => {
      wanted = false;
    };
  }, [today, loading]);

  return { state, retry: () => setState(onRetry) };
}
