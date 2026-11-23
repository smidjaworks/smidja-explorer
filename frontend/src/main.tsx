import { render } from "preact";
import { App, start } from "./app";
import "./ui/ui.css";
import "./style.css";

const root = document.getElementById("app");
if (!root) throw new Error("index.html has no #app element");

start();
render(<App />, root);
