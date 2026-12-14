// After a missed event (ADR 0019) the library's copies and the export or
// metadata job are read again: a copy or a job that ended while the event
// was lost is shown as it is now.

import { describe, expect, it, vi } from "vitest";
import * as api from "./api";
import * as copies from "./copies";
import * as exchange from "./exchange";
import { noCopies } from "./test/fakeCopies";
import { exchangeOf } from "./test/fakeExchange";
import { flush } from "./test/flush";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("a missed event", () => {
  it("reads the copies again, an older answer dropped", async () => {
    vi.mocked(api.libraryCopies).mockResolvedValueOnce({ ...noCopies(), rev: 3, running: true });
    copies.reread();
    await flush();
    expect(copies.copies.value?.running).toBe(true);
    vi.mocked(api.libraryCopies).mockResolvedValueOnce({ ...noCopies(), rev: 2, running: false });
    copies.reread();
    await flush();
    expect(copies.copies.value?.running).toBe(true);
    vi.mocked(api.libraryCopies).mockResolvedValueOnce({ ...noCopies(), rev: 4, running: false });
    copies.reread();
    await flush();
    expect(copies.copies.value?.running).toBe(false);
  });

  it("reads the job again, so one that ended is no longer shown running", async () => {
    exchange.take(exchangeOf({ id: 5, rev: 2, kind: "metadata", state: "writing" }));
    vi.mocked(api.exchange).mockResolvedValueOnce(exchangeOf({ id: 5, rev: 9, kind: "metadata", state: "done" }));
    exchange.reread();
    await flush();
    expect(exchange.now.value?.state).toBe("done");
    expect(exchange.running(exchange.now.value)).toBe(false);
  });
});
