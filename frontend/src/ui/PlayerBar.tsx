import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx } from "./cx";
import type { IconName } from "./Icon";
import { Slider } from "./Slider";

/** The bar's texts, each button's with its key. */
export interface PlayerLabels {
  play: string;
  pause: string;
  mute: string;
  unmute: string;
  fullScreen: string;
  leaveFullScreen: string;
  /** Names the slider of the place. */
  place: string;
  /** Names the slider of the sound. */
  volume: string;
}

export interface PlayerBarProps {
  playing: boolean;
  /** The place and the length, in seconds; the slider is disabled while the length is 0. */
  at: number;
  length: number;
  /** The two as the language writes them, "3:42" and "24:10". */
  atText: string;
  lengthText: string;
  /** Says the place for a screen reader, "3:42 of 24:10". */
  placeText: string;
  /** 0 to 100. */
  volume: number;
  /** Says the level, "80 %". */
  volumeText: string;
  muted: boolean;
  fullScreen: boolean;
  /** Over the picture, in full screen: lifted as a menu is. */
  floating?: boolean;
  labels: PlayerLabels;
  onToggle: () => void;
  /** The place asked for, in seconds. */
  onSeek: (to: number) => void;
  /** One step back or on, asked by an arrow key on the slider of the place. */
  onStep: (by: -1 | 1) => void;
  onMute: () => void;
  onVolume: (to: number) => void;
  onFullScreen: () => void;
  /** Between the sound and full screen: the subtitles' button. */
  children?: ComponentChildren;
}

const STEPS: Readonly<Record<string, -1 | 1>> = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 };

/** A slider or a button let go by the pointer gives the focus back: the arrow keys are the screen's again, and Space plays instead of pressing the button once more. */
export function letGo(event: PointerEvent): void {
  const { target } = event;
  if (target instanceof Element) target.closest<HTMLElement>("input, button")?.blur();
}

export interface ToolProps {
  icon: IconName;
  label: string;
  onClick: () => void;
}

/** A button of the bar: its icon alone, its label as the tooltip too. */
function Tool({ icon, label, onClick }: ToolProps): JSX.Element {
  return <Button variant="plain" icon={icon} iconOnly aria-label={label} title={label} onClick={onClick} />;
}

/** The bar under a video or over it in full screen: Play or Pause, the place between the times, the sound, full screen. */
export function PlayerBar({ labels, onToggle, onStep, floating = false, ...p }: PlayerBarProps): JSX.Element {
  // Space plays from a slider too, and an arrow on the place steps by seconds, not by the slider's own step.
  const onPlaceKey = (event: KeyboardEvent): void => {
    const by = STEPS[event.key];
    if (event.ctrlKey || event.altKey || by === undefined) return;
    event.preventDefault();
    onStep(by);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.key !== " " || !(event.target instanceof HTMLInputElement)) return;
    event.preventDefault();
    onToggle();
  };
  return (
    <div class={cx("ap-player", floating && "ap-player--floating")} onKeyDown={onKeyDown} onPointerUp={letGo}>
      <Tool icon={p.playing ? "pause" : "play"} label={p.playing ? labels.pause : labels.play} onClick={onToggle} />
      <span class="ap-player__time">{p.atText}</span>
      <div class="ap-player__place" onKeyDown={onPlaceKey}>
        <Slider
          fill
          aria-label={labels.place}
          value={p.at}
          max={p.length > 0 ? p.length : 1}
          step={0.1}
          valueText={p.placeText}
          disabled={p.length === 0}
          onChange={p.onSeek}
        />
      </div>
      <span class="ap-player__time">{p.lengthText}</span>
      <Tool
        icon={p.muted ? "speaker-off" : "speaker"}
        label={p.muted ? labels.unmute : labels.mute}
        onClick={p.onMute}
      />
      <Slider
        aria-label={labels.volume}
        value={p.muted ? 0 : p.volume}
        valueText={p.volumeText}
        onChange={p.onVolume}
      />
      {p.children}
      <Tool
        icon={p.fullScreen ? "exit-full-screen" : "full-screen"}
        label={p.fullScreen ? labels.leaveFullScreen : labels.fullScreen}
        onClick={p.onFullScreen}
      />
    </div>
  );
}
