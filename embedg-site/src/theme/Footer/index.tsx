import React from "react";
import HomeFooter from "../../components/HomeFooter";

import "../../css/tailwind.css";

/**
 * Replaces the default Docusaurus footer on docs and blog pages with the same
 * footer the landing page uses.
 */
export default function Footer(): JSX.Element {
  return <HomeFooter />;
}
