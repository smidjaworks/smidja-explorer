Features told down the page: the words scroll by on one side, one frame stays on the other and changes with them (board 185).

- Two columns, the words 5 parts and the frame 7, 48px apart. Each step is a FeatureBlock's words, `story-step` tall (70vh), centred; the step in the middle of the view is in `text`, the others in `mute`, the colour changing over `motion-reveal`.
- The frame stays (sticky, `story-top` from the top of the view, under the header) and crossfades to the step's Figure (`motion-crossfade`). A Figure's numbered marks point to what the step's words name.
- Under the medium breakpoint (900px), or `stacked`, it is a column of FeatureBlocks, each with its figure under its words, and nothing stays or fades: a narrow page has no room for a frame that waits.
- The frame is a copy of the steps' figures and hidden from a screen reader, which reads each step with its own figure. Without script the site draws the steps as FeatureBlocks, as today; with reduced motion the frame changes at once.

## Props

| Prop         | Type                                                                                           | Notes                                                                                                                      |
|--------------|------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------|
| `steps`      | `{ kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode }[]` | The features in order, as FeatureBlock's props: their words, and the Figure shown while each is in the middle of the view. |
| `side`       | `'start' \| 'end'`                                                                             | Where the frame stays. Default `end`.                                                                                      |
| `current`    | `number`                                                                                       | For a still board: the step shown, the others' words in `mute`. Leave out on a page: the step in the middle of the view.   |
| `stepHeight` | `string`                                                                                       | Each step's height, the scroll it takes. Default `story-step` (70vh); a board gives px.                                    |
| `stacked`    | `boolean`                                                                                      | A column of FeatureBlocks, each with its own figure, whatever the width: a narrow board.                                   |
| `aria-label` | `string`                                                                                       | Names the list of steps.                                                                                                   |

Mount it as `AtelierPaper.ScrollStory`.
