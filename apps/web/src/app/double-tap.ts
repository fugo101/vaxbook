import { useEffect, useState } from "react";

/** How long after a tap the second one of a double tap can come, in ms. */
export const doubleTap = 500;

/**
 * Whether a tap now can be the second one of a double tap whose first one changed
 * what is under the finger at `since`, a performance.now().
 */
export const isSecondTap = (since: number) => performance.now() - since < doubleTap;

/**
 * Whether what this component shows may take taps: not at first, when the second
 * one of a double tap on the page before can land on it, and not when `change` has
 * just become another value, which moved something else under the finger.
 */
export function useTakesTaps(change?: unknown) {
  const [settled, setSettled] = useState<{ change: unknown }>();
  useEffect(() => {
    const timer = setTimeout(() => setSettled({ change }), doubleTap);
    return () => clearTimeout(timer);
  }, [change]);
  return settled !== undefined && settled.change === change;
}
