A failure of a form or a dialog as a whole, said under it where its buttons are.

- The `alert` icon in `danger` and the words in `text`, one line or a few, with `role="alert"` so they are read at once.
- Where a failure goes: one field's is that Field's `error`; a form's or a dialog's (Import from a folder, the import, a model's licence, the start-up) is an InlineError above its buttons; a whole panel's or tab's is a `danger` Banner or LoadFailed. Never a `warn` line: a failure is `danger` (LoadFailed).
- Say what failed and what still works, as a sentence from the catalogue; the words are the screen's.
- It goes when the owner acts again; a screen never keeps an old failure beside a new answer.
- Replaces `folder-import__error`, `exchange__error`, `models__danger` and the failures drawn as `startup__note` (board 100).

## Props

| Prop       | Type         | Notes                                                                                                              |
|------------|--------------|--------------------------------------------------------------------------------------------------------------------|
| `children` | `ReactNode`  | What failed and, when it helps, what still works, as the screen's text (`errorText`). Nothing is drawn without it. |
| `action`   | `string`     | Label of one small plain button after the words, such as `Try again`.                                              |
| `onAction` | `() => void` |                                                                                                                    |

Mount it as `AtelierPaper.InlineError`.
