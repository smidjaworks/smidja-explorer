A tab's content could not be loaded: one `danger` Banner with what, why and Try again. The same in every tab.

- A Banner in `danger` (the 3px bar at the left), `role=alert`: a load that failed is a failure, never `warn` (`warn` is paused, held or needs a look).
- In place of the content when nothing was loaded, under the tab's heading where a TabState would be; above the content when only a reload failed, so what was shown stays.
- The lead-in says what could not be loaded, the words after it why, in the error's own words (Go sends a code; the screen words it). One button, Try again, where trying again can help; a file the app cannot open has none.
- One look in every tab: Models, About, Licences, Storage, Duplicates, Look-alikes, Review, Find images for a tag, Find similar (board 75).

## Props

| Prop       | Type         | Notes                                                                       |
|------------|--------------|-----------------------------------------------------------------------------|
| `title`    | `string`     | What could not be loaded, as a lead-in: `The licences could not be loaded.` |
| `children` | `ReactNode`  | Why, in the error's words: `The data folder cannot be read.`                |
| `action`   | `string`     | The one button: `Try again`, where trying again can help.                   |
| `onAction` | `() => void` |                                                                             |

Mount it as `AtelierPaper.LoadFailed`.
