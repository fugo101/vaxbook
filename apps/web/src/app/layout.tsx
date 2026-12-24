import { useEffect, useState } from "react";
import { Outlet, ScrollRestoration, useLocation } from "react-router";
import { takeAnnouncement } from "./status";

/**
 * What every page shares. The status line is always in the page: a screen reader
 * announces a change of it, not one that arrives with its text.
 */
export function Layout() {
  const { key } = useLocation();
  const [status, setStatus] = useState("");
  // oxlint-disable-next-line react/exhaustive-effect-dependencies, react/set-state-in-effect -- a text for each location, after the page it is about
  useEffect(() => setStatus(takeAnnouncement()), [key]);
  return (
    <>
      <output className="mx-auto block max-w-xl px-6">
        {status && (
          <span className="mt-6 block rounded-xl bg-secondary px-4 py-3 font-bold wrap-anywhere">
            {status}
          </span>
        )}
      </output>
      <Outlet />
      <ScrollRestoration />
    </>
  );
}
