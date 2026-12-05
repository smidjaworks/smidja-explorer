// Find pictures with this face as it is drawn (board 147, Q4), over a fake
// API: the tab's heading with the face asked about, the face that matched
// under each picture found, and why nothing can be looked for.

import { render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { FaceMatches } from "../api";
import { fileRow, rejection } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const box = { x: 0.4, y: 0.2, w: 0.2, h: 0.3 };
const found: FaceMatches = {
  files: [
    { ...fileRow(901), thumbV: "v1" },
    { ...fileRow(902), thumbV: "v1" },
  ],
  similarity: [0.91, 0.7],
  faces: [box, box],
  inScope: 10,
  read: 4,
};

/** The app with find similar's tab drawn, asked for face 2 of file 101. */
async function asked(answer: FaceMatches | Error) {
  const app = await startedApp();
  if (answer instanceof Error) app.fake.faces.similarFails = answer;
  else app.fake.faces.similar = () => answer;
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  const thumbsize = await import("../thumbsize");
  tabs.start(app.boot.info.value);
  thumbsize.measured("/thumb/901?v=v1", { width: 400, height: 300 });
  const { Similar } = await import("./Similar");
  render(<Similar />);
  const row = { ...fileRow(101), thumbV: "v1" };
  tabs.openFace(
    { files: [101], name: "file_101.png", dir: 4, dirName: "Pictures", rows: [row] },
    { face: 2, box, width: 800, height: 600 },
  );
  return { ...app, tabs };
}

describe("find pictures with this face", () => {
  it("shows the face asked about, and under each picture found the face that matched and how alike", async () => {
    const { api } = await asked(found);
    await screen.findByRole("heading", { name: "Pictures with this face" });
    expect(api.findSimilarFace).toHaveBeenCalledWith({ file: 101, face: 2, scope: "library", dir: 4 });
    expect(screen.getByRole("img", { name: "The face asked about" })).toBeTruthy();
    const grid = await screen.findByLabelText("The files found");
    expect(within(grid).getByText("91%")).toBeTruthy();
    expect(within(grid).getAllByRole("img", { name: /The face that matched/ }).length).toBeGreaterThan(0);
    expect(screen.getByText("4 of 10 pictures here have a face read; the others cannot be found yet.")).toBeTruthy();
  });

  it("says the face models are needed", async () => {
    await asked(rejection("unavailable", "no_face_models"));
    expect(await screen.findByText("Find pictures with this face needs the face models")).toBeTruthy();
  });

  it("says nothing was found", async () => {
    await asked({ files: [], similarity: [], faces: [], inScope: 3, read: 3 });
    expect(await screen.findByText("No picture with a face like this one was found here")).toBeTruthy();
  });
});
