// The Grid with movement: Live, Open and Settle. Time, the pointer and the keyboard move things, never the place of the
// scroll: coming into view only lets a tile start. Under reduced motion, and without this script, all three are the Grid.
"use strict";

const reduced = matchMedia("(prefers-reduced-motion: reduce)");
const moves = () => !reduced.matches;
const markMoves = () => document.documentElement.classList.toggle("mv-on", moves());
markMoves();

// Where the whole screenshot stands in its frame, as a transform of the crop: for Open and Settle.
function measureWhole(tile) {
  const frame = tile.querySelector(".ap-figure__frame");
  const style = getComputedStyle(tile.querySelector(".opt-shot"));
  const [x, y, scale] = ["--gx", "--gy", "--gs"].map((n) => parseFloat(style.getPropertyValue(n)));
  const fit = Math.min(frame.clientWidth / 1440, frame.clientHeight / 900) * 0.94;
  const left = (frame.clientWidth - 1440 * fit) / 2 + x * scale;
  const top = (frame.clientHeight - 900 * fit) / 2 + y * scale;
  tile.style.setProperty("--mv-whole", `translate(${left}px, ${top}px) scale(${fit / scale})`);
}

function keepWhole(grid) {
  const tiles = [...grid.children];
  const size = new ResizeObserver(() => tiles.forEach(measureWhole));
  size.observe(grid);
  return tiles;
}

// The light at the edge follows the pointer.
function light(tile) {
  const dot = tile.querySelector(".mv-light i");
  tile.addEventListener("pointermove", (e) => {
    if (e.pointerType !== "mouse" || !moves()) return;
    const r = tile.getBoundingClientRect();
    dot.style.transform = `translate(${e.clientX - r.left}px, ${e.clientY - r.top}px)`;
  });
}

// Open: the crop opens to the whole app under the pointer and on the keyboard's focus.
function open(grid) {
  for (const tile of keepWhole(grid)) {
    light(tile);
    let over = false;
    const draw = () => tile.classList.toggle("is-whole", over || tile.querySelector("a:focus-visible") !== null);
    tile.addEventListener("pointerenter", (e) => {
      over = e.pointerType === "mouse";
      draw();
    });
    tile.addEventListener("pointerleave", () => {
      over = false;
      draw();
    });
    tile.addEventListener("focusin", draw);
    tile.addEventListener("focusout", () => requestAnimationFrame(draw));
  }
}

// Settle: each picture is the whole app until it is first seen, then moves into its crop, one after another.
function settle(grid) {
  const tiles = keepWhole(grid);
  const seen = new IntersectionObserver(
    (es) => {
      es.filter((e) => e.isIntersecting).forEach((e, i) => {
        seen.unobserve(e.target);
        const tile = e.target.closest(".opt-tile");
        tile.style.setProperty("--mv-wait", `${450 + i * 220}ms`);
        tile.classList.remove("is-whole");
      });
    },
    { threshold: 0.5 },
  );
  const reset = () => {
    grid.classList.add("is-reset");
    seen.disconnect();
    for (const tile of tiles) tile.classList.add("is-whole");
    void grid.offsetWidth;
    grid.classList.remove("is-reset");
    for (const tile of tiles) seen.observe(tile.querySelector(".opt-shot"));
  };
  addEventListener("pick", (e) => {
    if (e.detail === "grid-settle") reset();
  });
  reset();
}

// Lays a scene's pictures out, so many columns across the area. All of them keep their places in rows of `row`, so a
// larger size only moves the last columns out at the right; the ones a search shows gather in the middle, the rest fade.
const GAP = 6;
function lay(scene, columns, { shown = null, row = columns, up = 0 } = {}) {
  const area = scene.querySelector(".mv-area");
  const all = [...area.children];
  const side = parseFloat(getComputedStyle(scene).paddingLeft);
  const width = area.clientWidth - side;
  if (width <= 0) return;
  const base = (width - GAP) / 3;
  const rows = shown ? Math.ceil(shown.length / columns) : 1;
  const height = area.clientHeight - side;
  const cell = Math.min((width - GAP * (columns - 1)) / columns, (height - GAP * (rows - 1)) / rows);
  area.style.setProperty("--mv-cell", `${base}px`);
  const order = shown || all.map((_, i) => i);
  const middle = (room, n) => (shown ? (room - n * (cell + GAP) + GAP) / 2 : 0);
  const left = side + middle(width, columns);
  const top = middle(height, rows);
  all.forEach((thumb, i) => {
    const at = order.indexOf(i);
    thumb.style.opacity = at < 0 ? "0" : "1";
    if (at < 0) return;
    const x = left + (at % row) * (cell + GAP);
    const y = top + (Math.floor(at / row) - up) * (cell + GAP);
    thumb.style.transform = `translate(${x}px, ${y}px) scale(${cell / base})`;
  });
}

const roomy = (scene) => scene.clientWidth > 560;
const small = (scene) => (roomy(scene) ? 8 : 6);

// Each scene's steps: how long each is shown, and what script draws of it; the rest is motion.css by data-s. The
// first is how it waits, the last how it stays.
const SCENES = {
  browse: {
    times: [500, 1500, 1500, 1200],
    draw: (scene, s) => {
      const row = small(scene);
      lay(scene, s === 0 ? row : row === 8 ? 5 : 3, { row, up: [0, 0, 1, 1][s] });
    },
  },
  review: { times: [900, 1300, 250, 1500], draw: () => {} },
  search: {
    // "horse", then "-race": the demo library's own pictures with those tags.
    times: [400, 1500, 1800],
    type: ["", "horse", "horse -race"],
    draw: (scene, s) => {
      const found = [null, [0, 4, 5, 6, 7], [0, 5, 6]][s];
      const columns = found ? Math.min(found.length, scene.clientWidth > 400 ? 5 : 3) : small(scene);
      lay(scene, columns, { shown: found });
      scene.querySelector(".mv-found").textContent = found ? `${found.length} of 24 pictures` : "24 pictures";
    },
  },
  copies: { times: [600, 1100, 1500, 1200], draw: () => {} },
};

// One scene: play() goes through its steps from the first and calls done at the end; stop() leaves it at the last.
function player(scene) {
  const plan = SCENES[scene.dataset.scene];
  const last = plan.times.length - 1;
  const typed = scene.querySelector(".mv-typed");
  let timer = 0;
  let at = 0;
  const show = (s) => {
    at = s;
    scene.dataset.s = s;
    if (typed) typed.textContent = plan.type[s];
    plan.draw(scene, s);
  };
  const type = (s, then) => {
    const from = plan.type[s - 1].length;
    let n = from;
    const key = () => {
      typed.textContent = plan.type[s].slice(0, ++n);
      timer = n < plan.type[s].length ? setTimeout(key, 110) : setTimeout(then, 250);
    };
    key();
  };
  const step = (s, done) => {
    const next = () => {
      show(s);
      timer = setTimeout(() => (s === last ? done() : step(s + 1, done)), plan.times[s]);
    };
    if (typed && s > 0) type(s, next);
    else next();
  };
  const size = new ResizeObserver(() => {
    scene.classList.add("is-reset");
    plan.draw(scene, at);
    void scene.offsetWidth;
    scene.classList.remove("is-reset");
  });
  size.observe(scene);
  show(0);
  return {
    play(done) {
      clearTimeout(timer);
      step(0, done);
    },
    stop() {
      clearTimeout(timer);
      show(last);
    },
    rewind() {
      clearTimeout(timer);
      show(0);
    },
  };
}

// A scene's pictures, asked for at once and come, or given up on after some seconds: none plays over empty places.
function pictures(scene) {
  const come = [...scene.querySelectorAll("img")].map((img) => {
    img.loading = "eager";
    return img.decode().catch(() => {});
  });
  return Promise.race([Promise.all(come), new Promise((done) => setTimeout(done, 5000))]);
}

// Live: one scene at a time, each once by itself when it is in view. Then they rest; the pointer or the keyboard on a
// tile plays it again, as does the button, which pauses while something plays.
function live(grid) {
  const tiles = [...grid.children];
  const button = grid.parentElement.querySelector(".mv-toggle");
  const players = tiles.map((t) => player(t.querySelector(".mv-scene")));
  const inView = new Set();
  const ready = new Set();
  const played = new Set();
  let now = -1;
  let paused = false;
  let wait = 0;

  const label = () => {
    const resting = paused || (now < 0 && played.size === tiles.length);
    button.classList.toggle("is-resting", resting);
    button.classList.toggle("is-idle", !resting && now < 0);
    button.querySelector("span").textContent = !resting
      ? "Pause"
      : played.size === tiles.length
        ? "Play again"
        : "Play";
  };
  const start = (i) => {
    if (now >= 0 && now !== i) {
      players[now].stop();
      played.add(now);
    }
    now = i;
    players[i].play(() => {
      played.add(i);
      now = -1;
      next();
    });
    label();
  };
  const next = () => {
    label();
    if (paused || now >= 0 || document.hidden || !moves()) return;
    const i = tiles.findIndex((_, k) => inView.has(k) && ready.has(k) && !played.has(k));
    if (i >= 0) start(i);
  };
  const halt = () => {
    if (now >= 0) players[now].rewind();
    now = -1;
  };
  const again = () => {
    played.clear();
    players.forEach((p) => p.rewind());
  };

  const seen = new IntersectionObserver(
    (es) => {
      for (const e of es) {
        const i = tiles.indexOf(e.target.closest(".opt-tile"));
        if (e.isIntersecting && !inView.has(i)) {
          pictures(tiles[i].querySelector(".mv-scene")).then(() => {
            ready.add(i);
            next();
          });
        }
        if (e.isIntersecting) inView.add(i);
        else inView.delete(i);
        if (!e.isIntersecting && i === now) halt();
      }
      next();
    },
    { threshold: 0.7 },
  );
  tiles.forEach((tile, i) => {
    light(tile);
    seen.observe(tile.querySelector(".opt-shot"));
    const ask = () => {
      clearTimeout(wait);
      wait = setTimeout(() => {
        if (!paused && moves() && now !== i && played.has(i)) start(i);
      }, 180);
    };
    tile.addEventListener("pointerenter", (e) => {
      if (e.pointerType === "mouse") ask();
    });
    tile.addEventListener("pointerleave", () => clearTimeout(wait));
    tile.addEventListener("focusin", (e) => {
      if (e.target.matches(":focus-visible")) ask();
    });
  });
  button.addEventListener("click", () => {
    if (!button.classList.contains("is-resting")) {
      paused = true;
      if (now >= 0) {
        players[now].stop();
        played.add(now);
      }
      now = -1;
      label();
      return;
    }
    paused = false;
    if (played.size === tiles.length) again();
    next();
  });
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) halt();
    else next();
  });
  reduced.addEventListener("change", () => {
    if (moves()) next();
    else halt();
  });
  label();
}

reduced.addEventListener("change", markMoves);
document.addEventListener("DOMContentLoaded", () => {
  document.querySelectorAll("[data-open]").forEach(open);
  document.querySelectorAll("[data-settle]").forEach(settle);
  document.querySelectorAll("[data-live]").forEach(live);
});
