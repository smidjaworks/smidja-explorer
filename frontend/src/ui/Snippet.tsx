import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { Button } from "./Button";

/** How long the button says Copied after a press. */
const COPIED_MS = 2000;

export interface SnippetProps {
  /** The text, exactly as it is copied: a path, a command, a client's settings. */
  children: string;
  /** Above the well: "Claude Desktop", "Claude Code". */
  label?: string;
  /** Names the text when it has no label. */
  "aria-label"?: string;
  /** The button's word. */
  copyLabel: string;
  /** The button's word for two seconds after a copy, with the check icon. */
  copiedLabel: string;
  /** The screen copies the text (Go writes the clipboard); a copy that failed is the screen's to say. */
  onCopy: () => void;
}

/** Text to copy as it is, mono on raised, kept whole, with one Copy button that says Copied for two seconds. */
export function Snippet({
  children,
  label,
  "aria-label": ariaLabel,
  copyLabel,
  copiedLabel,
  onCopy,
}: SnippetProps): JSX.Element {
  const [copied, setCopied] = useState<boolean>(false);
  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), COPIED_MS);
    return () => clearTimeout(timer);
  }, [copied]);
  const copy = (): void => {
    onCopy();
    setCopied(true);
  };
  return (
    <div class="ap-snippet">
      {label !== undefined ? <span class="ap-snippet__label">{label}</span> : null}
      <div class="ap-snippet__well">
        <pre class="ap-snippet__text ap-ring-inset" role="group" tabIndex={0} aria-label={label ?? ariaLabel}>
          {children}
        </pre>
        <span class="ap-snippet__copy">
          <Button size="xs" variant="quiet" {...(copied ? { icon: "check" as const } : {})} onClick={copy}>
            {copied ? copiedLabel : copyLabel}
          </Button>
        </span>
      </div>
    </div>
  );
}
