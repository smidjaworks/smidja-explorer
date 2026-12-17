// The player's bar on the video the viewer shows (board 256), under its
// picture or over it in full screen.

import type { JSX } from "preact";
import { titleWith } from "../commandtext";
import { formatLength, formatPercent, formatPlace, t } from "../i18n";
import * as player from "../player";
import * as subtitles from "../subtitles";
import { MenuButton, PlayerBar, type PlayerLabels } from "../ui";
import * as v from "../viewer";

const labels = (): PlayerLabels => ({
  play: titleWith(t("player.play"), "viewer", "play"),
  pause: titleWith(t("player.pause"), "viewer", "play"),
  mute: titleWith(t("player.mute"), "viewer", "mute"),
  unmute: titleWith(t("player.unmute"), "viewer", "mute"),
  fullScreen: titleWith(t("help.fullScreen"), "viewer", "fullScreen"),
  leaveFullScreen: titleWith(t("viewer.leaveFullScreen"), "viewer", "back"),
  place: t("player.place"),
  volume: t("player.volume"),
});

/** The choice of the subtitles; nothing for a film without any (board 258). */
function SubtitlesButton(): JSX.Element | null {
  if (subtitles.list.value.length === 0) return null;
  const label = titleWith(t("subtitles.title"), "viewer", "subtitles");
  return (
    <MenuButton
      variant="plain"
      icon="subtitles"
      iconOnly
      align="end"
      aria-label={label}
      title={label}
      items={subtitles.choices()}
      onSelect={subtitles.choose}
    />
  );
}

/** The bar, on the state of the player. */
export function VideoBar(): JSX.Element {
  const at = formatPlace(player.at.value * 1000);
  const length = player.length.value > 0 ? formatLength(player.length.value * 1000) : "";
  const full = v.fullScreen.value;
  return (
    <PlayerBar
      playing={player.playing.value}
      at={player.at.value}
      length={player.length.value}
      atText={at}
      lengthText={length}
      placeText={length === "" ? at : t("player.placeOf", { at, length })}
      volume={player.volume()}
      volumeText={formatPercent(player.muted.value ? 0 : player.volume() / 100)}
      muted={player.muted.value}
      fullScreen={full}
      floating={full}
      labels={labels()}
      onToggle={player.toggle}
      onSeek={player.seek}
      onStep={player.seekBy}
      onMute={player.toggleMute}
      onVolume={player.setVolume}
      onFullScreen={() => v.setFullScreen(!full)}
    >
      <SubtitlesButton />
    </PlayerBar>
  );
}
