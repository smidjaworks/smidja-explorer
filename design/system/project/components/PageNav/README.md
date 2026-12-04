The foot of an article: the one before and the one after.

- Two raised boxes side by side, each half the width: the chevron, then the word in `label` size `mute` over the title in 600. Hover is `chip`.
- The order is the guide's contents; the first has no Previous, the last no Next, and the other keeps its half.
- Keys: in the guide tab Alt+Left and Alt+Right go back and forward through what you read; the PageNav is a press, not a key (board 139).

## Props

| Prop         | Type             | Notes                                                                             |
|--------------|------------------|-----------------------------------------------------------------------------------|
| `prev`       | `{label, title}` | The article before: its word (`Previous`) over its title. Leave out on the first. |
| `next`       | `{label, title}` | The article after, at the right. Leave out on the last.                           |
| `onPrev`     | `() => void`     |                                                                                   |
| `onNext`     | `() => void`     |                                                                                   |
| `aria-label` | `string`         | Names the navigation: `Other articles`.                                           |

Mount it as `AtelierPaper.PageNav`.
