import type { RouteObject } from "react-router";
import { HomePage } from "./pages/home";
import { NotFoundPage } from "./pages/not-found";

export const routes: RouteObject[] = [
  { path: "/", Component: HomePage },
  { path: "*", Component: NotFoundPage },
];
