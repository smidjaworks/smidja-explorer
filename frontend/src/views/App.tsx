// The whole window: the browser, and the viewer over it while a file is open.

import type { JSX } from "preact";
import { Browser } from "./Browser";
import { Viewer } from "./Viewer";

/** The browser with the viewer over it. */
export function App(): JSX.Element {
  return (
    <>
      <Browser />
      <Viewer />
    </>
  );
}
