The button of what plays by itself on the site: Pause, then Play or Play again (boards 187 and 240).

- 44px high, `panel` with a `stroke` of `line`, so it is found over a picture and pressed with a finger. One look wherever something plays: at the foot of FeatureTiles, at the end of TryDemo's samples.
- What moves by itself for more than 5 s has one, or ends under the pointer and by itself (TileWall, Showcase). Pause brings what is playing to its end at once, never leaves it half way.
- On the site only: the app plays nothing by itself.

## Props

| Prop        | Type                                        | Notes                                                                                                                                                               |
|-------------|---------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `state`     | `'playing' \| 'paused' \| 'over' \| 'idle'` | `playing`: Pause. `paused`: Play. `over`: Play again, once all of it has played. `idle`: nothing to say yet, the button gone and its place kept. Default `playing`. |
| `pauseText` | `string`                                    | `Pause`.                                                                                                                                                            |
| `playText`  | `string`                                    | `Play`.                                                                                                                                                             |
| `againText` | `string`                                    | `Play again`.                                                                                                                                                       |
| `compact`   | `boolean`                                   | Its icon alone while it plays or is held, its word kept for a screen reader: over a narrow page's words.                                                            |
| `onClick`   | `() => void`                                | A press; what it means is the state's.                                                                                                                              |

Mount it as `AtelierPaper.PlayButton`.
