import { render } from "preact";
import { App, start } from "./app";
import * as starting from "./starting";
import { isOutOfSight, isStartup } from "./startup";
import { setOutOfSight } from "./ui/focus";
import * as uiLanguage from "./uilanguage";
import { Startup } from "./views/Startup";

// A window out of sight for a check moves no focus while it is not focused (ui/focus.ts).
setOutOfSight(isOutOfSight(location.search));

const root = document.getElementById("app");
if (!root) throw new Error("index.html has no #app element");

// The language is read before the first screen (ADR 0030), in either window.
void uiLanguage.load().then(() => {
  // The start-up window, shown in place of the app when its data folder cannot be reached.
  if (isStartup(location.search)) {
    render(<Startup />, root);
  } else {
    start();
    render(<App />, root);
    starting.follow();
  }
});
