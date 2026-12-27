import type { RouteObject } from "react-router";
import { Layout } from "./layout";
import * as advice from "./pages/advice";
import { action as download, dataFilePath, loader as downloadLoader } from "./pages/data-file";
import * as doses from "./pages/doses";
import * as editDose from "./pages/edit-dose";
import * as editProfile from "./pages/edit-profile";
import { HomePage } from "./pages/home";
import * as newDose from "./pages/new-dose";
import * as newProfile from "./pages/new-profile";
import { NotFoundPage } from "./pages/not-found";
import * as openData from "./pages/open-data-file";
import * as pregnancy from "./pages/pregnancy";
import * as profiles from "./pages/profiles";
import * as record from "./pages/record";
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
          { path: dataFilePath, loader: downloadLoader, action: download },
          {
            path: openData.openDataFilePath,
            Component: openData.Component,
            action: openData.action,
          },
          { path: "/ho-so/moi", ...newProfile },
          { path: "/ho-so/:id", ...advice },
          { path: "/ho-so/:id/sua", ...editProfile },
          { path: "/ho-so/:id/mang-thai", ...pregnancy },
          { path: "/ho-so/:id/benh/:disease", ...record },
          { path: "/ho-so/:id/mui-tiem", ...doses },
          { path: "/ho-so/:id/mui-tiem/moi", ...newDose },
          { path: "/ho-so/:id/mui-tiem/:doseId", ...editDose },
        ],
      },
      { path: "*", Component: NotFoundPage },
    ],
  },
];
