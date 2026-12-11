// The From line of a model (board 217): its pages listed as the language
// lists them, each a link, never "and" joined between pieces.

import { render } from "@testing-library/preact";
import { afterEach, describe, expect, it } from "vitest";
import { setLanguage } from "../i18n";
import { modelOf } from "../test/fakeModels";
import { ModelFrom } from "./ModelSource";

const file = (repo: string) => ({
  name: "model.onnx",
  size: 1,
  url: `https://huggingface.co/${repo}/resolve/0123456/model.onnx`,
  sha256: "a".repeat(64),
  found: "missing" as const,
});

const model = modelOf({
  id: "m",
  homepage: "https://example.org/card",
  files: [file("org/one"), file("org/two")],
});

afterEach(() => setLanguage("en"));

describe("ModelFrom", () => {
  it("lists its pages as English lists them", () => {
    const { container } = render(<ModelFrom model={model} />);
    expect(container.textContent?.replace(/\s+/g, " ")).toBe(
      "Fromexample.org/card, huggingface.co/org/one, and huggingface.co/org/two",
    );
    expect(container.querySelectorAll("button")).toHaveLength(3);
  });

  it("lists its pages as Czech lists them", () => {
    setLanguage("cs");
    const { container } = render(<ModelFrom model={model} />);
    expect(container.textContent?.replace(/\s+/g, " ")).toBe(
      "Odkudexample.org/card, huggingface.co/org/one a huggingface.co/org/two",
    );
  });
});
