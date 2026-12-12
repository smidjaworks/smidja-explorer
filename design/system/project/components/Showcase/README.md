The app's screens in one frame, one per feature, named by tabs over it: the home page's hero figure (board 185).

- Tabs over one frame; the current tab is the `chip` fill in 600, as a SegmentedControl's choice. Under the current tab a `stroke-strong` line fills over `motion-turn` (6 s); full, the next screen crossfades in (`motion-crossfade`, 400 ms) and the next tab's line starts. It goes round once: after the last screen it is back at the first and stays there.
- It waits while the pointer is over it or the focus is in it, the line holding where it is. A tab pressed, or Left, Right, Home or End among the tabs, shows that screen and it moves on no more: the visitor chose.
- Under reduced motion it never moves on and nothing fades: the tabs change the screen at once.
- The tabs are a tab list, the frame its tab panel; each screen is a Figure with its own words for a screen reader. Without script the site draws the first screen alone, with the tabs' names as a list of what follows on the page.

## Props

| Prop           | Type                                                      | Notes                                                                                                                             |
|----------------|-----------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------|
| `items`        | `{ label: string; icon?: IconName; figure: ReactNode }[]` | One per feature: the tab's name and the Figure of the app doing it.                                                               |
| `value`        | `number`                                                  | The index shown. Leave out to let it keep its own (`defaultValue`).                                                               |
| `defaultValue` | `number`                                                  | The first shown. Default 0.                                                                                                       |
| `onChange`     | `(index: number) => void`                                 | Called when it moves on or a tab is chosen.                                                                                       |
| `auto`         | `boolean`                                                 | Moves on by itself every `motion-turn`, once round and back to the first, then stays. Default `true`; never under reduced motion. |
| `paused`       | `boolean`                                                 | Draws it waiting, as under the pointer: for a still board.                                                                        |
| `progress`     | `number`                                                  | For a still board: how far the current tab's line has filled, 0 to 1; it does not move.                                           |
| `aria-label`   | `string`                                                  | What the tabs choose between: `What it does`.                                                                                     |

Mount it as `AtelierPaper.Showcase`.
