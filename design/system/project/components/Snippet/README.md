Text to copy as it is: a path, a command, the settings another program needs. Mono on `raised`, with one Copy button.

- For text the owner pastes somewhere else, whole: an MCP client's settings, a command, a path to give another program. Text only to read is a PropertyList with `mono`.
- The well is `raised` with `radius-md`; the text is `count` type (mono 12/18), wrapped anywhere, scrolling in itself past 240px. It is focusable, so it can be selected with the keyboard; the ring is inside its edge.
- One quiet `xs` button at the top right, `Copy`; after a press it says `Copied` with the check icon for two seconds, then `Copy` again. A copy that failed is a Toast, not the button.
- The text is the screen's and is copied exactly as shown; the snippet never shortens it. Several snippets for several programs stand one under the other, each with its label.
- Never for anything secret: a key or a password is never shown to be copied.

## Props

| Prop          | Type         | Notes                                                                            |
|---------------|--------------|----------------------------------------------------------------------------------|
| `children`    | `string`     | The text, exactly as it is copied: a path, a command, a client's settings.       |
| `label`       | `string`     | Above the well in `label` type: `Claude Desktop`, `Claude Code`.                 |
| `aria-label`  | `string`     | Names the text when it has no label.                                             |
| `copyLabel`   | `string`     | Default `Copy`.                                                                  |
| `copiedLabel` | `string`     | Shown for two seconds after a copy, with the check icon. Default `Copied`.       |
| `copied`      | `boolean`    | The copied state, for a still board; leave out to let it keep its own.           |
| `onCopy`      | `() => void` | The screen copies the text (Go writes the clipboard) and the button says Copied. |

Mount it as `AtelierPaper.Snippet`.
