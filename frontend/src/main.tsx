import { render } from "preact";
import { App, start } from "./app";
import "./style.css";

start();
render(<App />, document.getElementById("app")!);
