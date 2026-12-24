import type { RouteObject } from "react-router";
import { Layout } from "./layout";
import * as editProfile from "./pages/edit-profile";
import { HomePage } from "./pages/home";
import * as newProfile from "./pages/new-profile";
import { NotFoundPage } from "./pages/not-found";
import * as profiles from "./pages/profiles";
import * as start from "./pages/start";
import { StoreErrorPage } from "./pages/store-error";

export const routes: RouteObject[] = [
  {
    Component: Layout,
    children: [
      { path: "/", Component: HomePage },
      {
        ErrorBoundary: StoreErrorPage,
        // Empty while a page loaded directly reads the store, which is quick.
        HydrateFallback: () => null,
        children: [
          { path: "/bat-dau", ...start },
          { path: "/ho-so", ...profiles },
          { path: "/ho-so/moi", ...newProfile },
          { path: "/ho-so/:id/sua", ...editProfile },
        ],
      },
      { path: "*", Component: NotFoundPage },
    ],
  },
];
