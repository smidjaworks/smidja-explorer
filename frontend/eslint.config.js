// The UI's linter (wails3 task lint, beside the type check). The size limits
// are AGENTS.md's, the same as the Go linter's funlen and gocyclo: a function
// does one thing and stays short. Tests are held to the typing rules only.
// No module imports itself through others (import-x/no-cycle): a cycle makes
// what a module finds at load depend on which one was loaded first. An
// `import type` is no import at run time and does not count; the rule has no
// allow list.

import js from "@eslint/js";
import tseslint from "typescript-eslint";
import reactHooks from "eslint-plugin-react-hooks";
import { createNodeResolver, importX } from "eslint-plugin-import-x";

export default tseslint.config(
  { ignores: ["dist/", "bindings/", "node_modules/"] },
  js.configs.recommended,
  ...tseslint.configs.strict,
  { plugins: { "react-hooks": reactHooks, "import-x": importX } },
  {
    files: ["src/**/*.{ts,tsx}"],
    settings: {
      "import-x/extensions": [".ts", ".tsx"],
      "import-x/parsers": { "@typescript-eslint/parser": [".ts", ".tsx"] },
      "import-x/resolver-next": [createNodeResolver({ extensions: [".ts", ".tsx", ".js"] })],
    },
    rules: {
      "import-x/no-cycle": "error",
      // TypeScript checks names and globals itself (tsconfig "strict").
      "no-undef": "off",
      // noUnusedLocals in tsconfig reports these; a second report adds nothing.
      "@typescript-eslint/no-unused-vars": "off",
      // The rule bans the ref read inside an effect that AGENTS.md allows; the
      // review of each change keeps the rest out.
      "@typescript-eslint/no-non-null-assertion": "off",
      "@typescript-eslint/ban-ts-comment": ["error", { "ts-expect-error": "allow-with-description" }],
      // The rules of hooks. The plugin's other rules are React Compiler's, and
      // Preact has no compiler to keep them for; exhaustive-deps is off because
      // an effect here follows the values it names on purpose (a signal's value,
      // a key, once on mount) and callbacks are new on every draw.
      "react-hooks/rules-of-hooks": "error",
      "max-lines-per-function": ["error", { max: 60, skipComments: true }],
      "max-statements": ["error", 40],
      complexity: ["error", 15],
    },
  },
  {
    files: ["src/**/*.test.{ts,tsx}", "src/test/**"],
    rules: {
      "max-lines-per-function": "off",
      "max-statements": "off",
      complexity: "off",
    },
  },
);
