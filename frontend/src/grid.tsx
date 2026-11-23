// A grid that draws only the rows on screen, so a folder of 150,000 files
// costs the same as one of 50. Cells have a fixed size; the scroll height is
// set by an empty spacer.

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { fileUrl } from "./api";
import { generation, ids, need, reveal, row, rowsVersion } from "./state";

const CELL = 168; // tile width with its gap
const ROW = 196; // tile height with its name and gap
const EXTRA = 2; // rows drawn above and below the screen

export function Grid() {
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  const [height, setHeight] = useState(0);
  const [top, setTop] = useState(0);

  useLayoutEffect(() => {
    const el = box.current!;
    const measure = () => {
      setWidth(el.clientWidth);
      setHeight(el.clientHeight);
    };
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, []);

  const list = ids.value;
  rowsVersion.value; // draw again when rows arrive

  // A new folder starts at its top.
  useEffect(() => {
    box.current!.scrollTop = 0;
    setTop(0);
  }, [list]);

  const cols = Math.max(1, Math.floor(width / CELL));
  const rowCount = Math.ceil(list.length / cols);
  const first = Math.max(0, Math.floor(top / ROW) - EXTRA);
  const last = Math.min(rowCount, Math.ceil((top + height) / ROW) + EXTRA);
  const shown = list.slice(first * cols, last * cols);

  // The generation is a dependency: the same folder opened again has the same
  // IDs but none of its rows.
  useEffect(() => need(shown), [shown.join(","), generation.value]);

  return (
    <div class="grid" ref={box} onScroll={(e) => setTop(e.currentTarget.scrollTop)}>
      <div style={{ height: `${rowCount * ROW}px` }}>
        <div
          class="grid-rows"
          style={{ transform: `translateY(${first * ROW}px)`, gridTemplateColumns: `repeat(${cols}, ${CELL - 16}px)` }}
        >
          {shown.map((id) => (
            <Tile key={id} id={id} />
          ))}
        </div>
      </div>
    </div>
  );
}

function Tile({ id }: { id: number }) {
  const r = row(id);
  if (!r) return <div class="tile" />;
  const drawable = r.kind === "image" && !r.previewed;
  const ext = r.name.includes(".") ? r.name.slice(r.name.lastIndexOf(".") + 1) : r.kind;
  return (
    <div class="tile" title={r.name} onDblClick={() => reveal(id)}>
      <div class="tile-pic">
        {drawable ? (
          <img src={fileUrl(id)} loading="lazy" decoding="async" draggable={false} alt="" />
        ) : (
          <span class="tile-ext">{ext}</span>
        )}
      </div>
      <div class="tile-name">{r.name}</div>
    </div>
  );
}
