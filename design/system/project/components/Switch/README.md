An on/off setting that takes effect at once.

- 34 by 20px. On is `accent` with an `on-accent` knob; off is `mute` with a `panel` knob.
- Use for settings that apply immediately. For a choice that applies when a button is pressed, use Checkbox.

## Props

| Prop               | Type                         | Notes                                                                          |
|--------------------|------------------------------|--------------------------------------------------------------------------------|
| `checked`          | `boolean`                    | Leave out to let it keep its own state.                                        |
| `defaultChecked`   | `boolean`                    |                                                                                |
| `label`            | `string`                     | Sits to the right; part of the click target.                                   |
| `aria-label`       | `string`                     | Names the switch when it has no label.                                         |
| `id`               | `string`                     | Set by SettingRow's `controlId`, so the row's title is its label.              |
| `aria-describedby` | `string`                     | Set by SettingRow: the hint under the title.                                   |
| `disabled`         | `boolean`                    |                                                                                |
| `title`            | `string`                     | The tooltip: its key where it has one (Zoom and move together (L), board 220). |
| `onChange`         | `(checked: boolean) => void` |                                                                                |

Mount it as `AtelierPaper.Switch`.
