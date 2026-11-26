The heading of what a panel shows: a group of duplicates, a batch, a tag to review.

- The title in the `title` type. Beside it, on the same line, a few words in `mute` and a count in `count` type; they wrap under it when the panel is narrow.
- Under it, one or two lines in `mute` that say what it is or what to do.
- The title is a second-level heading. One per panel, at its top; the groups inside take a GroupHeader, the groups of a sidebar a SectionLabel.
- A long name wraps anywhere rather than widening the panel.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | What the panel shows, in the `title` type: a group, a batch, a tag. |
| `meta` | `string` | A few words beside the title, in `mute`, such as the kind and the place. |
| `count` | `string \| number` | How many, beside the title in `count` type, such as `37 files`. |
| `children` | `ReactNode` | One or two lines under the title, in `mute`: what it is, or what to do. |

Mount it as `AtelierPaper.Heading`.
