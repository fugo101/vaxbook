import { type Dispatch, useEffect, useReducer } from "react";
import { Outlet, ScrollRestoration, useLocation } from "react-router";
import { takeAnnouncement } from "./status";

/** The status line, and how a page changes it without a navigation (the outlet's context). */
export type StatusLine = [{ text: string; turn: number }, Dispatch<string>];

/**
 * What every page shares. The status line is always in the page: a screen reader
 * announces a change of it, not one that arrives with its text.
 */
export function Layout() {
  const { key } = useLocation();
  // The turn is the key of the text, so that the same text again is a change too.
  const statusLine: StatusLine = useReducer(
    ({ turn }: { turn: number }, text: string) => ({ text, turn: turn + 1 }),
    { text: "", turn: 0 },
  );
  const [{ text, turn }, tell] = statusLine;
  // oxlint-disable-next-line react/exhaustive-effect-dependencies -- a text for each location, after the page it is about
  useEffect(() => tell(takeAnnouncement()), [key, tell]);
  return (
    <>
      <output className="mx-auto block max-w-xl px-6">
        {text && (
          <span
            key={turn}
            className="mt-6 block space-y-2 rounded-xl bg-secondary px-4 py-3 wrap-anywhere"
          >
            {text.split("\n").map((line, position) => (
              <span key={position} className="block first:font-bold">
                {line}
              </span>
            ))}
          </span>
        )}
      </output>
      <Outlet context={statusLine} />
      <ScrollRestoration />
    </>
  );
}
