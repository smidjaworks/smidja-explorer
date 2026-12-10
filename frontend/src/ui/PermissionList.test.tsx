import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { PermissionList, type Permission, type PermissionWords } from "./PermissionList";
import { TrustMark } from "./TrustMark";

const words: PermissionWords = {
  newLabel: "New",
  givenLabel: (given, of) => `${given} of ${of} given`,
  allLabel: (group) => `All of ${group}`,
  moreLabel: (n) => `Show the other ${n}`,
  noneLabel: "No permission matches",
};

const short: Permission[] = [
  { id: "file.facts", label: "The file's facts", always: true },
  { id: "tags.add", label: "Add tags", line: "One step you can undo", kind: "write" },
  { id: "file.path", label: "Its path", granted: false, warn: true, added: true },
];

/** n permissions given, named p0, p1, … */
const many = (n: number): Permission[] => Array.from({ length: n }, (_, i) => ({ id: `p${i}`, label: `Perm ${i}` }));

describe("PermissionList", () => {
  it("shows a short list whole: a box per permission, the always given disabled, the new marked", () => {
    const { container } = render(
      <PermissionList groups={[{ title: "Asked", items: short }]} words={words} aria-label="What it asks for" />,
    );
    expect(screen.getByRole("group", { name: "What it asks for" })).toBeTruthy();
    expect(screen.getByRole("checkbox", { name: "The file's facts" }).getAttribute("aria-disabled") ?? "").not.toBe(
      "false",
    );
    expect(container.querySelector(".ap-perms__row.is-added")?.textContent).toContain("New");
    expect(container.querySelectorAll(".ap-perms__write")).toHaveLength(2);
    expect(screen.getByText("One step you can undo")).toBeTruthy();
  });

  it("calls back once per permission ticked", () => {
    const onChange = vi.fn();
    render(
      <PermissionList groups={[{ title: "Asked", items: short }]} words={words} aria-label="x" onChange={onChange} />,
    );
    fireEvent.click(screen.getByRole("checkbox", { name: "Its path" }));
    expect(onChange).toHaveBeenCalledWith("file.path", true);
  });

  it("folds a long list into groups with their count, and a group tick changes each of its permissions", () => {
    const onChange = vi.fn();
    render(
      <PermissionList
        groups={[
          { title: "Given", items: many(10) },
          { title: "Shows", items: many(4).map((p) => ({ ...p, id: `s${p.id}` })) },
        ]}
        words={words}
        aria-label="x"
        onChange={onChange}
      />,
    );
    expect(screen.getAllByText("10 of 10 given")).toHaveLength(1);
    const fold = screen.getByRole("button", { name: "Shows" });
    expect(fold.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(fold);
    expect(fold.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(screen.getByRole("checkbox", { name: "All of Shows" }));
    expect(onChange).toHaveBeenCalledTimes(4);
    expect(onChange).toHaveBeenCalledWith("sp0", false);
  });

  it("opens a group with a write on that row alone, the rest behind a button", () => {
    const items = [...many(13), { id: "tags.add", label: "Add tags", kind: "write" as const }];
    render(<PermissionList groups={[{ title: "Given", items }]} words={words} aria-label="x" />);
    expect(screen.getByRole("checkbox", { name: "Add tags" })).toBeTruthy();
    expect(screen.queryByRole("checkbox", { name: "Perm 0" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Show the other 13" }));
    expect(screen.getByRole("checkbox", { name: "Perm 0" })).toBeTruthy();
  });

  it("finds a permission by its name in a long list, and says when none matches", () => {
    render(
      <PermissionList groups={[{ title: "Given", items: many(14) }]} words={words} findLabel="Find" aria-label="x" />,
    );
    const find = screen.getByLabelText("Find");
    fireEvent.input(find, { target: { value: "p13" } });
    expect(screen.getByRole("checkbox", { name: "Perm 13" })).toBeTruthy();
    expect(screen.queryByRole("checkbox", { name: "Perm 1" })).toBeNull();
    fireEvent.input(find, { target: { value: "nothing" } });
    expect(screen.getByText("No permission matches")).toBeTruthy();
  });

  it("draws a check or a cross in place of the boxes when it is read only", () => {
    render(<PermissionList groups={[{ title: "Asked", items: short }]} words={words} readOnly aria-label="x" />);
    expect(screen.queryAllByRole("checkbox")).toHaveLength(0);
  });
});

describe("TrustMark", () => {
  it("says the level in the screen's words, the fingerprint in mono and what it means as its tooltip", () => {
    const { container } = render(
      <TrustMark level="signed" label="Signed" detail="K7QX 2MFA" mono title="The same publisher as before" />,
    );
    const mark = container.querySelector(".ap-trust--signed");
    expect(mark?.textContent).toBe("SignedK7QX 2MFA");
    expect(mark?.getAttribute("title")).toBe("The same publisher as before");
    expect(container.querySelector(".ap-trust__detail.ap-mono")).not.toBeNull();
  });
});
