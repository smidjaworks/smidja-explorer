// Source lookup: a sample extension for smidja explorer (docs/design/extensions.md).
// Node 18 or later, no packages. The app starts it as extension.json's "run" says and hands it
// SMIDJA_PORT and SMIDJA_KEY; by hand: node server.mjs --port 7811.
// With SAUCENAO_KEY set it asks SauceNAO; without, it answers with made-up matches, so it can be tried
// with nothing sent anywhere.

import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { createHash } from "node:crypto";

const manifest = JSON.parse(readFileSync(new URL("./extension.json", import.meta.url), "utf8"));
const port = Number(argValue("--port") ?? process.env.SMIDJA_PORT ?? 7811);
const key = process.env.SMIDJA_KEY ?? "";
const sauceKey = process.env.SAUCENAO_KEY ?? "";
const matches = new Map(); // a file's ref -> the matches last found, for the viewer's part

const hooks = {
  "source.find": findSource,
  view: showView,
  action: runAction,
  "canvas.call": canvasCall,
};

function argValue(name) {
  const i = process.argv.indexOf(name);
  return i > 0 ? process.argv[i + 1] : undefined;
}

// ---- HTTP ----------------------------------------------------------------------------------------

createServer(async (req, res) => {
  try {
    if (key && req.headers["x-smidja-key"] !== key) return send(res, 403, fail("invalid", "Wrong key."));
    if (req.method === "GET" && req.url === "/extension") return send(res, 200, publicManifest());
    const hook = req.method === "POST" && req.url?.startsWith("/hooks/") ? req.url.slice(7) : "";
    if (!hooks[hook]) return send(res, 200, fail("unsupported", `No hook point ${hook}.`));
    const call = JSON.parse(await body(req));
    if (call.protocol !== 1) return send(res, 200, fail("invalid", "Protocol 1 only."));
    send(res, 200, { protocol: 1, ok: await hooks[hook](call.data, call.language) });
  } catch (err) {
    const code = err?.code === "rate_limited" ? "rate_limited" : "internal";
    send(res, 200, fail(code, String(err?.message ?? err).slice(0, 500)));
  }
}).listen(port, "127.0.0.1", () => console.log(`source-lookup on http://127.0.0.1:${port}`));

function publicManifest() {
  const { run, ...rest } = manifest; // how the tool is started is the app's business, not the wire's
  return rest;
}

function body(req) {
  return new Promise((resolve, reject) => {
    const parts = [];
    req.on("data", (p) => parts.push(p));
    req.on("end", () => resolve(Buffer.concat(parts).toString("utf8")));
    req.on("error", reject);
  });
}

function send(res, status, value) {
  res.writeHead(status, { "content-type": "application/json" });
  res.end(JSON.stringify(value));
}

function fail(code, message) {
  return { protocol: 1, error: { code, message } };
}

// ---- Hook points ---------------------------------------------------------------------------------

/** source.find: the claims for one file, kept for the viewer's part too. */
async function findSource(data) {
  const found = sauceKey ? await askSauceNAO(data) : madeUp(data);
  matches.set(data.file.ref, found);
  return { claims: found.slice(0, 1).map(asClaim) };
}

/** view: the viewer's part for the file shown. */
async function showView(data, lang) {
  const ref = data.file?.ref;
  return matchesView(ref, lang);
}

/** action: what the owner pressed in the part or in the compare canvas. */
async function runAction(data, lang) {
  const ref = data.files?.[0];
  const item = data.values?.item;
  const match = (matches.get(ref) ?? []).find((m) => m.id === item);
  switch (data.action) {
    case "find":
      // The app runs source.find on the place's file, with what this extension is allowed, then shows
      // the place again.
      return { run: "source.find" };
    case "use":
      if (!match) return { toast: { text: say(lang, "gone") } };
      return { claims: { ref, claims: [asClaim(match)] }, toast: { text: say(lang, "saved", match.title) } };
    case "compare":
      if (!match) return { toast: { text: say(lang, "gone") } };
      return { view: compareView(ref, match, lang) };
    case "back":
      return { view: matchesView(ref, lang) };
    default:
      return { toast: { text: say(lang, "unknown") } };
  }
}

/** canvas.call: what the compare component asks its tool for. */
async function canvasCall(data) {
  if (data.name !== "match-preview") throw new Error(`No call ${data.name}.`);
  const match = (matches.get(data.payload.ref) ?? []).find((m) => m.id === data.payload.item);
  if (!match) throw new Error("That match is gone; look it up again.");
  return { image: match.preview ?? (await previewOf(match)) };
}

// ---- Views ---------------------------------------------------------------------------------------

function matchesView(ref, lang) {
  const found = matches.get(ref);
  if (!found) {
    return {
      id: "start",
      blocks: [
        { type: "empty", title: say(lang, "none"), text: say(lang, sauceKey ? "sends" : "demo") },
        { type: "actions", items: [{ id: "find", label: say(lang, "find"), variant: "primary" }] },
      ],
    };
  }
  return {
    id: "matches",
    blocks: [
      { type: "notice", tone: "info", text: say(lang, "found", found.length) },
      {
        type: "list",
        id: "matches",
        items: found.map((m) => ({
          id: m.id,
          title: m.title,
          detail: `${m.author} · ${Math.round(m.similarity * 100)} %`,
          actions: [
            { id: "use", label: say(lang, "use"), variant: "primary" },
            { id: "compare", label: say(lang, "compare") },
          ],
        })),
      },
      { type: "actions", items: [{ id: "find", label: say(lang, "again"), variant: "secondary" }] },
    ],
  };
}

function compareView(ref, match, lang) {
  return {
    id: "compare",
    title: match.title,
    blocks: [
      { type: "canvas", component: "compare", height: 420, data: { ref, item: match.id, title: match.title } },
      {
        type: "actions",
        items: [
          { id: "back", label: say(lang, "back"), variant: "secondary" },
        ],
      },
    ],
  };
}

// ---- The lookup ----------------------------------------------------------------------------------

/** A claim of the protocol from one match. */
function asClaim(m) {
  return {
    postURL: m.url,
    artist: m.author,
    names: [{ name: m.author, role: "artist" }],
    confidence: Math.min(1, m.similarity),
    title: m.title,
  };
}

/** Matches made up from the file's MD5, the same every time: for trying the extension out. */
function madeUp(data) {
  const h = createHash("sha256").update(String(data.md5 ?? data.file.ref)).digest("hex");
  const n = parseInt(h.slice(0, 6), 16);
  return [
    { id: "m1", title: "Sleeping cat study", author: "example_artist", url: `https://www.pixiv.net/artworks/${n}`, similarity: 0.91 },
    { id: "m2", title: `danbooru post ${n % 9000000}`, author: "other_artist", url: `https://danbooru.donmai.us/posts/${n % 9000000}`, similarity: 0.64 },
  ];
}

/** SauceNAO's search with the thumbnail the app sent (permission file.thumbnail). */
async function askSauceNAO(data) {
  if (!data.thumbnail) throw new Error("The thumbnail was not given: allow file.thumbnail for this extension.");
  const form = new FormData();
  form.append("file", new Blob([Buffer.from(data.thumbnail.data, "base64")], { type: data.thumbnail.mime }), "thumb");
  const url = `https://saucenao.com/search.php?output_type=2&numres=5&api_key=${encodeURIComponent(sauceKey)}`;
  const reply = await fetch(url, { method: "POST", body: form, signal: AbortSignal.timeout(30000) });
  if (reply.status === 429) throw Object.assign(new Error("SauceNAO's limit reached."), { code: "rate_limited" });
  const json = await reply.json();
  return (json.results ?? []).filter((r) => r.data?.ext_urls?.length).slice(0, 5).map(fromSauce);
}

function fromSauce(r, i) {
  const d = r.data;
  const author = [d.member_name, d.creator, d.author_name].flat().find((a) => typeof a === "string" && a) ?? "";
  return {
    id: `m${i + 1}`,
    title: d.title || r.header.index_name,
    author,
    url: d.ext_urls[0],
    similarity: Number(r.header.similarity) / 100,
    thumb: r.header.thumbnail,
  };
}

/** The match's picture as a data address, for the canvas (which loads nothing itself). */
async function previewOf(match) {
  if (match.thumb) {
    const r = await fetch(match.thumb, { signal: AbortSignal.timeout(15000) });
    const type = r.headers.get("content-type") ?? "image/jpeg";
    match.preview = `data:${type};base64,${Buffer.from(await r.arrayBuffer()).toString("base64")}`;
    return match.preview;
  }
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="512" height="384"><rect width="512" height="384" fill="#6b7f93"/><circle cx="300" cy="200" r="90" fill="#8c7767"/><text x="24" y="360" font-family="sans-serif" font-size="20" fill="#fff">${match.title}</text></svg>`;
  return `data:image/svg+xml;base64,${Buffer.from(svg).toString("base64")}`;
}

// ---- Words (the tool's own, in the app's language) -----------------------------------------------

const words = {
  en: {
    none: "Not looked up yet", demo: "Without an API key the matches are made up.", sends: "Looking up sends this picture's thumbnail to SauceNAO.",
    find: "Find source", again: "Look up again", found: (n) => `${n} possible sources.`, use: "Use this source", compare: "Compare",
    back: "Back to the matches", saved: (t) => `Source saved: ${t}.`, gone: "That match is gone; look it up again.", unknown: "Unknown action.",
  },
  cs: {
    none: "Zatím nevyhledáno", demo: "Bez klíče API jsou shody vymyšlené.", sends: "Hledání pošle náhled obrázku na SauceNAO.",
    find: "Najít zdroj", again: "Hledat znovu", found: (n) => `Možné zdroje: ${n}.`, use: "Použít tento zdroj", compare: "Porovnat",
    back: "Zpět na shody", saved: (t) => `Zdroj uložen: ${t}.`, gone: "Tato shoda už není; vyhledejte znovu.", unknown: "Neznámá akce.",
  },
};

function say(lang, id, value) {
  const w = (words[lang] ?? words.en)[id];
  return typeof w === "function" ? w(value) : w;
}
