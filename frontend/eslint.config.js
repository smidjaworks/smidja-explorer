// The UI's linter (wails3 task lint, beside the type check). The size limits
// are AGENTS.md's, the same as the Go linter's funlen and gocyclo: a function
// does one thing and stays short. Tests are held to the typing rules only.
// No module imports itself through others (import-x/no-cycle): a cycle makes
// what a module finds at load depend on which one was loaded first. An
// `import type` is no import at run time and does not count; the rule has no
// allow list.
// Every focus the page moves by itself goes through ui/focus.ts (takeFocus,
// showModalQuietly): a window out of sight for a check must never come
// forward (docs/build.md, REFLIB_BACKGROUND).
// Every path is taken apart, put together and compared in folderpath.ts, the
// one module that knows the system's separator, drives and case rule: no
// back slash in a string or a pattern elsewhere, no drive letter matched.

import js from "@eslint/js";
import tseslint from "typescript-eslint";
import reactHooks from "eslint-plugin-react-hooks";
import { createNodeResolver, importX } from "eslint-plugin-import-x";

/** The calls that move the focus, held to ui/focus.ts. */
const ownFocus = [
  ["focus", "takeFocus"],
  ["showModal", "showModalQuietly"],
  ["select", "takeFocusSelected"],
].map(([name, use]) => ({
  selector: `CallExpression[callee.property.name='${name}'][arguments.length=0], CallExpression[callee.property.name='${name}'][arguments.0.type='ObjectExpression']`,
  message: `Move the focus through ${use} (ui/focus.ts): a window out of sight must never come forward.`,
}));

/** The ways of spelling a path by hand, held to folderpath.ts. */
const ownPaths = [
  String.raw`Literal[value=/\\/]`,
  String.raw`TemplateElement[value.cooked=/\\/]`,
  String.raw`Literal[regex.pattern=/\\\\/]`,
  String.raw`Literal[regex.pattern=/\[a-zA-Z\]:|\[A-Za-z\]:/]`,
].map((selector) => ({
  selector,
  message: "Take a path apart, join or compare it through folderpath.ts: the one module that knows the system's paths.",
}));

// The keys of a command are written once, in the tables of src/commands.
const KEYS = "A command's key is written in the tables of src/commands; ask commandFor(scope, event) (keymap.ts).";
const COMMAND_KEY = "[right.value=/^([a-zA-Z]|F[0-9]+|Delete)$/]";
const ownKeys = [
  { selector: `BinaryExpression[left.property.name="key"]${COMMAND_KEY}`, message: KEYS },
  { selector: `BinaryExpression[left.callee.object.property.name="key"]${COMMAND_KEY}`, message: KEYS },
];

export default tseslint.config(
  { ignores: ["dist/", "bindings/", "node_modules/", "src/ui/blocks/schema.gen.ts"] },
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
      "no-restricted-syntax": ["error", ...ownFocus, ...ownPaths, ...ownKeys],
    },
  },
  {
    // A component of the design system answers its own keys, the same in every
    // app: it knows nothing of the commands.
    files: ["src/ui/**"],
    rules: { "no-restricted-syntax": ["error", ...ownFocus, ...ownPaths] },
  },
  {
    // folderpath.ts is the one module of paths; the catalogue writes them in
    // sentences; release notes unescape Markdown's back slashes, no path.
    files: ["src/folderpath.ts", "src/i18n/**", "src/releasenotes.ts"],
    rules: { "no-restricted-syntax": ["error", ...ownFocus] },
  },
  {
    files: ["src/ui/focus.ts"],
    rules: { "no-restricted-syntax": ["error", ...ownPaths] },
  },
  {
    files: ["src/**/*.test.{ts,tsx}", "src/test/**"],
    rules: {
      "max-lines-per-function": "off",
      "max-statements": "off",
      complexity: "off",
      "no-restricted-syntax": "off",
    },
  },
);
