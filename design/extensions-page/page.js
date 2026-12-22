// The extensions page: the catalogue of blocks (drawn by blocks.js), the manifest's tables,
// and the sample extension's replies played back. Every value is escaped before it joins the markup.
{
  const { esc, icon, ICONS, json, tone, svgData, MAP_SVG, FILES, renderBlocks, renderPlace } = window.SmidjaBlocks;

  // ---- The sample's manifest (smidja-extensions, samples/explorer/source-lookup/extension.json) --------
  const MANIFEST = {
    "$schema": "https://smidja.app/schema/extension-1.json",
    "protocol": [
      1
    ],
    "id": "source-lookup",
    "version": "0.1.0",
    "name": "%name%",
    "about": "%about%",
    "icon": "search",
    "permissions": [
      "file.facts",
      "file.md5",
      "file.sources",
      "file.thumbnail",
      "sources.claim",
      "ui.viewer",
      "ui.command"
    ],
    "declaresHosts": [
      "saucenao.com"
    ],
    "hooks": [
      "source.find",
      "view",
      "action",
      "canvas.call"
    ],
    "commands": [
      {
        "id": "find-source",
        "scope": "files",
        "label": "%command.find-source%",
        "max": 50,
        "hook": "source.find"
      }
    ],
    "places": [
      {
        "id": "source",
        "in": "viewer",
        "title": "%place.source%",
        "kinds": [
          "image"
        ]
      }
    ],
    "components": [
      {
        "id": "compare",
        "entry": "ui/compare/index.html",
        "height": 420
      }
    ],
    "sourceFind": {
      "onDemand": true,
      "background": false,
      "perMinute": 6
    },
    "concurrency": 1,
    "run": {
      "runtime": "node",
      "requires": ">=18",
      "entry": "server.mjs",
      "args": [
        "--port",
        "{port}"
      ],
      "idleAfterMinutes": 10
    }
  };
  const LOCALE_EN = {
    "name": "Source lookup",
    "about": "Looks pictures up on SauceNAO and suggests their post and artist. Without an API key it answers with made-up matches, for trying it out.",
    "command.find-source": "Find source online",
    "place.source": "Source lookup",
    "view.none": "Not looked up yet",
    "view.demo": "Without an API key the matches are made up.",
    "view.sends": "Looking up sends this picture's thumbnail to SauceNAO.",
    "view.find": "Find source",
    "view.again": "Look up again",
    "view.found": "{n} possible sources.",
    "view.use": "Use this source",
    "view.compare": "Compare",
    "view.back": "Back to the matches",
    "view.saved": "Source saved: {title}.",
    "view.gone": "That match is gone; look it up again.",
    "view.unknown": "Unknown action."
  };

  const PERMISSIONS = [
    ["file.facts", "The public file shape: path inside its library folder, name, kind, size, dates, width, height, tags", "Always given"],
    ["file.md5", "The MD5", "Ticked"],
    ["file.sources", "The recorded origin, the settled sources, the sidecars' facts", "Ticked"],
    ["file.metadata", "EXIF, XMP, IPTC, PNG text, without the place", "Ticked"],
    ["file.location", "The position and the place's names", "Unticked"],
    ["file.description, file.note", "The local model's description; your note", "Ticked"],
    ["file.thumbnail", "The stored thumbnail, 512 px", "Ticked"],
    ["file.preview", "A preview up to 2048 px", "Ticked"],
    ["file.path", "The full path; the tool reads the file itself", "Unticked"],
    ["file.bytes", "The original, one file a call", "Unticked, with a warning"],
    ["library.read", "Search, tags, similar, a file's detail, for a canvas", "Ticked"],
    ["sources.claim", "Source claims kept as the extension's results", "Ticked"],
    ["tags.add, tags.remove", "Tags the library has, as one step of undo", "Ticked"],
    ["tags.suggest (later)", "Raw tags as evidence for the merge", "Ticked"],
    ["files.create (later)", "A new file beside the original, never over one", "Unticked"],
    ["ui.viewer, ui.tab, ui.command, ui.settings", "Its places and commands", "Ticked"],
    ["events.files, events.tags", "The library's events", "Ticked"],
  ];

  // ---- The catalogue ---------------------------------------------------------------------------
  const CATALOGUE = [
    { type: "heading", by: "Heading", vary: "level 1 or 2, set by the place; a count at its end", block: {"type": "heading", "text": "Possible sources", "count": "2"} },
    { type: "text", by: "the article's type", vary: "markdown: bold, italic, code, lists, https links; muted for a note", block: {"type": "text", "markdown": true, "text": "Found on **pixiv**.\n- The best match is `91 %`.\n- [See the post](https://www.pixiv.net/artworks/9789035)"} },
    { type: "snippet", by: "Snippet", vary: "a label over it; Copy that says Copied", block: {"type": "snippet", "label": "Post address", "text": "https://www.pixiv.net/artworks/9789035"} },
    { type: "fields", by: "PropertyList", vary: "copy, mono, link; long values clamped with Show all", block: {"type": "fields", "items": [{"label": "Artist", "value": "example_artist"}, {"label": "Post", "value": "9789035", "mono": true, "copy": true, "link": "https://www.pixiv.net/artworks/9789035"}]} },
    { type: "facts", by: "Facts", vary: "1 to 4 columns, fewer where narrow; a tone per value", block: {"type": "facts", "items": [{"label": "Looked up", "value": "1,204"}, {"label": "Found", "value": "887", "note": "74 %"}, {"label": "Failed", "value": "12", "tone": "warning"}]} },
    { type: "status", by: "Status", vary: "tone info, success, warning, error or idle; a detail and one small action", block: {"type": "status", "tone": "success", "text": "Signed in", "detail": "as example_artist"} },
    { type: "notice", by: "Banner", vary: "tone info, success, warning or error; one action; at most three a view", block: {"type": "notice", "tone": "warning", "text": "SauceNAO's daily limit is reached; the rest wait until tomorrow.", "action": {"id": "limits", "label": "See the limits", "variant": "plain"}} },
    { type: "progress", by: "Progress", vary: "value 0 to 1, or null while unknown; Stop beside it", block: {"type": "progress", "value": 0.42, "text": "21 of 50 pictures looked up", "cancel": {"id": "stop", "label": "Stop"}} },
    { type: "empty", by: "EmptyState", vary: "an icon, a line and one action", block: {"type": "empty", "title": "Not looked up yet", "text": "Without an API key the matches are made up.", "action": {"id": "find", "label": "Find source", "variant": "primary"}} },
    { type: "files", by: "GridTile", vary: "size small or medium; select many ticks tiles; files outside the library are left out", block: {"type": "files", "refs": [101, 102, 103], "size": "medium"} },
    { type: "tags", by: "Chip", vary: "a library tag shows as its tag; confidence; action makes each chip a press", block: {"type": "tags", "names": ["cat", "sleeping", "watercolour"], "confidence": [0.94, 0.81, 0.62], "action": "add-tag"} },
    { type: "swatches", by: "Swatch and Palette", vary: "strip draws the shares as one bar; action makes each swatch a press", block: {"type": "swatches", "strip": true, "colours": [{"hex": "#6b7f93", "share": 0.52}, {"hex": "#8c7767", "share": 0.31}, {"hex": "#e9e4dc", "share": 0.17}]} },
    { type: "list", by: "ListRow", vary: "a file's thumbnail or an icon first; a status; up to 3 actions a row", block: {"type": "list", "id": "matches", "items": [{"id": "m1", "title": "Sleeping cat study", "detail": "example_artist · 91 %", "actions": [{"id": "use", "label": "Use this source", "variant": "primary"}, {"id": "compare", "label": "Compare"}]}]} },
    { type: "table", by: "Table", vary: "column kinds text, number, date, file, tags, status; the app sorts; ticks and a row menu", block: {"type": "table", "id": "found", "columns": [{"id": "file", "label": "Picture", "kind": "file", "width": "sm"}, {"id": "site", "label": "Site", "width": "word"}, {"id": "score", "label": "Similarity", "kind": "number", "align": "end", "width": "short"}], "rows": [{"id": "r1", "cells": {"file": 101, "site": "pixiv", "score": {"value": 0.91, "text": "91 %"}}}], "sortBy": {"column": "score", "descending": true}, "menu": [{"id": "use", "label": "Use this source"}]} },
    { type: "form", by: "Field, MenuButton, SegmentedControl, Checkbox, Switch, Slider, the tag field, Picker", vary: "eleven kinds; required, min, max, step, maxLength, pattern; checked in Go", block: {"type": "form", "id": "lookup", "fields": [{"name": "service", "kind": "segmented", "label": "Service", "value": "sauce", "options": [{"value": "sauce", "label": "SauceNAO"}, {"value": "iqdb", "label": "IQDB"}]}, {"name": "min", "kind": "slider", "label": "Least similarity", "min": 50, "max": 100, "step": 5, "unit": "%", "value": 80}, {"name": "tags", "kind": "tag", "label": "Tag what is found with", "value": ["to check"]}], "submit": {"id": "search", "label": "Look up", "variant": "primary"}} },
    { type: "actions", by: "Button", vary: "variants primary, secondary, danger, plain; icon; confirm asks first; More past what fits", block: {"type": "actions", "items": [{"id": "find", "label": "Find source", "variant": "primary", "icon": "search"}, {"id": "forget", "label": "Forget what was found", "variant": "danger", "confirm": {"text": "Forget the matches of this picture?", "confirmLabel": "Forget"}}]} },
    { type: "section", by: "Disclosure", vary: "a fold kept by id; one level deep", block: {"type": "section", "id": "more", "title": "Other matches", "count": "4", "open": false, "blocks": [{"type": "list", "items": [{"id": "m3", "title": "twitter post", "detail": "38 %"}]}]} },
    { type: "card", by: "Card", vary: "a title and note, its blocks, up to 3 actions at its foot", block: {"type": "card", "title": "pixiv", "note": "91 %", "blocks": [{"type": "fields", "items": [{"label": "Artist", "value": "example_artist"}]}], "actions": [{"id": "use", "label": "Use this source", "variant": "primary"}]} },
    {
      type: "image",
      by: "the image block (new)",
      vary: "PNG, JPEG, WebP or SVG shown as an image, so an SVG runs nothing; hotspots open files or send actions",
      block: {
        type: "image",
        mime: "image/svg+xml",
        width: 480,
        height: 240,
        alt: "Where the two pictures differ",
        data: "",
        hotspots: [
          { shape: "rect", coords: [50, 50, 190, 190], label: "The head: open cat-02.jpg", file: 102 },
          { shape: "rect", coords: [250, 40, 430, 190], label: "The background differs", action: "zoom" },
        ],
      },
    },
    {
      type: "chart",
      by: "the chart component (new)",
      vary: "kind bar, line, scatter or heatmap; a point may open a file or send an action",
      block: {
        type: "chart",
        kind: "bar",
        title: "Sources found by site",
        series: [{ name: "Found", points: [{ x: "pixiv", y: 41 }, { x: "danbooru", y: 27 }, { x: "twitter", y: 12 }, { x: "artstation", y: 6 }, { x: "none", y: 14 }] }],
      },
    },
    {
      type: "canvas",
      by: "the canvas frame (new), around your component",
      vary: "component from the manifest, or inline html for a tool added by address; data handed to it on load",
      block: { type: "canvas", component: "compare", height: 300, data: { ref: 42, item: "m1" } },
    },
  ];
  CATALOGUE.find((c) => c.type === "image").block.data = svgData(MAP_SVG);

  const shown = (b) => (b.type === "image" ? { ...b, data: `${b.data.slice(0, 24)}…` } : b);
  // Each part is drawn where the page has its place: this page has all of them; the site's guide
  // (internal/productsite) shows the catalogue and the sample on pages of its own, with these same files.
  const fill = (selector, html) => {
    const el = document.querySelector(selector);
    if (el) el.innerHTML = html;
  };
  const catalogue = document.querySelector("[data-catalogue]");
  fill("[data-catalogue]", CATALOGUE.map(
    (c) =>
      `<h3 id="block-${esc(c.type)}"><code>${esc(c.type)}</code></h3><p class="xp-block-meta"><span>Drawn by ${esc(c.by)}</span><span>Changes: ${esc(c.vary)}</span></p><div class="xp-pair"><div class="xp-place">${renderBlocks([c.block])}</div><div class="ap-snippet"><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">${json(shown(c.block))}</pre></div></div></div>`,
  ).join(""));
  fill("[data-block-rail]", CATALOGUE.map(
    (c) => `<a class="ap-row" href="#block-${esc(c.type)}"><span class="ap-row__label">${esc(c.type)}</span></a>`,
  ).join(""));

  // ---- The rails and the tables made from data -------------------------------------------------
  const SECTIONS = [
    ["Extensions", [["overview", "How it fits"], ["define", "Defining an extension"], ["runtimes", "Runtimes and checks"], ["schema", "The schema"], ["permissions", "Permissions"], ["hooks", "Hook points"]]],
    ["Components", [["components", "Blocks"], ["actions", "Actions and replies"], ["changing", "Changing and adding"], ["bridge", "Canvas and the bridge"]]],
    ["Sample", [["sample", "Source lookup"], ["sample-server", "The tool"], ["plan", "The plan"], ["open", "Left to decide"]]],
  ];
  const rail = SECTIONS.map(
    ([title, links]) =>
      `<div class="ap-heading ap-heading--l3"><div class="ap-heading__line"><h3 class="ap-heading__title">${esc(title)}</h3></div></div><div class="site-rows">${links.map(([id, label]) => `<a class="ap-row" href="#${esc(id)}"><span class="ap-row__label">${esc(label)}</span></a>`).join("")}</div>`,
  ).join("");
  for (const el of document.querySelectorAll("[data-rail]")) el.innerHTML = rail;
  fill('[data-json="manifest"]', json(MANIFEST));
  fill('[data-json="locale-en"]', json(LOCALE_EN));
  fill("[data-permissions]", PERMISSIONS.map(
    ([p, what, when]) => `<tr><td><code>${esc(p)}</code></td><td>${esc(what)}</td><td>${esc(when)}</td></tr>`,
  ).join(""));

  // ---- The toast -------------------------------------------------------------------------------
  let toastTimer = 0;
  const toast = (text) => {
    document.querySelector(".xp-toast")?.remove();
    const el = document.createElement("div");
    el.className = "ap-toast xp-toast";
    el.setAttribute("role", "status");
    el.innerHTML = `<span class="ap-toast__text">${esc(text)}</span><span class="ap-site-foot__note" style="color:inherit;opacity:.75">Source lookup</span>`;
    document.body.append(el);
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.remove(), 3200);
  };

  // ---- The sample, played back: the same replies server.mjs gives (no key, made-up matches) -----
  const MATCHES = [
    { id: "m1", title: "Sleeping cat study", author: "example_artist", url: "https://www.pixiv.net/artworks/9789035", similarity: 0.91 },
    { id: "m2", title: "danbooru post 4720011", author: "other_artist", url: "https://danbooru.donmai.us/posts/4720011", similarity: 0.64 },
  ];
  const claim = (m) => ({ postURL: m.url, artist: m.author, names: [{ name: m.author, role: "artist" }], confidence: m.similarity, title: m.title });
  const VIEWS = {
    start: {
      id: "start",
      blocks: [
        { type: "empty", title: "Not looked up yet", text: "Without an API key the matches are made up." },
        { type: "actions", items: [{ id: "find", label: "Find source", variant: "primary" }] },
      ],
    },
    matches: {
      id: "matches",
      blocks: [
        { type: "notice", tone: "info", text: "2 possible sources." },
        {
          type: "list",
          id: "matches",
          items: MATCHES.map((m) => ({
            id: m.id,
            title: m.title,
            detail: `${m.author} · ${Math.round(m.similarity * 100)} %`,
            actions: [
              { id: "use", label: "Use this source", variant: "primary" },
              { id: "compare", label: "Compare" },
            ],
          })),
        },
        { type: "actions", items: [{ id: "find", label: "Look up again", variant: "secondary" }] },
      ],
    },
    compare: (m) => ({
      id: "compare",
      title: m.title,
      blocks: [
        { type: "canvas", component: "compare", height: 420, data: { ref: 42, item: m.id, title: m.title } },
        { type: "actions", items: [{ id: "back", label: "Back to the matches", variant: "secondary" }] },
      ],
    }),
  };
  const envelope = (n, hook, data) => ({
    protocol: 1,
    app: { name: "smidja explorer", version: "0.9.0", shape: 1 },
    call: { id: `6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c1${n}`, hook, attempt: 1, at: "2026-12-08T14:05:00Z" },
    language: "en",
    data,
  });

  const place = document.querySelector("[data-demo-place]");
  const wireLabel = document.querySelector("[data-wire-label]");
  const wireReq = document.querySelector("[data-wire-request]");
  const wireRep = document.querySelector("[data-wire-reply]");
  let current = "start";
  let calls = 0;

  const wire = (label, req, rep) => {
    wireLabel.textContent = label;
    wireReq.innerHTML = json(req);
    wireRep.innerHTML = json({ protocol: 1, ok: rep });
  };
  const show = (view) => {
    current = view.id;
    place.innerHTML = renderPlace("Source lookup", view);
    const box = place.querySelector("[data-canvas]");
    if (box) drawCompare(box, view.blocks[0].data);
  };

  const ACTIONS = {
    find: () => {
      const req = envelope(++calls, "source.find", { file: { ref: 42, path: "Cats/sleeping-cat.jpg", name: "sleeping-cat.jpg", kind: "image" }, md5: "9e107d9d372bb6826bd81d3542a419d6", thumbnail: { mime: "image/jpeg", width: 512, height: 384, data: "/9j/4AAQ…" } });
      wire("The request: the action said run source.find, so the app called it", req, { claims: [claim(MATCHES[0])] });
      show(VIEWS.matches);
    },
    use: (item) => {
      const m = MATCHES.find((x) => x.id === item);
      wire("The request: action use", envelope(++calls, "action", { place: "source", view: current, action: "use", values: { item }, files: [42] }), {
        claims: { ref: 42, claims: [claim(m)] },
        toast: { text: `Source saved: ${m.title}.` },
      });
      toast(`Source saved: ${m.title}.`);
    },
    compare: (item) => {
      const m = MATCHES.find((x) => x.id === item);
      const v = VIEWS.compare(m);
      wire("The request: action compare", envelope(++calls, "action", { place: "source", view: current, action: "compare", values: { item }, files: [42] }), { view: v });
      show(v);
    },
    back: () => {
      wire("The request: action back", envelope(++calls, "action", { place: "source", view: current, action: "back", files: [42] }), { view: VIEWS.matches });
      show(VIEWS.matches);
    },
  };

  if (place) {
    place.addEventListener("click", (e) => {
      const b = e.target.closest("[data-action]");
      if (b && ACTIONS[b.dataset.action]) ACTIONS[b.dataset.action](b.dataset.item);
    });
    wire("The request: the viewer showed the picture, so the app called view", envelope(++calls, "view", { place: "source", file: { ref: 42 } }), VIEWS.start);
    show(VIEWS.start);
  }

  // ---- The compare component, drawn here directly (in the app it is the sample's own page) ------
  function drawCompare(box, data) {
    const cv = box.querySelector("canvas");
    const bar = box.querySelector("[data-canvas-bar]");
    bar.innerHTML =
      '<span class="ap-seg" role="radiogroup" aria-label="Show"><button type="button" role="radio" aria-checked="true" data-mode="side">Side by side</button><button type="button" role="radio" aria-checked="false" data-mode="over">Over each other</button></span>' +
      '<label class="ap-slider"><span>Opacity</span><input type="range" min="0" max="100" value="50"></label>' +
      (data ? '<button type="button" class="ap-btn ap-btn--sm ap-btn--primary" data-action="use" data-item="' + esc(data.item) + '">Use this source</button>' : "");
    let mode = "side";
    const g = cv.getContext("2d");
    const css = getComputedStyle(document.documentElement);
    const col = (n) => css.getPropertyValue(n).trim() || "#888";
    const pic = (x, y, w, h, shift) => {
      g.fillStyle = col("--thumb-cool");
      g.fillRect(x, y, w, h);
      g.fillStyle = col("--thumb-warm");
      g.beginPath();
      g.ellipse(x + w * (0.55 + shift), y + h * 0.63, w * 0.3, h * 0.23, 0, 0, 7);
      g.fill();
      g.beginPath();
      g.arc(x + w * (0.33 + shift), y + h * 0.5, w * 0.115, 0, 7);
      g.fill();
    };
    const draw = () => {
      const W = cv.width, H = cv.height;
      const a = bar.querySelector("input").value / 100;
      g.clearRect(0, 0, W, H);
      if (mode === "side") {
        pic(0, 0, W / 2 - 8, H, 0);
        pic(W / 2 + 8, 0, W / 2 - 8, H, 0.03);
      } else {
        pic(0, 0, W, H, 0);
        g.globalAlpha = a;
        pic(0, 0, W, H, 0.03);
        g.globalAlpha = 1;
      }
    };
    bar.addEventListener("click", (e) => {
      const m = e.target.closest("[data-mode]");
      if (!m) return;
      mode = m.dataset.mode;
      for (const b of bar.querySelectorAll("[data-mode]")) {
        b.setAttribute("aria-checked", String(b === m));
      }
      draw();
    });
    bar.querySelector("input").addEventListener("input", draw);
    draw();
  }

  if (catalogue) {
    for (const box of catalogue.querySelectorAll("[data-canvas]")) drawCompare(box, null);
    catalogue.addEventListener("click", (e) => {
      const t = e.target.closest("[data-toggle]");
      if (t) {
        const on = t.getAttribute("aria-checked") !== "true";
        t.setAttribute("aria-checked", String(on));
        const box = t.querySelector(".ap-check__box");
        if (box) box.innerHTML = on ? icon(ICONS.check, 12) : "";
        return;
      }
      const a = e.target.closest("[data-action],[data-open]");
      if (a) {
        e.preventDefault();
        toast(a.dataset.open ? `Opens ${FILES[a.dataset.open] ?? a.dataset.open} in the viewer.` : `Sends the action ${a.dataset.action}${a.dataset.value ? ` with ${a.dataset.value}` : ""}.`);
      }
    });
    catalogue.addEventListener("submit", (e) => {
      e.preventDefault();
      toast("Sends the form's values with the action search.");
    });
  }
}
