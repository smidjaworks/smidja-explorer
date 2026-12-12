// The page that compares the story section's layouts: the viewer's theme as the design system's, the switcher's
// choice kept in the address, and the little script the List, Sticky and Cards alternatives use. Each works without it.
"use strict";
{
  const root = document.documentElement;
  const theme = () => {
    const to = { light: "paper", dark: "graphite" }[root.getAttribute("data-theme")];
    if (to) root.setAttribute("data-theme", to);
  };
  theme();
  const themeWatch = new MutationObserver(theme);
  themeWatch.observe(root, { attributes: true, attributeFilter: ["data-theme"] });
}

// The switcher: the choice follows the address, and the address the choice. Past the notes, a change goes back to
// them, so each alternative is met from its beginning.
function switcher() {
  const picks = [...document.querySelectorAll(".rv-pick input")];
  const notes = document.querySelector(".rv-notes");
  const bar = document.querySelector(".rv-pick");
  const toNotes = () => {
    const top = notes.getBoundingClientRect().top - bar.offsetHeight;
    if (top < 0) scrollBy({ top, behavior: "instant" });
  };
  const fromAddress = () => {
    const pick = picks.find((p) => p.value === location.hash.slice(1));
    if (!pick || pick.checked) return;
    pick.checked = true;
    toNotes();
  };
  for (const p of picks) {
    p.addEventListener("change", () => {
      history.replaceState(null, "", "#" + p.value);
      toNotes();
    });
    p.addEventListener("click", () => dispatchEvent(new CustomEvent("pick", { detail: p.value })));
  }
  addEventListener("hashchange", fromAddress);
  fromAddress();
  const row = document.querySelector(".rv-pick__row");
  const chosen = picks.find((p) => p.checked).parentElement;
  row.scrollLeft = chosen.offsetLeft + chosen.offsetWidth / 2 - row.clientWidth / 2;
}

// List: beside the picture one of the four is always open; on a phone they fold freely.
function list() {
  const wide = matchMedia("(min-width: 901px)");
  for (const s of document.querySelectorAll(".opt-list summary")) {
    s.addEventListener("click", (e) => {
      if (wide.matches && s.parentElement.open) e.preventDefault();
    });
  }
}

// Sticky: the step level with the middle of the picture has its picture shown. Not the middle of the window: in a
// tall one the picture stands above it at first, and the words of step 1 would get the picture of step 2.
function sticky(box) {
  const steps = [...box.querySelectorAll(".opt-step")];
  const shots = [...box.querySelectorAll(".opt-stage > .opt-shot")];
  const stage = box.querySelector(".opt-stage");
  let queued = false;
  const draw = () => {
    queued = false;
    const r = stage.getBoundingClientRect();
    if (!r.height) return;
    const middle = r.top + r.height / 2;
    const below = steps.findIndex((s) => s.getBoundingClientRect().bottom > middle);
    const at = below < 0 ? steps.length - 1 : below;
    for (const set of [steps, shots]) set.forEach((s, i) => s.classList.toggle("is-current", i === at));
  };
  const soon = () => {
    if (!queued) requestAnimationFrame(draw);
    queued = true;
  };
  addEventListener("scroll", soon, { passive: true });
  const size = new ResizeObserver(soon);
  size.observe(box);
}

// Cards: the arrows and the arrow keys move one card; the row itself is the browser's own scroller.
function cards(box) {
  const still = matchMedia("(prefers-reduced-motion: reduce)");
  const row = box.querySelector(".opt-cards__row");
  const all = [...row.children];
  const place = box.querySelector(".opt-cards__place");
  const prev = box.querySelector("[data-prev]");
  const next = box.querySelector("[data-next]");
  const start = (c) => c.offsetLeft - all[0].offsetLeft;
  const at = () => {
    if (row.scrollLeft + row.clientWidth >= row.scrollWidth - 2) return all.length - 1;
    const off = all.map((c) => Math.abs(start(c) - row.scrollLeft));
    return off.indexOf(Math.min(...off));
  };
  const draw = () => {
    const i = at();
    place.textContent = `${i + 1} of ${all.length}`;
    prev.setAttribute("aria-disabled", String(i === 0));
    next.setAttribute("aria-disabled", String(i === all.length - 1));
  };
  const go = (by) => {
    const i = Math.max(0, Math.min(all.length - 1, at() + by));
    row.scrollTo({ left: start(all[i]), behavior: still.matches ? "instant" : "smooth" });
  };
  prev.addEventListener("click", () => go(-1));
  next.addEventListener("click", () => go(1));
  row.addEventListener("keydown", (e) => {
    const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (!by || e.target !== row) return;
    e.preventDefault();
    go(by);
  });
  row.addEventListener("scroll", draw, { passive: true });
  const size = new ResizeObserver(draw);
  size.observe(row);
  box.querySelector(".opt-cards__nav").hidden = false;
}

document.addEventListener("DOMContentLoaded", () => {
  switcher();
  list();
  document.querySelectorAll("[data-sticky]").forEach(sticky);
  document.querySelectorAll("[data-cards]").forEach(cards);
});
