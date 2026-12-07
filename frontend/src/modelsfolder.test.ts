// The move of the models folder over a fake API (board 45): the question
// by drive, the move, the toast, the old copies left, and a refusal.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { modelOf, modelsStateOf } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function fresh() {
  const { api, fake } = await freshApi();
  fake.models.state = modelsStateOf([modelOf({ id: "a", state: "ready" })]);
  const models = await import("./models");
  await models.load();
  const folder = await import("./modelsfolder");
  const notice = await import("./notice");
  return { api, fake, folder, notice };
}

describe("the drive of a path", () => {
  it("is its letter, or its share", async () => {
    const { folder } = await fresh();
    expect(folder.driveOf("d:\\Models")).toBe("D:");
    expect(folder.driveOf("\\\\Server\\Share\\x")).toBe("\\\\server\\share");
    expect(folder.driveOf("relative")).toBe("");
  });
});

describe("changing the folder", () => {
  it("asks first, as a rename on the same drive and a copy to another", async () => {
    const { fake, folder } = await fresh();
    fake.pick("D:\\Models");
    await folder.choose("Choose");
    expect(folder.move.value).toEqual({ to: "D:\\Models", sameDrive: true, moving: false });
    fake.pick("J:\\RefLib\\models");
    await folder.choose("Choose");
    expect(folder.move.value?.sameDrive).toBe(false);
    folder.cancel();
    expect(folder.move.value).toBeNull();
  });

  it("asks nothing when the dialog is cancelled", async () => {
    const { fake, folder } = await fresh();
    fake.pick("");
    await folder.choose("Choose");
    expect(folder.move.value).toBeNull();
  });

  it("moves once agreed and says so; old copies left stay named until hidden", async () => {
    const { api, fake, folder, notice } = await fresh();
    fake.pick("J:\\RefLib\\models");
    await folder.choose("Choose");
    await folder.confirm();
    expect(api.moveModelsFolder).toHaveBeenCalledWith("J:\\RefLib\\models");
    expect(notice.notice.value).toEqual({ kind: "modelsMoved", path: "J:\\RefLib\\models", binned: true });
    expect(folder.left.value).toBeNull();
    fake.models.left = ["J:\\RefLib\\models\\models"];
    fake.pick("K:\\models");
    await folder.choose("Choose");
    await folder.confirm();
    expect(folder.left.value).toEqual({ from: "J:\\RefLib\\models", files: ["J:\\RefLib\\models\\models"] });
    folder.hideLeft();
    expect(folder.left.value).toBeNull();
  });

  it("says at once when the folder cannot take the models, and asks nothing (board 160)", async () => {
    const { api, fake, folder } = await fresh();
    fake.pick("D:\\Refs\\models");
    fake.refuse("move_in_library");
    await folder.choose("Choose");
    expect(api.checkModelsMove).toHaveBeenCalledWith("D:\\Refs\\models");
    expect(folder.cannot.value?.reason).toBe("move_in_library");
    expect(folder.move.value).toBeNull();
    expect(api.moveModelsFolder).not.toHaveBeenCalled();
    fake.pick("E:\\models");
    await folder.choose("Choose");
    expect(folder.cannot.value).toBeNull();
    expect(folder.move.value?.to).toBe("E:\\models");
  });

  it("keeps why a move was refused, and moves nothing", async () => {
    const { fake, folder, notice } = await fresh();
    fake.pick("J:\\models");
    await folder.choose("Choose");
    fake.refuse("models_move_failed");
    await folder.confirm();
    expect(folder.refused.value?.reason).toBe("models_move_failed");
    expect(folder.move.value).toBeNull();
    expect(notice.notice.value).toBeNull();
  });
});
