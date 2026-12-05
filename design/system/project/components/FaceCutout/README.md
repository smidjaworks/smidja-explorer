A face cut out of a picture: the picture's own thumbnail behind a small frame, placed so that the face fills it. The one way a face is shown outside its picture.

- No picture of a face is made or stored (ADR 0065): the frame hides the rest of the thumbnail. The screen gives the thumbnail's address and `place`, the picture's size and offset inside the frame; the component knows nothing of boxes.
- A square frame with 4px corners and a `line` edge on `chip`; `round` where it stands in place of a kind's icon for a person recognised by face (a tag's row in the sidebar and the tag manager, board 146).
- Four sizes in use: 20px in a row, 40px in a row of faces (RelationList draws it), 56px among the faces a tag is recognised by, 72px beside Why in Review.
- `waiting` is the dashed frame of everything not settled yet: a picture with several faces where it is not clear which is the person.
- With `onClick` it is a button, named by `aria-label`, with a `text` edge under the pointer and the `ring` on keyboard focus. Without a name it is hidden from a screen reader: the words beside it say who it is.
- A small face in a large picture is soft at 72px, being cut from the large thumbnail and not from the file.

## Props

| Prop         | Type                         | Notes                                                                                                                                                                                                                      |
|--------------|------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `src`        | `string`                     | The picture the face is cut from: the file's own thumbnail. Without one the frame is empty.                                                                                                                                |
| `place`      | `{width, height, left, top}` | Where the picture goes in the frame, in px, so that the face fills it: the picture's size and its offset from the frame's top left. The screen works it out from the face's box. Without one the picture covers the frame. |
| `size`       | `number`                     | The frame's side in px: 20 in a row of a list, 40 in a row of faces, 56 among a tag's faces, 72 beside Why. Default 40.                                                                                                    |
| `shape`      | `'square' \| 'round'`        | `round` where the face stands for a person in place of an icon: a tag's row. Default `square`.                                                                                                                             |
| `waiting`    | `boolean`                    | Dashed and empty: a picture that gave no face yet and waits for the owner's answer.                                                                                                                                        |
| `tone`       | `string`                     | A flat colour in place of a picture, for a mockup.                                                                                                                                                                         |
| `onClick`    | `() => void`                 | Makes it a button: opens the face's picture, or its menu.                                                                                                                                                                  |
| `aria-label` | `string`                     | Names it: `The matched face`, `A face used, 3 of 9`. Without a name it is decoration beside words that say who it is.                                                                                                      |

Mount it as `AtelierPaper.FaceCutout`.
