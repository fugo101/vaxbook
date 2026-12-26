import { useEffect } from "react";
import type { Engine } from "../../engine/engine";
import { todayInVietnam } from "../../today";
import { type Failure, failureOf } from "./advice-state";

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

/** The engine for a day, or why there is none. Only for a guest who has accepted the disclaimer. */
export async function loadEngine(day: string): Promise<Engine | Failure> {
  if (!engineModule) {
    try {
      engineModule = await importEngine();
    } catch {
      return "code";
    }
  }
  return engineModule.loadEngine(day).catch(failureOf);
}

/** The engine that an earlier load left, which can be that of another day. */
export const keptEngine = () => engineModule?.keptEngine();

/**
 * Starts the engine for the save of a form (spec F05.14), once the disclaimer is
 * accepted. Nothing waits for it, and nothing tells when it fails. Not in the
 * loader of the page, which would then wait for the code.
 */
export function useEngineStart(accepted: boolean) {
  useEffect(() => {
    if (accepted) void loadEngine(todayInVietnam());
  }, [accepted]);
}
