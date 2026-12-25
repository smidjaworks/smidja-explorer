// A picture seen whole over the window, as the site's screenshots are: a
// native modal like the Dialog, its head a title, Fit and 100% (the viewer's
// words and keys) and Close; under it the stage. Fit shows the whole picture,
// never past its own size; 100% its pixels, the stage scrolling and a drag
// moving it. A press on the picture turns between the two. Escape, Close or a
// press on the ground outside puts it away.

import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Button } from "./Button";
import { useControlled } from "./controlled";
import { cx, has } from "./cx";
import { useModal } from "./Dialog";
import { takeFocus } from "./focus";
import { SegmentedControl } from "./SegmentedControl";

export interface LightboxProps {
  /** The picture, from the app's own route. */
  src: string;
  /** What the picture shows: its name for a screen reader, and the title when none is given. */
  alt: string;
  /** The picture's own width in pixels: its size at 100%. */
  width: number;
  /** The picture's own height in pixels. */
  height: number;
  /** In the head: the place's heading. Default alt. */
  title?: string;
  /** Under the picture in mute. */
  caption?: string;
  /** At its own size rather than fitted. Leave out to let it keep its own state; it opens fitted. */
  actual?: boolean;
  onActual?: (actual: boolean) => void;
  /** The first segment, as the viewer's: Fit. */
  fitLabel: string;
  /** The second segment, as the viewer's: 100%. */
  actualLabel: string;
  /** Names the segments: Size of the picture. */
  sizeLabel: string;
  /** Names the close button and is its tooltip. */
  closeLabel: string;
  /** Close, Escape, or a press on the ground around it. The parent takes it away. */
  onClose: () => void;
}

/** Where a drag on the stage started: the pointer and the stage's scroll, and whether it has moved yet. */
interface Drag {
  x: number;
  y: number;
  left: number;
  top: number;
  moved: boolean;
}

/** What the stage does with the pointer at 100%: a drag scrolls it; a press that did not move turns the size. */
interface Panning {
  panning: boolean;
  onMouseDown: (e: MouseEvent) => void;
  onMouseMove: (e: MouseEvent) => void;
  onMouseUp: () => void;
  onClick: () => void;
}

/** A drag that moves the picture at 100%, and a press that turns between Fit and 100% unless it was a drag. */
function usePanning(stage: RefObject<HTMLDivElement | null>, actual: boolean, turn: () => void): Panning {
  const drag = useRef<Drag | null>(null);
  const moved = useRef(false);
  const [panning, setPanning] = useState(false);
  const onMouseDown = (e: MouseEvent): void => {
    const el = stage.current;
    moved.current = false; // also of a drag let go elsewhere, whose click never came here
    if (!actual || e.button !== 0 || !el) return;
    drag.current = { x: e.clientX, y: e.clientY, left: el.scrollLeft, top: el.scrollTop, moved: false };
  };
  const onMouseMove = (e: MouseEvent): void => {
    const d = drag.current;
    const el = stage.current;
    if (!d || !el) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (Math.abs(dx) + Math.abs(dy) > 3) {
      moved.current = true;
      setPanning(true);
    }
    el.scrollLeft = d.left - dx;
    el.scrollTop = d.top - dy;
  };
  const onMouseUp = (): void => {
    drag.current = null;
    setPanning(false);
  };
  const onClick = (): void => {
    if (moved.current) moved.current = false;
    else turn();
  };
  return { panning, onMouseDown, onMouseMove, onMouseUp, onClick };
}

/** The keys of the open lightbox: F is Fit, 1 is 100%; Enter or Space on the stage turns between them. */
function lightboxKey(e: KeyboardEvent, setActual: (actual: boolean) => void, actual: boolean): void {
  const onStage = e.target instanceof Element && e.target.classList.contains("ap-lightbox__stage");
  if (e.key === "f" || e.key === "F") setActual(false);
  else if (e.key === "1") setActual(true);
  else if (onStage && (e.key === "Enter" || e.key === " ")) {
    e.preventDefault();
    setActual(!actual);
  } else return;
  e.stopPropagation();
}

export interface LightboxHeadProps {
  title: string;
  actual: boolean;
  onActual: (actual: boolean) => void;
  labels: { fit: string; actual: string; size: string; close: string };
  onClose: () => void;
}

/** The lightbox's head: the title, Fit and 100%, and Close. */
function LightboxHead({ title, actual, onActual, labels, onClose }: LightboxHeadProps): JSX.Element {
  return (
    <div class="ap-lightbox__head">
      <span class="ap-lightbox__title">{title}</span>
      <SegmentedControl<"fit" | "actual">
        options={[
          { value: "fit", label: labels.fit },
          { value: "actual", label: labels.actual },
        ]}
        value={actual ? "actual" : "fit"}
        onChange={(v) => onActual(v === "actual")}
        aria-label={labels.size}
      />
      <Button variant="plain" icon="close" iconOnly aria-label={labels.close} title={labels.close} onClick={onClose} />
    </div>
  );
}

/** What puts the lightbox away beside its Close. */
interface Closers {
  escape: (e: Event) => void;
  press: (e: MouseEvent) => void;
  outside: (e: MouseEvent) => void;
}

/**
 * Escape (the dialog's cancel event, kept from closing it by itself) and a
 * press on the ground around the box (the dialog element itself, its
 * ::backdrop). The press must start there too: a drag of the picture let go
 * on the ground is a click on the dialog as well.
 */
function useClosers(onClose: () => void): Closers {
  const onGround = useRef(false);
  return {
    press: (e) => {
      onGround.current = e.target === e.currentTarget;
    },
    escape: (e) => {
      e.preventDefault();
      onClose();
    },
    outside: (e) => {
      if (onGround.current && e.target === e.currentTarget) onClose();
    },
  };
}

/** A picture seen whole over the window: fitted, or at its own size and moved by dragging; Escape closes it. */
export function Lightbox({
  src,
  alt,
  width,
  height,
  title,
  caption,
  actual,
  onActual,
  fitLabel,
  actualLabel,
  sizeLabel,
  closeLabel,
  onClose,
}: LightboxProps): JSX.Element {
  const dialog = useModal();
  const stage = useRef<HTMLDivElement>(null);
  const [full, setFull] = useControlled(actual, false, onActual);
  const pan = usePanning(stage, full, () => setFull(!full));
  useLayoutEffect(() => {
    takeFocus(stage.current);
  }, []);
  const { escape, press, outside } = useClosers(onClose);
  return (
    <dialog
      ref={dialog}
      class="ap-lightbox"
      aria-label={title ?? alt}
      onCancel={escape}
      onMouseDown={press}
      onClick={outside}
      onKeyDown={(e) => lightboxKey(e, setFull, full)}
    >
      <LightboxHead
        title={title ?? alt}
        actual={full}
        onActual={setFull}
        labels={{ fit: fitLabel, actual: actualLabel, size: sizeLabel, close: closeLabel }}
        onClose={onClose}
      />
      <div
        ref={stage}
        class={cx("ap-lightbox__stage", full && "is-actual", pan.panning && "is-panning")}
        tabIndex={0}
        aria-label={alt}
        onMouseDown={pan.onMouseDown}
        onMouseMove={pan.onMouseMove}
        onMouseUp={pan.onMouseUp}
        onMouseLeave={pan.onMouseUp}
        onClick={pan.onClick}
      >
        <img src={src} alt={alt} class="ap-lightbox__img" draggable={false} {...(full ? { width, height } : {})} />
      </div>
      {has(caption) ? <span class="ap-lightbox__caption">{caption}</span> : null}
    </dialog>
  );
}
