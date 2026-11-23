// Runs before every test file: what one test drew is removed before the next.

import { cleanup } from "@testing-library/preact";
import { afterEach } from "vitest";

afterEach(cleanup);
