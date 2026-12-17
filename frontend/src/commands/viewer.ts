// The commands of the viewer while it is open (boards 3 and 35). The
// browser's keys are not the viewer's, but the tabs' are.

import { table } from "./define";

export const viewer = table({
  previous: { label: "viewer.previous", keys: ["ArrowLeft"] },
  next: { label: "viewer.next", keys: ["ArrowRight"] },
  first: { label: "viewer.first", keys: ["Home"] },
  last: { label: "viewer.last", keys: ["End"] },
  stepUp: { label: "command.viewer.stepUp", keys: ["ArrowUp"] }, // the sequence's step before (board 117, D7)
  stepDown: { label: "command.viewer.stepDown", keys: ["ArrowDown"] },
  fit: { label: "viewer.zoom.fit", keys: ["f", "0"] },
  fill: { label: "viewer.zoom.fill", keys: ["shift+f"] },
  full: { label: "viewer.zoom.full", keys: ["1"] },
  zoomIn: { label: "command.viewer.zoomIn", keys: ["+", "=", "ctrl+=", "ctrl++"] },
  zoomOut: { label: "command.viewer.zoomOut", keys: ["-", "ctrl+-"], hint: "−" }, // written with the minus sign
  turnRight: { label: "command.viewer.turnRight", keys: ["."] }, // not R, which rejects on every answering screen (UX review O2)
  turnLeft: { label: "command.viewer.turnLeft", keys: [","] },
  flipX: { label: "command.viewer.flipX", keys: ["h"] },
  flipY: { label: "command.viewer.flipY", keys: ["v"] },
  grey: { label: "viewer.grey", keys: ["g"] },
  navigator: { label: "help.navigator", keys: ["n"] },
  faces: { label: "help.faces", keys: ["p"] }, // the faces on the picture (board 147); F is Fit
  faceYes: { label: "help.faceYes", keys: ["y"] }, // Yes on the face opened (board 213)
  faceNot: { label: "help.faceNot", keys: ["r"] }, // Not the person on the face opened; R is the no on every answering screen
  nextFace: { label: "help.nextFace", keys: ["Tab"] }, // only in the viewer opened from People (board 213); elsewhere Tab moves the focus
  drawFace: { label: "faces.draw", keys: ["shift+p"] }, // draw a face the detector missed (board 156)
  fullScreen: { label: "help.fullScreen", keys: ["F11", "Enter"] },
  back: { label: "help.back", keys: ["Escape"] },
  delete: { label: "viewer.delete", keys: ["Delete"] },
  tag: { label: "help.tag", keys: ["t"] },
  confirmAll: { label: "help.confirmAll", keys: ["a"] },
  favourite: { label: "action.favourite", keys: ["s"] },
  nsfw: { label: "nsfw.mark", keys: ["shift+n"] }, // N alone is the navigator (board 232)
  similar: { label: "action.findSimilar", keys: ["shift+s"] }, // find similar (board 25)
  palette: { label: "action.likePalette", keys: ["shift+c"] }, // like this palette (board 80)
  // ---- while a video is shown (board 256) ----
  play: { label: "player.play", keys: [" "] },
  seekBack: { label: "player.seekBack", keys: ["shift+ArrowLeft"] }, // Left and Right go to the file before and after, as on a picture
  seekOn: { label: "player.seekOn", keys: ["shift+ArrowRight"] },
  mute: { label: "player.mute", keys: ["m"] },
  subtitles: { label: "subtitles.title", keys: ["c"] },
  tagPicture: { label: "tagpic.use.menu" }, // the picture's menu alone (board 231)
});
