// useLatestRead: a read that follows a key, the newest answer only, a
// failure as the fallback says, nothing after the component goes.

import { render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { useLatestRead } from "./useLatestRead";

/** A promise the test settles by hand. */
function deferred<T>() {
  let resolve: (value: T) => void = () => undefined;
  let reject: (err: unknown) => void = () => undefined;
  const promise = new Promise<T>((yes, no) => {
    resolve = yes;
    reject = no;
  });
  return { promise, resolve, reject };
}

interface ShowsProps {
  text: string;
  read: ((text: string) => Promise<string>) | null;
  fallback?: (text: string) => string;
}

/** Draws the newest answer and the key it was read for. */
function Shows({ text, read, fallback }: ShowsProps): JSX.Element {
  const got = useLatestRead(text, read ? () => read(text) : null, fallback);
  return <p data-testid="got">{got ? `${got.key}=${got.value}` : "none"}</p>;
}

const shown = (): string => screen.getByTestId("got").textContent ?? "";

describe("useLatestRead", () => {
  it("reads when the key changes and keeps the newest answer, even when an older one comes last", async () => {
    const first = deferred<string>();
    const read = vi.fn((text: string) => (text === "a" ? first.promise : Promise.resolve(`${text}!`)));
    const { rerender } = render(<Shows text="a" read={read} />);
    rerender(<Shows text="ab" read={read} />);
    await vi.waitFor(() => expect(shown()).toBe("ab=ab!"));
    first.resolve("a!");
    await first.promise;
    expect(shown()).toBe("ab=ab!");
    expect(read).toHaveBeenCalledTimes(2);
  });

  it("reads nothing without a read, and keeps the last answer", async () => {
    const read = vi.fn((text: string) => Promise.resolve(text.toUpperCase()));
    const { rerender } = render(<Shows text="x" read={read} />);
    await vi.waitFor(() => expect(shown()).toBe("x=X"));
    rerender(<Shows text="" read={null} />);
    expect(shown()).toBe("x=X");
    expect(read).toHaveBeenCalledTimes(1);
  });

  it("gives the fallback for a failure when there is one, else keeps what it had", async () => {
    const failing = (): Promise<string> => Promise.reject(new Error("refused"));
    const { rerender } = render(<Shows text="q" read={failing} />);
    await Promise.resolve();
    expect(shown()).toBe("none");
    rerender(<Shows text="r" read={failing} fallback={(text) => `${text}?`} />);
    await vi.waitFor(() => expect(shown()).toBe("r=r?"));
  });

  it("drops an answer that comes after the component went", async () => {
    const late = deferred<string>();
    const errors = vi.spyOn(console, "error");
    const { unmount } = render(<Shows text="z" read={() => late.promise} />);
    unmount();
    late.resolve("late");
    await late.promise;
    expect(errors).not.toHaveBeenCalled();
  });
});
