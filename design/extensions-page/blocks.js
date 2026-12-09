// The block renderer the extension pages share: a small copy of what the app would draw for each
// block, from the design system's classes. Every value is escaped before it joins the markup.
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

  window.SmidjaBlocks = { esc, icon, ICONS, json, tone, svgData, MAP_SVG, FILES, renderBlocks, renderPlace };
}
