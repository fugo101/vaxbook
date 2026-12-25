import { useEffect, useState } from "react";

/** How long after a tap the second one of a double tap can come, in ms. */
const doubleTap = 500;

/**
 * Whether a tap now can be the second one of a double tap whose first one changed
 * what is under the finger at `since`, a performance.now().
 */
export const isSecondTap = (since: number) => performance.now() - since < doubleTap;

/**
 * Whether what this component shows may take taps: not at first, when the second
 * one of a double tap on the page before can land on it.
 */
export function useTakesTaps() {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setReady(true), doubleTap);
    return () => clearTimeout(timer);
  }, []);
  return ready;
}
