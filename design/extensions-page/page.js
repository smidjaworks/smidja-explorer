// The extensions page: a small copy of the block renderer the app would have, the catalogue of blocks,
// and the sample extension's replies played back. Every value is escaped before it joins the markup.
{
  // ---- The theme: the viewer's light and dark mapped to Atelier Paper's paper and graphite ------
  const root = document.documentElement;
  const mapTheme = () => {
    const t = root.getAttribute("data-theme");
    if (t === "light") root.setAttribute("data-theme", "paper");
    else if (t === "dark") root.setAttribute("data-theme", "graphite");
  };
  mapTheme();
  const themeWatch = new MutationObserver(mapTheme);
  themeWatch.observe(root, { attributes: true, attributeFilter: ["data-theme"] });

  const esc = (v) =>
    String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  const icon = (paths, size = 16) =>
    `<svg class="ap-icon" width="${size}" height="${size}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths}</svg>`;
  const ICONS = {
    info: '<circle cx="8" cy="8" r="5.5"/><path d="M8 7.5V11M8 5.2v.01"/>',
    alert: '<path d="M8 2.5 14 13H2z"/><path d="M8 6.5v3M8 11.5v.01"/>',
    check: '<path d="M3.5 8.5 6.5 11.5 12.5 4.5"/>',
    search: '<circle cx="7" cy="7" r="4.5"/><path d="M10.5 10.5 14 14"/>',
    copy: '<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 5.5v-2a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2"/>',
    chevron: '<path d="M4 6l4 4 4-4"/>',
    folder: '<path d="M2.5 4.5a1 1 0 0 1 1-1h3l1.5 1.5h4.5a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1h-9a1 1 0 0 1-1-1z"/>',
  };
  const json = (v) => esc(JSON.stringify(v, null, 2));

  // ---- The sample's manifest (docs/design/extensions/sample/source-lookup/extension.json) --------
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

  // ---- Pictures for the examples: drawn here, as an extension would send them -------------------
  const tone = (i) => (i % 3 === 1 ? "var(--thumb-warm)" : "var(--thumb-cool)");
  const svgData = (svg) => btoa(svg);
  const MAP_SVG =
    '<svg xmlns="http://www.w3.org/2000/svg" width="480" height="240"><rect width="480" height="240" fill="#6b7f93"/>' +
    '<circle cx="120" cy="120" r="70" fill="#8c7767"/><rect x="250" y="40" width="180" height="150" rx="8" fill="#8c7767" opacity=".7"/></svg>';
  const FILES = { 101: "cat-01.jpg", 102: "cat-02.jpg", 103: "study-sheet.png", 104: "pose-3.webp", 105: "pose-4.webp", 106: "colour-test.png" };

  // ---- The renderer: one function per block type -----------------------------------------------
  const button = (a, place) => {
    const v = { primary: " ap-btn--primary", danger: " ap-btn--danger", plain: " ap-btn--plain" }[a.variant] ?? "";
    return `<button type="button" class="ap-btn ap-btn--sm${v}" data-action="${esc(a.id)}"${place}>${esc(a.label)}</button>`;
  };
  const inline = (s) =>
    esc(s)
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
      .replace(/\*([^*]+)\*/g, "<em>$1</em>")
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, '<a href="$2">$1</a>');
  const markdown = (text) => {
    const out = [];
    let list = [];
    const flush = () => {
      if (list.length) out.push(`<ul>${list.map((l) => `<li>${inline(l)}</li>`).join("")}</ul>`);
      list = [];
    };
    for (const line of text.split("\n")) {
      if (/^- /.test(line)) list.push(line.slice(2));
      else {
        flush();
        if (line.trim()) out.push(`<p>${inline(line)}</p>`);
      }
    }
    flush();
    return `<div class="xp-md">${out.join("")}</div>`;
  };

  const field = (f) => {
    const label = `<span class="ap-field__label">${esc(f.label)}</span>`;
    switch (f.kind) {
      case "checkbox":
        return `<button type="button" class="ap-check" role="checkbox" aria-checked="${!!f.value}" data-toggle><span class="ap-check__box">${f.value ? icon(ICONS.check, 12) : ""}</span><span>${esc(f.label)}</span></button>`;
      case "switch":
        return `<button type="button" class="ap-switch" role="switch" aria-checked="${!!f.value}" data-toggle><span class="ap-switch__track"><span class="ap-switch__knob"></span></span><span>${esc(f.label)}</span></button>`;
      case "slider":
        return `<label class="ap-slider"><span>${esc(f.label)}${f.unit ? ` · ${esc(f.value ?? "")} ${esc(f.unit)}` : ""}</span><input type="range" min="${esc(f.min ?? 0)}" max="${esc(f.max ?? 100)}" step="${esc(f.step ?? 1)}" value="${esc(f.value ?? 0)}"></label>`;
      case "select":
      case "folder": {
        const shown = f.kind === "folder" ? f.value ?? "" : (f.options ?? []).find((o) => o.value === f.value)?.label ?? "";
        return `<div class="ap-field"><span class="ap-field__label">${esc(f.label)}</span><button type="button" class="ap-picker">${f.kind === "folder" ? icon(ICONS.folder) : ""}<span class="ap-picker__value">${esc(shown)}</span>${icon(ICONS.chevron)}</button></div>`;
      }
      case "segmented":
        return `<div class="ap-field">${label}<div class="ap-seg" role="radiogroup">${(f.options ?? []).map((o) => `<button type="button" role="radio" aria-checked="${o.value === f.value}">${esc(o.label)}</button>`).join("")}</div></div>`;
      case "textarea":
        return `<div class="ap-field"><label class="ap-field__main">${label}<span class="ap-field__well"><textarea class="ap-field__input" rows="${esc(f.rows ?? 3)}">${esc(f.value ?? "")}</textarea></span></label></div>`;
      case "file":
        return `<div class="ap-field">${label}<button type="button" class="ap-picker"><span class="ap-picker__value">${esc(FILES[f.value] ?? "Choose a file")}</span>${icon(ICONS.chevron)}</button></div>`;
      case "tag":
        return `<div class="ap-field">${label}<span class="xp-tags">${(f.value ?? []).map((n) => `<span class="ap-chip">${esc(n)}</span>`).join("")}</span></div>`;
      default:
        return `<div class="ap-field"><label class="ap-field__main">${label}<span class="ap-field__well"><input class="ap-field__input" type="${f.kind === "number" ? "number" : "text"}" value="${esc(f.value ?? "")}"></span></label></div>`;
    }
  };

  const bars = (b) => {
    const pts = b.series[0].points;
    const W = 480, H = 200, L = 34, B = 26;
    const max = Math.max(...pts.map((p) => p.y), 1);
    const w = (W - L) / pts.length;
    const rects = pts
      .map((p, i) => {
        const h = ((H - B - 10) * p.y) / max;
        const x = L + i * w + 4;
        return `<rect class="bar" x="${x}" y="${H - B - h}" width="${w - 8}" height="${h}" rx="2"><title>${esc(p.x)}: ${esc(p.y)}</title></rect><text x="${x + (w - 8) / 2}" y="${H - 8}" text-anchor="middle">${esc(p.x)}</text>`;
      })
      .join("");
    return `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="${esc(b.title ?? "")}"><path class="axis" d="M${L} ${H - B}H${W}"/><text x="0" y="14">${esc(max)}</text>${rects}</svg>`;
  };

  const statusOf = (s) => {
    const k = { success: " ap-status--ok", warning: " ap-status--warn", error: " ap-status--danger", idle: " ap-status--idle" }[s.tone] ?? "";
    return `<span class="ap-status${k}"><i></i><span>${esc(s.text)}</span>${s.detail ? `<span class="ap-status__detail">${esc(s.detail)}</span>` : ""}${s.action ? button({ variant: "plain", ...s.action }, "") : ""}</span>`;
  };
  const cell = (col, v) => {
    if (v == null) return "";
    if (col.kind === "file") return `<span style="display:inline-flex;gap:8px;align-items:center"><span class="ap-tile__img" style="width:28px;height:20px;border-radius:3px;background:${tone(v)}"></span>${esc(FILES[v] ?? v)}</span>`;
    if (col.kind === "status") return statusOf(v);
    if (col.kind === "tags") return v.map((n) => `<span class="ap-chip">${esc(n)}</span>`).join(" ");
    if (col.kind === "date") return esc(new Date(v).toLocaleDateString("en-GB"));
    return esc(typeof v === "object" ? v.text ?? v.value : v);
  };
  const tableTracks = (cols) => cols.map((c) => ({ short: "56px", word: "72px", sm: "minmax(0,1fr)", md: "minmax(0,1.5fr)" })[c.width] ?? "minmax(0,1fr)").join(" ");

  const RENDER = {
    heading: (b) =>
      `<div class="ap-heading ${b.level === 2 ? "ap-heading--l3" : "ap-heading--l1"}"><div class="ap-heading__line"><span class="ap-heading__title">${esc(b.text)}</span>${b.count ? `<span class="ap-heading__count">${esc(b.count)}</span>` : ""}</div></div>`,
    text: (b) => (b.markdown ? markdown(b.text) : `<p style="margin:0">${esc(b.text)}</p>`),
    snippet: (b) =>
      `<div class="ap-field">${b.label ? `<span class="ap-field__label">${esc(b.label)}</span>` : ""}<div class="ap-snippet"><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">${esc(b.text)}</pre></div></div></div>`,
    facts: (b) =>
      `<dl class="ap-facts" style="grid-template-columns:repeat(${Math.min(b.columns ?? 3, b.items.length)},minmax(0,1fr))">${b.items
        .map((i) => {
          const k = { success: " ap-fact__value--ok", warning: " ap-fact__value--warn", error: " ap-fact__value--danger" }[i.tone] ?? "";
          return `<div class="ap-fact"><dt>${esc(i.label)}</dt><dd class="${k.trim()}">${esc(i.value)}</dd>${i.note ? `<dd class="ap-fact__note">${esc(i.note)}</dd>` : ""}</div>`;
        })
        .join("")}</dl>`,
    status: (b) => statusOf(b),
    swatches: (b) => {
      const sw = b.colours
        .map((c) => `<button type="button" class="ap-swatch${b.size === "sm" ? " ap-swatch--sm" : ""} is-pressable"${b.action ? ` data-action="${esc(b.action)}" data-value="${esc(c.hex)}"` : ""}><span class="ap-swatch__colour" style="background:${esc(c.hex)}"></span><span class="ap-swatch__text"><span class="ap-swatch__label">${esc(c.hex)}</span>${c.share != null ? `<span class="ap-swatch__share">${Math.round(c.share * 100)} %</span>` : ""}</span></button>`)
        .join("");
      const strip = b.strip ? `<div class="ap-strip">${b.colours.map((c) => `<span class="ap-strip__band" style="background:${esc(c.hex)};flex-grow:${c.share ?? 1}"></span>`).join("")}</div>` : "";
      return `<div style="display:flex;flex-direction:column;gap:8px">${strip}<div class="xp-tags">${sw}</div></div>`;
    },
    table: (b) => {
      const tracks = tableTracks(b.columns);
      const head = b.columns
        .map((c) => `<span role="columnheader"${b.sortBy?.column === c.id ? ` aria-sort="${b.sortBy.descending ? "descending" : "ascending"}"` : ""}${c.align === "end" ? ' style="text-align:end"' : ""}>${esc(c.label)}</span>`)
        .join("");
      const rows = b.rows
        .map((r) => `<div class="ap-lrow" role="row" style="grid-template-columns:${tracks}">${b.columns.map((c) => `<span role="cell"${c.align === "end" ? ' style="text-align:end"' : ""}>${cell(c, r.cells[c.id])}</span>`).join("")}</div>`)
        .join("");
      return `<div class="ap-table" role="table"><div class="ap-lrow is-header" role="row" style="grid-template-columns:${tracks}">${head}</div>${rows}</div>`;
    },
    section: (b) =>
      `<details class="ap-disclosure${b.open === false ? "" : " is-open"}"${b.open === false ? "" : " open"}><summary class="ap-disclosure__head" style="list-style:none;cursor:pointer">${icon(ICONS.chevron, 14)}<span class="ap-disclosure__title">${esc(b.title)}</span>${b.count ? `<span class="ap-heading__count">${esc(b.count)}</span>` : ""}</summary><div class="ap-disclosure__body">${renderBlocks(b.blocks)}</div></details>`,
    card: (b) =>
      `<section class="ap-card">${b.title ? `<div class="ap-heading ap-heading--l3"><div class="ap-heading__line"><span class="ap-heading__title">${esc(b.title)}</span>${b.note ? `<span class="ap-heading__meta">${esc(b.note)}</span>` : ""}</div></div>` : ""}${renderBlocks(b.blocks)}${b.actions ? `<div class="ap-card__actions">${b.actions.map((a) => button(a, "")).join("")}</div>` : ""}</section>`,
    fields: (b) =>
      `<dl class="ap-props">${b.items
        .map(
          (i) =>
            `<div class="ap-props__row"><dt>${esc(i.label)}</dt><dd><span class="ap-props__value">${esc(i.value)}</span>${i.copy ? `<button type="button" class="ap-btn ap-btn--xs ap-btn--plain">${icon(ICONS.copy, 12)}Copy</button>` : ""}</dd></div>`,
        )
        .join("")}</dl>`,
    files: (b) =>
      `<div class="xp-files${b.size === "medium" ? " xp-files--medium" : ""}">${b.refs
        .map(
          (r, i) =>
            `<button type="button" class="ap-tile" style="border:0;background:none;padding:0;font:inherit;color:inherit;text-align:left;cursor:pointer" title="Opens ${esc(FILES[r] ?? r)} in the viewer"><span class="ap-tile__img" style="background:${tone(i)}"></span>${b.size === "medium" ? `<span class="ap-tile__name">${esc(FILES[r] ?? r)}</span>` : ""}</button>`,
        )
        .join("")}</div>`,
    tags: (b) =>
      `<div class="xp-tags">${b.names
        .map((n) =>
          b.action
            ? `<button type="button" class="ap-chip" style="border:0;font:inherit;cursor:pointer" data-action="${esc(b.action)}" data-value="${esc(n)}">${esc(n)}</button>`
            : `<span class="ap-chip">${esc(n)}</span>`,
        )
        .join("")}</div>`,
    list: (b) =>
      `<div class="xp-list">${b.items
        .map(
          (i) =>
            `<div class="xp-list__row"><span class="xp-list__text"><span class="xp-list__title">${esc(i.title)}</span>${i.detail ? `<span class="xp-list__detail">${esc(i.detail)}</span>` : ""}</span>${i.status ? statusOf(i.status) : ""}<span class="xp-actions">${(i.actions ?? []).map((a) => button(a, ` data-item="${esc(i.id)}"`)).join("")}</span></div>`,
        )
        .join("")}</div>`,
    form: (b) => `<form class="xp-form" data-form="${esc(b.id)}">${b.fields.map(field).join("")}${b.submit || b.cancel ? `<div class="xp-actions">${b.submit ? button(b.submit, "") : ""}${b.cancel ? button(b.cancel, "") : ""}</div>` : ""}</form>`,
    actions: (b) => `<div class="xp-actions"${b.align === "end" ? ' style="justify-content:flex-end"' : ""}>${b.items.map((a) => button(a, "")).join("")}</div>`,
    notice: (b) => {
      const t = { warning: " ap-banner--warn", error: " ap-banner--danger" }[b.tone] ?? "";
      const ic = b.tone === "warning" || b.tone === "error" ? ICONS.alert : b.tone === "success" ? ICONS.check : ICONS.info;
      return `<div class="ap-banner${t}" role="status">${icon(ic)}<span class="ap-banner__text">${esc(b.text)}</span>${b.action ? button(b.action, "") : ""}</div>`;
    },
    progress: (b) =>
      `<div class="ap-progress"><div class="ap-progress__track" role="progressbar" aria-valuemin="0" aria-valuemax="1" aria-valuenow="${esc(b.value ?? "")}"><i style="width:${b.value == null ? 30 : Math.round(b.value * 100)}%"></i></div>${b.text ? `<span class="ap-progress__label">${esc(b.text)}</span>` : ""}${b.cancel ? button({ variant: "plain", ...b.cancel }, "") : ""}</div>`,
    empty: (b) =>
      `<div class="ap-empty">${icon(ICONS.search, 20)}<span class="ap-empty__title">${esc(b.title)}</span>${b.text ? `<span class="ap-empty__body">${esc(b.text)}</span>` : ""}${b.action ? button(b.action, "") : ""}</div>`,
    image: (b) => {
      const spots = (b.hotspots ?? [])
        .map((h) => {
          const [x1, y1, x2, y2] = h.coords;
          const what = h.file ? `data-open="${esc(h.file)}"` : `data-action="${esc(h.action)}"`;
          return `<a tabindex="0" role="button" aria-label="${esc(h.label)}" ${what}><rect x="${x1}" y="${y1}" width="${x2 - x1}" height="${y2 - y1}" rx="4"/><title>${esc(h.label)}</title></a>`;
        })
        .join("");
      const src = `data:${esc(b.mime)};base64,${esc(b.data)}`;
      return `<div class="xp-hot"><svg viewBox="0 0 ${b.width} ${b.height}" role="img" aria-label="${esc(b.alt)}"><image href="${src}" width="${b.width}" height="${b.height}"/>${spots}</svg></div>`;
    },
    chart: (b) => `<div class="xp-chart">${b.title ? `<span class="ap-progress__label">${esc(b.title)}</span>` : ""}${bars(b)}</div>`,
    canvas: (b) =>
      `<div class="xp-canvas" data-canvas="${esc(b.component ?? "inline")}"><span class="ap-badge xp-canvas__by">${esc(b.component ? `component ${b.component}` : "inline")}</span><canvas width="960" height="${Math.min(b.height ?? 300, 420) * 1.6}" style="height:${Math.min(b.height ?? 300, 420) * 0.6}px"></canvas><div class="xp-canvas__bar" data-canvas-bar></div></div>`,
  };

  const renderBlocks = (blocks) =>
    blocks
      .map((b) => (RENDER[b.type] ? RENDER[b.type](b) : RENDER.notice({ tone: "info", text: "This extension needs a newer smidja explorer." })))
      .join("");
  const renderPlace = (title, view) =>
    `<div class="xp-place__head">${icon(ICONS.search, 14)}<span>${esc(title)}</span><span>${esc(view.title ?? "")}</span></div>${renderBlocks(view.blocks)}`;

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
  const catalogue = document.querySelector("[data-catalogue]");
  catalogue.innerHTML = CATALOGUE.map(
    (c) =>
      `<h3 id="block-${esc(c.type)}"><code>${esc(c.type)}</code></h3><p class="xp-block-meta"><span>Drawn by ${esc(c.by)}</span><span>Changes: ${esc(c.vary)}</span></p><div class="xp-pair"><div class="xp-place">${renderBlocks([c.block])}</div><div class="ap-snippet"><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">${json(shown(c.block))}</pre></div></div></div>`,
  ).join("");
  document.querySelector("[data-block-rail]").innerHTML = CATALOGUE.map(
    (c) => `<a class="ap-row" href="#block-${esc(c.type)}"><span class="ap-row__label">${esc(c.type)}</span></a>`,
  ).join("");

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
  document.querySelector('[data-json="manifest"]').innerHTML = json(MANIFEST);
  document.querySelector('[data-json="locale-en"]').innerHTML = json(LOCALE_EN);
  document.querySelector("[data-permissions]").innerHTML = PERMISSIONS.map(
    ([p, what, when]) => `<tr><td><code>${esc(p)}</code></td><td>${esc(what)}</td><td>${esc(when)}</td></tr>`,
  ).join("");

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

  place.addEventListener("click", (e) => {
    const b = e.target.closest("[data-action]");
    if (b && ACTIONS[b.dataset.action]) ACTIONS[b.dataset.action](b.dataset.item);
  });
  wire("The request: the viewer showed the picture, so the app called view", envelope(++calls, "view", { place: "source", file: { ref: 42 } }), VIEWS.start);
  show(VIEWS.start);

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
    const css = getComputedStyle(root);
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
