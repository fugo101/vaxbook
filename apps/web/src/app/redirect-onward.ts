import { redirect, replace } from "react-router";

/**
 * A loader's redirect that keeps the Back button working. When the browser is at
 * the address already, as after Back, a new entry would hold the user on the page
 * redirected to. From a link, the entry to replace would be the page with the link.
 */
export function redirectOnward(request: Request, to: string) {
  return request.url === window.location.href ? replace(to) : redirect(to);
}
