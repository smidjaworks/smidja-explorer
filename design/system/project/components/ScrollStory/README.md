Features told down the page: the words scroll by on one side, one frame stays on the other and changes with them (board 185).

- Two columns, the words 5 parts and the frame 7, 48px apart. Each step is a FeatureBlock's words, as tall as the frame and 48px more (`story-step`, 70vh, until the frame is measured), centred, so the next words come as the frame is passed, with no empty view between. With `side` `alternate` (the site) the frame is two thirds wide and the words a third, the first step's words at the left and each next step's on the other side; each step is then also as tall as the tallest step's words (`--story-text`), so the frame changes sides while no words stand beside it and never slides over the words coming in; the frame glides across to face them over `motion-crossfade`; the step in the middle of the view is in `text`, the others in `mute`, the colour changing over `motion-reveal`.
- The frame stays in the middle of the view (sticky; never higher than `story-top`, under the header) and crossfades to the step's Figure (`motion-crossfade`). A Figure's numbered marks point to what the step's words name.
- Under the medium breakpoint (900px), or `stacked`, it is a column of FeatureBlocks, each with its figure under its words, and nothing stays or fades: a narrow page has no room for a frame that waits.
- The frame is a copy of the steps' figures and hidden from a screen reader, which reads each step with its own figure. Without script the site draws the steps as FeatureBlocks, as today; with reduced motion the frame changes at once.

## Props

| Prop         | Type                                                                                           | Notes                                                                                                                                       |
|--------------|------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------|
| `steps`      | `{ kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode }[]` | The features in order, as FeatureBlock's props: their words, and the Figure shown while each is in the middle of the view.                  |
| `side`       | `'start' \| 'end' \| 'alternate'`                                                              | Where the frame stays. `alternate`: the frame two thirds wide, the words a third, changing sides with every step (the site). Default `end`. |
| `current`    | `number`                                                                                       | For a still board: the step shown, the others' words in `mute`. Leave out on a page: the step in the middle of the view.                    |
| `stepHeight` | `string`                                                                                       | Each step's height, the scroll it takes. Default the frame's height and 48px; a board gives px.                                             |
| `stacked`    | `boolean`                                                                                      | A column of FeatureBlocks, each with its own figure, whatever the width: a narrow board.                                                    |
| `aria-label` | `string`                                                                                       | Names the list of steps.                                                                                                                    |

Mount it as `AtelierPaper.ScrollStory`.
