import { fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { LicenceBlock } from "./LicenceBlock";

/** A block whose text opens and closes, as the model manager keeps it. */
function Terms(): JSX.Element {
  const [open, setOpen] = useState<boolean>(false);
  return (
    <LicenceBlock
      name="cuDNN 9"
      licence="NVIDIA cuDNN SLA"
      readLabel={open ? "Hide the licence" : "Read the licence"}
      onRead={() => setOpen(!open)}
      open={open}
    >
      NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT
    </LicenceBlock>
  );
}

describe("LicenceBlock", () => {
  it("names the terms and shows the plain line, the source and the links", () => {
    const onCard = vi.fn();
    const { container } = render(
      <LicenceBlock
        name="PixAI tagger v0.9"
        licence="Apache-2.0"
        summary="Use it for anything, keeping its notices."
        source="deepghs/pixai-tagger-v0.9-onnx @ d8cf666"
        accepted="Accepted 30 Nov 2026"
        cardLabel="Model card"
        onCard={onCard}
      />,
    );
    expect(screen.getByRole("region", { name: "PixAI tagger v0.9" })).toBeTruthy();
    expect(container.querySelector(".ap-licence__id")?.textContent).toBe("Apache-2.0");
    expect(container.querySelector(".ap-licence__summary")?.textContent).toBe(
      "Use it for anything, keeping its notices.",
    );
    expect(container.querySelector(".ap-licence__source")?.textContent).toBe(
      "deepghs/pixai-tagger-v0.9-onnx @ d8cf666",
    );
    expect(container.querySelector(".ap-status--ok")?.textContent).toBe("Accepted 30 Nov 2026");
    fireEvent.click(screen.getByRole("button", { name: "Model card" }));
    expect(onCard).toHaveBeenCalledOnce();
  });

  it("shows the text only while open", () => {
    render(<Terms />);
    expect(screen.queryByText("NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT")).toBeNull();
    expect(screen.getByRole("button", { name: "Read the licence" }).getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(screen.getByRole("button", { name: "Read the licence" }));
    expect(screen.getByText("NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT").tagName).toBe("PRE");
    expect(screen.getByRole("button", { name: "Hide the licence" }).getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Hide the licence" }));
    expect(screen.queryByText("NVIDIA cuDNN SOFTWARE LICENSE AGREEMENT")).toBeNull();
  });

  it("carries a warning in words, and no links when none are given", () => {
    const { container } = render(
      <LicenceBlock name="my-tagger" licence="CC-BY-NC-4.0" note="Non-commercial licence" />,
    );
    expect(container.querySelector(".ap-status--warn")?.textContent).toBe("Non-commercial licence");
    expect(container.querySelector(".ap-licence__links")).toBeNull();
    expect(container.querySelector(".ap-licence__summary")).toBeNull();
  });

  it("sits plain inside a row, without a name of its own, and opens its page", () => {
    const onRead = vi.fn();
    const { container, rerender } = render(
      <LicenceBlock
        plain
        licence="Apache-2.0"
        summary="Use, change and share it for anything, keeping its notices."
        readLabel="Licence"
        onRead={onRead}
      />,
    );
    const block = container.querySelector(".ap-licence");
    expect(block?.classList.contains("ap-licence--plain")).toBe(true);
    expect(container.querySelector(".ap-licence__name")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Licence" }));
    expect(onRead).toHaveBeenCalledOnce();
    rerender(<LicenceBlock name="JoyTag" licence="Apache-2.0" />);
    expect(container.querySelector(".ap-licence--plain")).toBeNull();
  });
});
