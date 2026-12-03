What a tag goes with on the files, worked out from the confirmed tags: a relation's label, then a row per related tag with the files they share.

- The label in the `label` type and `mute`, like a level 3 Heading without a fold.
- A row is a 28px button: the name, an optional word in `mute`, and the count in mono `mute` at the right; `raised` on hover. It opens the files that have both tags.
- The most files first; the screen shows five and puts the rest behind the last line, a plain button such as `and 14 more`.
- Never an other name and never a stored link: the rows say what the files show, and change with them. A stored relation (a character's series) is shown with Chips, not here.
- With no rows, one line in `mute` says so.
- The words are the screen's: the list writes no text of its own.

## Props

| Prop        | Type                       | Notes                                                                                                                                                     |
|-------------|----------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`     | `string`                   | The relation, as a label: `Drawn by`, `Cosplayed by`, `Appears with`.                                                                                     |
| `items`     | `{name, count, detail?}[]` | The related tags, the most files first; `count` is the files they share as text the screen formatted, `detail` an optional word in `mute` such as a kind. |
| `onOpen`    | `(index: number) => void`  | A row is a button: it opens the files with both tags.                                                                                                     |
| `moreLabel` | `string`                   | The last line when there are more than the rows shown, such as `and 14 more`.                                                                             |
| `onMore`    | `() => void`               | Shows the rest.                                                                                                                                           |
| `empty`     | `string`                   | Shown when there are no rows, such as `No artist on its files yet`.                                                                                       |

Mount it as `AtelierPaper.RelationList`.
