import { useEffect } from "react";
import { useLocation } from "react-router-dom";
import { getPageTitle } from "../util/pageTitle";

/** Keeps the tab title in step with the page, as the app never reloads between them. */
export default function PageTitle() {
  const { pathname } = useLocation();

  useEffect(() => {
    document.title = getPageTitle(pathname);
  }, [pathname]);

  return null;
}
