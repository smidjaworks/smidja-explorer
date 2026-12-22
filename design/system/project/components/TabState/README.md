What a tool tab shows in place of its content: loading, nothing yet, or what it needs first. One look and one place in every tab.

- One component for the three states every tool tab has: Duplicates, Look-alikes, Review, Find images for a tag, Find similar, Models, About, Licences, Storage (board 75). A tab never writes its own `hint` paragraph or its own empty state.
- It stands where the content would be, under the tab's heading and its bar, centred, 48px below them; the heading and the bar stay, so the tab does not jump when the content comes.
- `loading` is a Status in `idle`: `Loading …` and what, with the ellipsis. It shows only once the load has taken `wait-slow` (150 ms), so a quick load does not flash.
- `empty` is a plain EmptyState with the tab's icon: what is the case, then what makes it fill. A filter that matched nothing has the action that clears it.
- `needs` is the same with the `lock` icon and never a tone: a missing model is not a failure. The title names the tab and what it needs, in one wording everywhere: `{What} needs the image similarity model`, the body `Download it in Models; {what} appear once your images are read.`, the action `Open Models`. Without a supported graphics card: `{What} needs a supported NVIDIA graphics card`, no action.
- Where only a part of a screen needs the model (the browser's Search by a sentence, a tile's Find similar), the Banner (info) or the disabled control's tooltip says it in the same words.
- A load that failed is LoadFailed, not a TabState.

## Props

| Prop       | Type                              | Notes                                                                                                                                                                                                        |
|------------|-----------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `state`    | `'loading' \| 'empty' \| 'needs'` | `loading`: the content is on its way. `empty`: there is nothing to show yet, and why. `needs`: the tab needs something first, a model, a supported graphics card or a switch in Settings. Default `loading`. |
| `title`    | `string`                          | One sentence: `Loading the duplicate groups…`, `No duplicates found`, `Look-alike groups need the image similarity model`.                                                                                   |
| `children` | `ReactNode`                       | Empty and needs: what to do about it, in `mute`.                                                                                                                                                             |
| `icon`     | `IconName`                        | Empty: the tab's own icon (`images`, `layers`, `tag`). Needs: `lock`, always; leave it out.                                                                                                                  |
| `action`   | `string`                          | The one button: `Open Models`, `Open Settings`, `Clear the filter`.                                                                                                                                          |
| `onAction` | `() => void`                      |                                                                                                                                                                                                              |

Mount it as `AtelierPaper.TabState`.
