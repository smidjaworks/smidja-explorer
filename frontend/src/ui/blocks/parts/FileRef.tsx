import type { JSX } from "preact";
import { GridTile } from "../../GridTile";
import type { FileInfo } from "../host";

/** The height of a file's thumbnail beside its name in a row: the thumb-xs token. */
export const THUMB_XS = 24;

export interface FileRefProps {
  file: FileInfo;
  /** Its name after the thumbnail; left out where the row says it. */
  named?: boolean;
}

/** A file of the library in a row: its thumbnail at thumb-xs and its name. */
export function FileRef({ file, named = true }: FileRefProps): JSX.Element {
  return (
    <span class="xb-ref">
      <span class="xb-ref__thumb">
        <GridTile height={THUMB_XS} {...(file.src ? { src: file.src } : {})} alt="" />
      </span>
      {named ? <span class="xb-ref__name">{file.name}</span> : null}
    </span>
  );
}
