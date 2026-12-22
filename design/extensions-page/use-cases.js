// The use cases page: what extensions could do, and how each would be built. The data below is the
// page; each manifest is checked against smidja-extensions' schema/explorer-1.json, each preview drawn by
// blocks.js as the app would draw the tool's view.
{
  const { esc, icon, ICONS, json, renderPlace } = window.SmidjaBlocks;

  // ---- Pictures the tools would draw, as SVG sent in an image block ---------------------------
  const svg = (w, h, body) => btoa(`<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}">${body}</svg>`);
  const PHOTO = '<rect width="480" height="320" fill="#6b7f93"/><ellipse cx="240" cy="300" rx="260" ry="70" fill="#8c7767"/><circle cx="250" cy="120" r="46" fill="#c9b8a6"/><path d="M200 170q50-20 100 0l20 110h-140z" fill="#a8927e"/>';
  const PICS = {
    pose: svg(480, 320, PHOTO + '<g stroke="#ff5c8a" stroke-width="4" fill="none" stroke-linecap="round"><path d="M250 120v70l-40 90M250 190l40 90M250 150l-60 30M250 150l60 25"/></g><g fill="#ff5c8a"><circle cx="250" cy="120" r="7"/><circle cx="250" cy="190" r="7"/><circle cx="210" cy="280" r="7"/><circle cx="290" cy="280" r="7"/><circle cx="190" cy="180" r="7"/><circle cx="310" cy="175" r="7"/></g>'),
    notan: svg(480, 320, '<rect width="480" height="320" fill="#f2f0ec"/><ellipse cx="240" cy="300" rx="260" ry="70" fill="#151515"/><circle cx="250" cy="120" r="46" fill="#f2f0ec" stroke="#151515" stroke-width="2"/><path d="M200 170q50-20 100 0l20 110h-140z" fill="#151515"/><rect x="0" y="0" width="120" height="320" fill="#8a8a8a" opacity=".5"/>'),
    composition: svg(480, 320, PHOTO + '<g stroke="#ffffff" stroke-width="1.5" opacity=".9"><path d="M160 0v320M320 0v320M0 106.7h480M0 213.3h480"/></g><g stroke="#ff5c8a" stroke-width="2" fill="none"><path d="M0 320L480 0M0 0L480 320"/></g><circle cx="320" cy="106.7" r="9" fill="none" stroke="#ffffff" stroke-width="3"/>'),
    depth: svg(480, 320, '<defs><radialGradient id="d" cx=".52" cy=".45" r=".6"><stop offset="0" stop-color="#ffffff"/><stop offset="1" stop-color="#1b1b1b"/></radialGradient></defs><rect width="480" height="320" fill="url(#d)"/><ellipse cx="240" cy="300" rx="260" ry="70" fill="#d9d9d9"/>'),
    map: svg(480, 300, '<rect width="480" height="300" fill="#f2f0ec"/>' + [[60, 60], [90, 80], [75, 120], [300, 70], [330, 90], [310, 130], [200, 220], [230, 240], [380, 230], [410, 210]].map(([x, y], i) => `<rect x="${x}" y="${y}" width="34" height="26" rx="3" fill="${i % 3 ? "#6b7f93" : "#8c7767"}"/>`).join("") + '<g fill="#5a5a5a" font-family="sans-serif" font-size="13"><text x="56" y="40">cats</text><text x="296" y="50">figures</text><text x="196" y="205">landscapes</text></g>'),
    sequence: svg(480, 200, '<rect width="480" height="200" fill="#f2f0ec"/>' + [0, 1, 2, 3].map((i) => `<rect x="${12 + i * 117}" y="30" width="105" height="140" rx="4" fill="#6b7f93" opacity="${0.4 + i * 0.2}"/><rect x="${40 + i * 117}" y="${60 + i * 10}" width="40" height="40" fill="none" stroke="#ff5c8a" stroke-width="3"/>`).join("")),
    sheet: svg(480, 340, '<rect width="480" height="340" fill="#ffffff"/>' + [0, 1, 2, 3, 4, 5].map((i) => `<rect x="${20 + (i % 3) * 150}" y="${40 + Math.floor(i / 3) * 140}" width="135" height="120" fill="${i % 2 ? "#6b7f93" : "#8c7767"}"/>`).join("") + '<text x="20" y="26" font-family="sans-serif" font-size="14" fill="#151515">Hands: 6 references</text>'),
    upscale: svg(480, 200, '<rect width="480" height="200" fill="#f2f0ec"/><g shape-rendering="crispEdges">' + [...Array(36)].map((_, i) => `<rect x="${20 + (i % 6) * 34}" y="${16 + Math.floor(i / 6) * 28}" width="34" height="28" fill="${["#6b7f93", "#8c7767", "#a8927e"][i % 3]}"/>`).join("") + '</g><rect x="250" y="16" width="210" height="168" fill="#8c7767"/><circle cx="355" cy="90" r="40" fill="#c9b8a6"/><text x="20" y="196" font-family="sans-serif" font-size="11" fill="#5a5a5a">1024 px</text><text x="250" y="196" font-family="sans-serif" font-size="11" fill="#5a5a5a">4096 px, beside the original</text>'),
  };
  const img = (key, w, h, alt, extra = {}) => ({ type: "image", mime: "image/svg+xml", data: PICS[key], width: w, height: h, alt, ...extra });

  // ---- The verdicts ---------------------------------------------------------------------------
  const VERDICT = {
    ext: ["ok", "An extension"],
    app: ["warn", "Better in the app"],
    later: ["idle", "Needs a later hook point"],
  };
  const PHASE = { 1: "Phase 1", 2: "Phase 2", 3: "Phase 3", 4: "Phase 4", 5: "Phase 5", 6: "Phase 6", later: "Later" };

  // ---- The use cases --------------------------------------------------------------------------
  const GROUPS = [
    ["sources", "Where pictures came from"],
    ["tags", "Tags and names"],
    ["study", "Studying and drawing"],
    ["views", "Seeing the library"],
    ["care", "Library care and other tools"],
  ];
  const run = {
    node: (entry = "server.mjs") => ({ runtime: "node", requires: ">=18", entry, args: ["--port", "{port}"], idleAfterMinutes: 10 }),
    python: (entry = "server.py") => ({ runtime: "python", requires: ">=3.11", entry, args: ["--port", "{port}"], idleAfterMinutes: 10 }),
    exe: (name) => ({ runtime: "exe", entry: { "windows-amd64": `bin/${name}.exe` }, args: ["--port", "{port}"], idleAfterMinutes: 30 }),
  };
  const view = (title, blocks, id = "main") => ({ id, title, blocks });

  const CASES = [
    {
      id: "source-lookup", group: "sources", name: "Source lookup", verdict: "ext", phase: 3, runtime: "Node", size: "about 250 lines",
      for: "Finds where a picture was posted (SauceNAO, IQDB, ASCII2D) and offers the post and its artist as the picture's source. The sample extension of the design.",
      steps: [
        "You pick Find source online on a few pictures, or open the Source lookup part in the viewer.",
        "The app runs source.find once a picture, giving its thumbnail (file.thumbnail) and MD5.",
        "The tool sends the thumbnail to the service and answers with claims: post address, site, artist, similarity.",
        "The app keeps the claims as results; the sources pass reads them as producer extension, capped below a sidecar's weight.",
        "In the viewer part you see the matches, Compare one side by side (a canvas) and Use this source.",
      ],
      manifest: {
        icon: "search", permissions: ["file.facts", "file.md5", "file.thumbnail", "sources.claim", "ui.viewer", "ui.command"], declaresHosts: ["saucenao.com"],
        hooks: ["source.find", "view", "action", "canvas.call"],
        commands: [{ id: "find-source", scope: "files", label: { en: "Find source online" }, max: 50, hook: "source.find" }],
        places: [{ id: "source", in: "viewer", title: { en: "Source lookup" }, kinds: ["image"] }],
        components: [{ id: "compare", entry: "ui/compare/index.html", height: 420 }],
        sourceFind: { onDemand: true, background: false, perMinute: 6 }, run: run.node(),
      },
      preview: view("2 possible sources", [
        { type: "list", items: [{ id: "m1", title: "Sleeping cat study", detail: "example_artist · 91 %", actions: [{ id: "use", label: "Use this source", variant: "primary" }, { id: "compare", label: "Compare" }] }, { id: "m2", title: "danbooru post 4720011", detail: "other_artist · 64 %", actions: [{ id: "use", label: "Use" }] }] },
        { type: "text", muted: true, text: "Looking up sends this picture's thumbnail to SauceNAO." },
      ]),
      limits: ["The service's daily limit: the tool answers rate_limited with retryAfter, and the background line waits.", "Never used by the sources pass itself: the pass only reads what was found (ADR 0032 stays as it is for the app)."],
    },
    {
      id: "archive-matcher", group: "sources", name: "Local archive matcher", verdict: "ext", phase: 2, runtime: "Go, as an exe", size: "300 to 500 lines",
      for: "Matches pictures against archives you already keep (gallery-dl's database, a Hydrus or Eagle library) by MD5 and file name, and gives each match's post and artist as a source. Nothing leaves the machine.",
      steps: [
        "You add the extension and point its settings page at the archives' folders.",
        "It builds an index of MD5 → post from the archives when it starts, and again when they change.",
        "The background source.find line asks it about every picture with no settled site, newest first, many a minute.",
        "It answers from its index in milliseconds; a miss is an empty answer, kept so the picture is not asked again.",
      ],
      manifest: {
        icon: "archive", permissions: ["file.facts", "file.md5", "sources.claim", "ui.settings"], hooks: ["source.find", "view", "action"],
        places: [{ id: "archives", in: "settings", title: { en: "Archives" } }],
        sourceFind: { onDemand: true, background: true, perMinute: 600 }, concurrency: 4, run: run.exe("archive-matcher"),
      },
      preview: view("Archives", [
        { type: "facts", items: [{ label: "Posts indexed", value: "48,210" }, { label: "Matched", value: "9,804" }, { label: "Last read", value: "Today" }] },
        { type: "form", id: "paths", fields: [{ name: "gallery-dl", kind: "text", label: "gallery-dl archive", value: "D:\\Archive\\gallery-dl.sqlite3" }, { name: "hydrus", kind: "text", label: "Hydrus database folder", placeholder: "Not set" }], submit: { id: "save", label: "Save and read again", variant: "primary" } },
      ]),
      code: `// The heart of it: one map lookup a call.
func find(req Request) Reply {
  post, ok := index[req.File.MD5]
  if !ok { return Reply{Claims: []Claim{}} }
  return Reply{Claims: []Claim{{PostURL: post.URL, Artist: post.Artist, Confidence: 0.95}}}
}`,
      limits: ["Its own paths live in its settings view; the app gives it no folder outside its scope.", "Confidence is capped at 0.75 unless you raise the cap for this extension (at most 0.9)."],
    },
    {
      id: "dead-links", group: "sources", name: "Dead link checker", verdict: "ext", phase: 3, runtime: "Node", size: "150 to 250 lines",
      for: "Checks the post addresses your pictures were saved from and lists those that are gone, so you can find another copy while you still can.",
      steps: [
        "You select a folder and run Check links (a command of scope folder).",
        "The tool reads the folder's files and their sources through smidja --json, and asks each address with a HEAD request, a few at a time.",
        "It streams its progress to the Queue line, then answers with a view in a dialog: the dead links, each with its picture.",
        "Tag them lists the dead ones' pictures under a tag of yours, as one step of undo.",
      ],
      manifest: {
        icon: "link", permissions: ["file.facts", "file.sources", "tags.add", "ui.command"], hooks: ["files.command", "action"],
        commands: [{ id: "check-links", scope: "folder", label: { en: "Check saved links" } }], run: run.node(),
      },
      preview: view("4 links are gone", [
        { type: "table", columns: [{ id: "file", label: "Picture", kind: "file", width: "sm" }, { id: "site", label: "Site", width: "word" }, { id: "status", label: "Answer", kind: "status", width: "word" }], rows: [{ id: "a", cells: { file: 101, site: "pixiv", status: { tone: "error", text: "404" } } }, { id: "b", cells: { file: 104, site: "twitter", status: { tone: "warning", text: "Moved" } } }] },
        { type: "actions", align: "end", items: [{ id: "tag", label: "Tag them link gone", variant: "primary" }, { id: "close", label: "Close" }] },
      ]),
      limits: ["The tool, not the app, contacts the sites; the app shows the hosts it declares."],
    },
    {
      id: "wayback", group: "sources", name: "Wayback archiver", verdict: "ext", phase: 2, runtime: "Python", size: "about 120 lines",
      for: "Asks the Internet Archive to keep a copy of the posts your chosen pictures came from.",
      steps: [
        "You pick pictures and run Archive their posts.",
        "The app gives each picture's sources (file.sources); the tool sends each post address to the Archive's save service.",
        "It answers with a toast: how many were saved, how many were already kept.",
      ],
      manifest: {
        icon: "archive", permissions: ["file.facts", "file.sources", "ui.command"], declaresHosts: ["web.archive.org"], hooks: ["files.command"],
        commands: [{ id: "archive", scope: "files", label: { en: "Archive their posts" }, max: 100 }], run: run.python(),
      },
      preview: null,
      toast: "Saved 12 posts in the Wayback Machine; 3 were already kept.",
      limits: ["Slow: the Archive takes seconds a page; the command streams progress and can be cancelled from the Queue."],
    },
    {
      id: "artist-card", group: "sources", name: "Artist profile card", verdict: "later", phase: "later", runtime: "Node", size: "about 200 lines",
      for: "Shows a card for an artist tag: their profiles, other names and recent posts, from your own notes or a site's public profile.",
      steps: [
        "You open an artist tag's panel; the app calls the tag.view place with the tag's name and count.",
        "The tool looks the name up in its own file of profiles, or on a site.",
        "It answers with fields, a list of links and Add these names as aliases.",
      ],
      manifest: { icon: "person", permissions: ["file.facts", "ui.viewer"], hooks: ["view", "action"], laterHooks: ["tag.view"], run: run.node() },
      preview: view("example_artist", [
        { type: "fields", items: [{ label: "pixiv", value: "pixiv.net/users/1234", link: "https://www.pixiv.net/users/1234" }, { label: "Also known as", value: "例のアーティスト, ex_artist" }] },
        { type: "actions", items: [{ id: "aliases", label: "Add these names as aliases" }] },
      ]),
      limits: ["Needs the later place tag.view; until then the same card fits a viewer part for a picture's artist."],
    },
    {
      id: "own-tagger", group: "tags", name: "Your own tagger", verdict: "later", phase: "later", runtime: "Python or Docker", size: "100 lines around a model",
      for: "Runs a tagging model of your choice (a fine-tuned one, one for a style the built-in taggers miss) and offers its tags beside the app's suggestions.",
      steps: [
        "The tagging pass calls tags.suggest for each picture after the app's own taggers, with its preview (file.preview).",
        "The tool runs its model and answers raw tags with confidence and kind.",
        "The app keeps them as evidence of producer extension and merges them by the weight you set for it; Review shows them with the extension's name.",
      ],
      manifest: { icon: "tag", permissions: ["file.facts", "file.preview", "ui.settings"], hooks: ["view"], laterHooks: ["tags.suggest"], laterPermissions: ["tags.suggest"], run: run.python() },
      preview: view("Suggested", [{ type: "tags", names: ["ink wash", "bamboo", "vertical scroll"], confidence: [0.88, 0.74, 0.51] }]),
      limits: ["Needs tags.suggest and its evidence path in the merge; on the GPU it competes with the app's own models, so it waits in the governor's queue."],
    },
    {
      id: "rule-engine", group: "tags", name: "Rule engine", verdict: "ext", phase: 2, runtime: "Python", size: "150 to 300 lines",
      for: "Tags pictures by your own rules as they arrive: everything under Refs/anatomy gets anatomy; a picture tagged hands and feet gets extremities; a new file from pixiv gets to check.",
      steps: [
        "The tool asks for the events files.added and tags.changed.",
        "Each batch names the files; the tool reads their paths and tags with smidja --json.",
        "It applies its rules and writes tags back through smidja, inside the call, so the app names the undo step after it and does not send its own changes back to it.",
        "seq tells it when it missed a batch; on reset it reads the library again.",
      ],
      manifest: { icon: "tag", permissions: ["file.facts", "events.files", "events.tags", "tags.add"], hooks: ["files.added", "tags.changed"], events: ["files.added", "tags.changed"], run: run.python("rules.py") },
      preview: null,
      code: `RULES = [
  (lambda f: f["path"].startswith("Refs/anatomy/"), "anatomy"),
  (lambda f: {"hands", "feet"} <= set(f["tags"]),   "extremities"),
]
def on_event(data):
  for change in data.get("changes", []):
    f = smidja("file", change["ref"])
    add = [tag for test, tag in RULES if test(f) and tag not in f["tags"]]
    if add: smidja("tag", "add", str(f["ref"]), *add)`,
      limits: ["Events carry refs, not pictures: the rules read what they need through smidja.", "Its own writes are left out of its own events (the loop guard)."],
    },
    {
      id: "tag-translator", group: "tags", name: "Tag translator", verdict: "ext", phase: 3, runtime: "Python", size: "200 to 300 lines",
      for: "Turns Japanese, Chinese and Korean raw tags from sidecars into your tag names and aliases, from a dictionary you keep.",
      steps: [
        "You pick pictures and run Translate tags.",
        "The app gives their sidecars' raw names (file.sources); the tool looks each up in its dictionary.",
        "It answers with a dialog: each raw name, the name it found, Accept.",
        "Accept adds the tags as one step of undo; a name your library lacks is refused with the closest ones, so nothing new is made by accident.",
      ],
      manifest: { icon: "language", permissions: ["file.facts", "file.sources", "tags.add", "ui.command"], hooks: ["files.command", "action"], commands: [{ id: "translate", scope: "files", label: { en: "Translate tags" }, max: 200 }], run: run.python() },
      preview: view("6 names found", [
        { type: "table", columns: [{ id: "raw", label: "Raw tag" }, { id: "name", label: "Your tag" }, { id: "files", label: "Pictures", kind: "number", align: "end", width: "short" }], rows: [{ id: "a", cells: { raw: "猫", name: "cat", files: 14 } }, { id: "b", cells: { raw: "水彩", name: "watercolour", files: 6 } }, { id: "c", cells: { raw: "厚塗り", name: "painterly", files: 3 } }], select: "many" },
        { type: "actions", align: "end", items: [{ id: "accept", label: "Add the ticked tags", variant: "primary" }] },
      ]),
      limits: ["The dictionary is the tool's; the app's own alias list stays the app's (the tool may print smidja commands to add aliases)."],
    },
    {
      id: "wiki", group: "tags", name: "Series and character wiki", verdict: "later", phase: "later", runtime: "Python", size: "about 250 lines",
      for: "Shows what a series or character tag is, from a local dump of a wiki: the series, the characters, their other names.",
      steps: ["You open a character tag's panel; tag.view asks the tool.", "It reads its local dump and answers with fields and the related names.", "Add as aliases and Link to series are actions that print the smidja commands or add tags."],
      manifest: { icon: "book", permissions: ["file.facts", "ui.viewer"], hooks: ["view", "action"], laterHooks: ["tag.view"], run: run.python() },
      preview: view("Nausicaä", [{ type: "fields", items: [{ label: "Series", value: "Nausicaä of the Valley of the Wind" }, { label: "Also known as", value: "ナウシカ" }] }]),
      limits: ["Needs tag.view."],
    },
    {
      id: "tag-sync", group: "tags", name: "Tag sync to another program", verdict: "ext", phase: 2, runtime: "Python", size: "200 to 400 lines",
      for: "Keeps another program's tags (Eagle, digiKam, a Lightroom catalogue) in step with yours, one way.",
      steps: [
        "The tool asks for tags.changed, vocabulary.changed, files.moved and files.removed.",
        "Each change is written to the other program by its own means (its API, its database, XMP beside the file).",
        "A rename in your vocabulary renames there; a moved file is found there again by its path.",
        "A gap in seq, or reset, makes it compare everything once.",
      ],
      manifest: { icon: "sync", permissions: ["file.facts", "events.files", "events.tags"], hooks: ["tags.changed", "vocabulary.changed", "files.moved", "files.removed"], events: ["tags.changed", "vocabulary.changed", "files.moved", "files.removed"], run: run.python("sync.py") },
      preview: null,
      limits: ["One way only: the other program's changes come back as your own writes through smidja, if at all.", "Writing XMP beside your files is the tool's act, outside the app's file log."],
    },
    {
      id: "pose", group: "study", name: "Pose and anatomy overlay", verdict: "ext", phase: 4, runtime: "Python", size: "200 lines around a pose model",
      for: "Draws the figure's skeleton over a picture and finds pictures with a similar pose.",
      steps: [
        "You open the Pose part in the viewer; view gives the tool the picture's preview (wantsPreview).",
        "The tool runs a pose model and answers with an image: the picture with the skeleton drawn, each joint a hotspot.",
        "Similar poses compares the pose with the ones it has kept and answers with a files block.",
      ],
      manifest: { icon: "figure", permissions: ["file.facts", "file.preview", "ui.viewer"], hooks: ["view", "action"], places: [{ id: "pose", in: "viewer", title: { en: "Pose" }, kinds: ["image"], wantsPreview: true }], run: run.python() },
      preview: view("", [img("pose", 480, 320, "The figure's pose drawn over the picture"), { type: "actions", items: [{ id: "similar", label: "Similar poses" }] }]),
      limits: ["A model of its own on the GPU or CPU; the app does not share its runners with a tool."],
    },
    {
      id: "notan", group: "study", name: "Value and notan study", verdict: "app", phase: 4, runtime: "Python", size: "about 120 lines",
      for: "Shows the picture in two, three or five values, to see its big shapes and its light.",
      steps: ["A viewer part with a slider for the number of values and one for the threshold.", "Each change is an action; the tool answers with a patch replacing the image.", "Save as a study writes nothing: the picture is the tool's to keep."],
      manifest: { icon: "contrast", permissions: ["file.facts", "file.preview", "ui.viewer"], hooks: ["view", "action"], places: [{ id: "values", in: "viewer", title: { en: "Values" }, kinds: ["image"], wantsPreview: true }], run: run.python() },
      preview: view("", [img("notan", 480, 320, "The picture in three values"), { type: "form", id: "values", fields: [{ name: "steps", kind: "segmented", label: "Values", value: "3", options: [{ value: "2", label: "2" }, { value: "3", label: "3" }, { value: "5", label: "5" }] }, { name: "at", kind: "slider", label: "Threshold", min: 0, max: 100, value: 45, unit: "%" }] }]),
      why: "Core to studying references, and a round trip a slider move is slow; the viewer can do it on the GPU at once. Worth an extension only as a prototype.",
    },
    {
      id: "harmony", group: "study", name: "Colour harmony", verdict: "ext", phase: 5, runtime: "Node", size: "about 150 lines",
      for: "Shows where a picture's colours sit on the colour wheel and which harmony they make (complementary, analogous, triad).",
      steps: ["view gives the tool the thumbnail; it reads the palette, or takes the app's (the app already keeps one).", "It answers with swatches and a chart of the hues, and a line naming the harmony.", "Find this harmony opens a search by palette."],
      manifest: { icon: "palette", permissions: ["file.facts", "file.thumbnail", "ui.viewer"], hooks: ["view", "action"], places: [{ id: "harmony", in: "viewer", title: { en: "Harmony" }, kinds: ["image"] }], run: run.node() },
      preview: view("Split complementary", [
        { type: "swatches", strip: true, colours: [{ hex: "#6b7f93", share: 0.52 }, { hex: "#8c7767", share: 0.31 }, { hex: "#e9e4dc", share: 0.17 }] },
        { type: "chart", kind: "bar", title: "Hue, by share of the picture", series: [{ name: "Share", points: [{ x: "Red", y: 4 }, { x: "Orange", y: 31 }, { x: "Yellow", y: 6 }, { x: "Green", y: 2 }, { x: "Blue", y: 52 }, { x: "Violet", y: 5 }] }] },
      ]),
      limits: ["The app's own palette is in the viewer already; this adds the wheel and the name of the harmony."],
    },
    {
      id: "composition", group: "study", name: "Composition guides", verdict: "app", phase: 4, runtime: "Python", size: "about 100 lines",
      for: "Draws thirds, the golden section, diagonals and the picture's focal point over it.",
      steps: ["A viewer part with the guides to show.", "The tool draws them over the preview and answers with an image.", "A switch changes the guides; each is an action answered with a patch."],
      manifest: { icon: "grid", permissions: ["file.facts", "file.preview", "ui.viewer"], hooks: ["view", "action"], places: [{ id: "guides", in: "viewer", title: { en: "Guides" }, kinds: ["image"], wantsPreview: true }], run: run.python() },
      preview: view("", [img("composition", 480, 320, "Thirds and diagonals over the picture"), { type: "form", id: "show", fields: [{ name: "kind", kind: "segmented", label: "Guides", value: "thirds", options: [{ value: "thirds", label: "Thirds" }, { value: "golden", label: "Golden" }, { value: "diagonal", label: "Diagonals" }] }] }]),
      why: "Lines over the picture belong to the viewer's own overlay, drawn at any zoom; an image from a tool is fixed at one size.",
    },
    {
      id: "depth", group: "study", name: "Depth map and lighting", verdict: "ext", phase: 6, runtime: "Python", size: "150 lines and a canvas of 200",
      for: "Estimates a picture's depth and lets you move a light over it, to study its forms.",
      steps: ["view asks the tool for the depth map, made by a depth model from the preview.", "It answers with the map as an image, and a canvas that lights the picture by the map.", "Dragging in the canvas moves the light; the canvas does the drawing, the tool only made the map."],
      manifest: { icon: "light", permissions: ["file.facts", "file.preview", "ui.viewer"], hooks: ["view", "canvas.call"], places: [{ id: "depth", in: "viewer", title: { en: "Depth" }, kinds: ["image"], wantsPreview: true }], components: [{ id: "relight", entry: "ui/relight/index.html", height: 320 }], run: run.python() },
      preview: view("", [img("depth", 480, 320, "The picture's estimated depth, near in white")]),
      limits: ["The canvas gets the preview through the bridge, never by an address."],
    },
    {
      id: "gesture", group: "study", name: "Gesture drawing timer", verdict: "ext", phase: 6, runtime: "Node", size: "about 80 lines and a canvas of 250",
      for: "Shows pictures from a search or a tag one after another for 30 seconds, 1, 2 or 5 minutes, for gesture drawing.",
      steps: [
        "A tab: a form for the search, the time and the count.",
        "Start answers with a canvas, handed the files the search found.",
        "The canvas asks the app for each picture through the bridge (library.read), shows it, counts down, and moves on; Pause and Skip are its own buttons.",
        "At the end it shows the session's pictures as a files block, so you can open one.",
      ],
      manifest: { icon: "timer", permissions: ["file.facts", "library.read", "ui.tab"], hooks: ["view", "action"], places: [{ id: "session", in: "tab", title: { en: "Gesture drawing" } }], components: [{ id: "timer", entry: "ui/timer/index.html", height: 640 }], run: run.node() },
      preview: view("Session", [
        { type: "form", id: "session", fields: [{ name: "search", kind: "text", label: "Pictures", value: "tag:figure tag:photo" }, { name: "time", kind: "segmented", label: "Each", value: "60", options: [{ value: "30", label: "30 s" }, { value: "60", label: "1 min" }, { value: "120", label: "2 min" }, { value: "300", label: "5 min" }] }, { name: "count", kind: "number", label: "How many", value: 20, min: 1, max: 200 }], submit: { id: "start", label: "Start", variant: "primary" } },
        { type: "canvas", component: "timer", height: 300, data: { search: "tag:figure tag:photo", each: 60 } },
      ]),
      limits: ["Keys stay in the canvas while it has the focus; Escape gives the focus back to the tab."],
    },
    {
      id: "comparison", group: "study", name: "Drawing comparison", verdict: "ext", phase: 6, runtime: "Node", size: "about 60 lines and a canvas of 300",
      for: "Lays your drawing over the reference, with opacity and alignment, to see where proportions went off.",
      steps: ["A tab opened on a reference; Choose your drawing picks a picture of the library (a file field).", "The canvas gets both pictures through the bridge and draws them over each other.", "Dragging aligns them; a slider sets the opacity; Difference shows where they differ."],
      manifest: { icon: "layers", permissions: ["file.facts", "library.read", "ui.tab"], hooks: ["view", "action"], places: [{ id: "compare", in: "tab", title: { en: "Compare a drawing" } }], components: [{ id: "overlay", entry: "ui/overlay/index.html", height: 600 }], run: run.node() },
      preview: view("", [{ type: "form", id: "pick", fields: [{ name: "drawing", kind: "file", label: "Your drawing", value: 103 }] }, { type: "canvas", component: "overlay", height: 260 }]),
      limits: ["Your drawing must be in the library to be chosen; the canvas never reads the disk."],
    },
    {
      id: "study-sheet", group: "study", name: "Study sheet", verdict: "ext", phase: 4, runtime: "Python", size: "about 200 lines",
      for: "Lays out references chosen by tag or palette on one printable sheet.",
      steps: ["You select pictures and run Make a study sheet; its ask form asks for the paper and the columns.", "The tool reads the thumbnails or previews and lays them out.", "It answers with a dialog showing the sheet; Save puts a PDF where the tool keeps its own files."],
      manifest: { icon: "print", permissions: ["file.facts", "file.thumbnail", "ui.command"], hooks: ["files.command", "action"], commands: [{ id: "sheet", scope: "files", label: { en: "Make a study sheet" }, max: 48, ask: { type: "form", id: "sheet", fields: [{ name: "paper", kind: "select", label: "Paper", value: "a4", options: [{ value: "a4", label: "A4" }, { value: "a3", label: "A3" }] }, { name: "columns", kind: "number", label: "Columns", value: 3, min: 1, max: 6 }] } }], run: run.python() },
      preview: view("Hands: 6 references", [img("sheet", 480, 340, "Six references laid out on a sheet"), { type: "actions", align: "end", items: [{ id: "save", label: "Save as PDF", variant: "primary" }] }]),
      limits: ["The PDF is the tool's file, outside the library; with files.create (later) it could go beside your pictures."],
    },
    {
      id: "sequence-steps", group: "study", name: "A sequence's steps", verdict: "ext", phase: 4, runtime: "Python", size: "about 150 lines",
      for: "For a sequence (a painting's progress shots), marks what changed from one step to the next.",
      steps: ["A viewer part on a picture of a sequence; the tool reads the sequence's files through smidja.", "It compares each step with the one before and answers with an image strip, each change boxed, each step a file hotspot."],
      manifest: { icon: "steps", permissions: ["file.facts", "file.thumbnail", "ui.viewer"], hooks: ["view"], places: [{ id: "steps", in: "viewer", title: { en: "Steps" }, kinds: ["image"] }], run: run.python() },
      preview: view("4 steps", [img("sequence", 480, 200, "Four steps of a sequence with the changes boxed", { hotspots: [{ shape: "rect", coords: [12, 30, 117, 170], label: "Step 1", file: 101 }, { shape: "rect", coords: [129, 30, 234, 170], label: "Step 2", file: 102 }] })]),
      limits: [],
    },
    {
      id: "similarity-map", group: "views", name: "Similarity map", verdict: "ext", phase: 4, runtime: "Python", size: "about 200 lines",
      for: "Lays a folder or a search out on a map where similar pictures sit together, with groups named.",
      steps: ["A tab opened on a search; the tool reads the files' embeddings or thumbnails through smidja.", "It reduces them to two dimensions (UMAP) and draws the map as an image, each picture a file hotspot.", "A click opens the picture; Tag this group is an action on a region."],
      manifest: { icon: "map", permissions: ["file.facts", "file.thumbnail", "library.read", "ui.tab"], hooks: ["view", "action"], places: [{ id: "map", in: "tab", title: { en: "Similarity map" } }], run: run.python() },
      preview: view("Refs/animals, 412 pictures", [img("map", 480, 300, "Pictures laid out by likeness", { hotspots: [{ shape: "rect", coords: [60, 60, 94, 86], label: "cat-01.jpg", file: 101 }, { shape: "rect", coords: [300, 70, 334, 96], label: "pose-3.webp", file: 104 }] })]),
      limits: ["A canvas would let you pan and zoom; an image with hotspots is enough for a few hundred pictures."],
    },
    {
      id: "batch-timeline", group: "views", name: "Batch timeline", verdict: "ext", phase: 5, runtime: "Node", size: "about 100 lines",
      for: "Shows when pictures came in, by week and by site, to see your collecting over time.",
      steps: ["A tab; the tool reads added dates and sources through smidja.", "It answers with a chart; a bar's click opens a search for that week."],
      manifest: { icon: "chart", permissions: ["file.facts", "library.read", "ui.tab"], hooks: ["view", "action"], places: [{ id: "timeline", in: "tab", title: { en: "Batch timeline" } }], run: run.node() },
      preview: view("Last six weeks", [{ type: "chart", kind: "bar", title: "Pictures added each week", series: [{ name: "Added", points: [{ x: "w44", y: 120 }, { x: "w45", y: 340 }, { x: "w46", y: 90 }, { x: "w47", y: 610 }, { x: "w48", y: 210 }, { x: "w49", y: 160 }] }] }]),
      limits: [],
    },
    {
      id: "quality", group: "care", name: "Quality checker", verdict: "app", phase: 3, runtime: "Python", size: "about 200 lines",
      for: "Finds blurry, tiny and watermarked pictures and tags them for you to look at. It never deletes.",
      steps: ["You run Check quality on a folder.", "The tool measures sharpness and size and looks for a watermark.", "It answers with a dialog of the pictures found, ticked; Tag the ticked adds a tag as one step of undo."],
      manifest: { icon: "check", permissions: ["file.facts", "file.thumbnail", "tags.add", "ui.command"], hooks: ["files.command", "action"], commands: [{ id: "quality", scope: "folder", label: { en: "Check quality" } }], run: run.python() },
      preview: view("9 pictures to look at", [{ type: "files", refs: [101, 102, 104, 105], size: "small", select: "many", open: false }, { type: "actions", align: "end", items: [{ id: "tag", label: "Tag the ticked low quality", variant: "primary" }] }]),
      why: "Belongs beside the duplicates and look-alikes, which already decide which copy to keep; there it could say which of two copies is sharper.",
    },
    {
      id: "upscale", group: "care", name: "Upscale suggestions", verdict: "later", phase: "later", runtime: "Python or Docker", size: "about 150 lines around a model",
      for: "Makes a larger copy of a small picture with an upscaling model, beside the original, never over it.",
      steps: ["You run Upscale on a few pictures; the tool reads them (file.path).", "It answers with a dialog: before and after, Keep or Discard.", "Keep makes the new file through files.create (later), recorded in the file log; the scan finds it as any new file."],
      manifest: { icon: "zoom", permissions: ["file.facts", "file.path", "ui.command"], laterPermissions: ["files.create"], hooks: ["files.command", "action"], commands: [{ id: "upscale", scope: "files", label: { en: "Upscale" }, max: 10 }], run: run.python() },
      preview: view("cat-01.jpg", [img("upscale", 480, 200, "The picture before and after upscaling"), { type: "actions", align: "end", items: [{ id: "keep", label: "Keep the larger copy", variant: "primary" }, { id: "discard", label: "Discard" }] }]),
      limits: ["Needs files.create; until then the tool can only save the copy in a folder of its own, which the scan then finds."],
    },
    {
      id: "export", group: "care", name: "Export to other tools", verdict: "ext", phase: 3, runtime: "Node", size: "100 to 200 lines a target",
      for: "Sends a selection to PureRef as a board, to Krita as a reference set, or to Anki as cards with their tags.",
      steps: ["You pick pictures and run Export to…; its ask form asks for the target and where to put the result.", "The tool reads the pictures (file.path) and writes the board, the set or the deck in the target's format.", "It answers with a toast naming the file it made, and Open folder."],
      manifest: { icon: "export", permissions: ["file.facts", "file.path", "ui.command"], hooks: ["files.command"], commands: [{ id: "export", scope: "files", label: { en: "Export to…" }, max: 500, ask: { type: "form", id: "export", fields: [{ name: "target", kind: "segmented", label: "To", value: "pureref", options: [{ value: "pureref", label: "PureRef" }, { value: "krita", label: "Krita" }, { value: "anki", label: "Anki" }] }] } }], run: run.node() },
      preview: null,
      toast: "Made a PureRef board of 24 pictures: hands.pur",
      limits: ["The files it writes are its own, outside the app's file log; it reads yours, never writes them."],
    },
    {
      id: "face-names", group: "care", name: "Names for face groups", verdict: "later", phase: "later", runtime: "Python", size: "about 150 lines around a face model",
      for: "Names unnamed face groups by comparing them with a folder of named portraits you keep.",
      steps: ["faces.view (later) calls the tool with a group; it compares the group's faces with its portraits.", "It answers with the likely names and their scores; Use this name names the group, as your own step."],
      manifest: { icon: "face", permissions: ["file.facts", "file.thumbnail", "ui.viewer"], hooks: ["view", "action"], laterHooks: ["faces.view"], run: run.python() },
      preview: view("Group of 38 faces", [{ type: "list", items: [{ id: "n1", title: "Model A", detail: "0.82", actions: [{ id: "use", label: "Use this name", variant: "primary" }] }, { id: "n2", title: "Model B", detail: "0.41" }] }]),
      limits: ["Needs faces.view; faces stay on the machine as the app's own face work does."],
    },
  ];

  // ---- What cannot be an extension ------------------------------------------------------------
  const NOT = [
    ["Sort my downloads into folders", "Moving or renaming files is never offered to an extension (ADR 0033, 0050)", "A rule engine that tags; you move by a saved search, or with smidja yourself"],
    ["Delete the worse duplicate", "No tool deletes; only you send a file to the recycle bin", "The Duplicates view; a tool may tag the worse one"],
    ["Download a post's full-size picture", "The app has no downloader (ADR 0032)", "The tool downloads into a folder of its own; the scan finds the file"],
    ["Change a tag before it is written", "No hook point holds back your write", "React to tags.changed and answer with a write of its own"],
    ["Read the embedded parameters of AI pictures", "Possible, but the metadata panel's job", "Built into the metadata reader"],
  ];

  // ---- Building the page -----------------------------------------------------------------------
  const manifestOf = (c) => {
    const { laterHooks, laterPermissions, ...m } = c.manifest;
    const out = { protocol: [1], id: c.id, version: "0.1.0", name: { en: c.name }, about: { en: c.for.split(". ")[0].replace(/\.$/, "") + "." }, ...m };
    if (laterHooks) out.hooks = [...out.hooks, ...laterHooks];
    if (laterPermissions) out.permissions = [...out.permissions, ...laterPermissions];
    return out;
  };
  const status = ([tone, text]) => `<span class="ap-status ap-status--${tone}"><i></i><span>${esc(text)}</span></span>`;
  const codes = (list) => list.map((x) => `<code>${esc(x)}</code>`).join(", ");
  const placeOf = (c) => {
    const p = c.manifest.places?.[0];
    if (p) return { viewer: "Viewer part", tab: "Tool tab", settings: "Settings page" }[p.in];
    if (c.manifest.laterHooks?.some((h) => h.endsWith(".view"))) return "Tag or face panel";
    if (c.manifest.commands) return c.preview ? "Command, then a dialog" : "Command, then a toast";
    return "None: in the background";
  };
  const hooksOf = (c) => [...c.manifest.hooks, ...(c.manifest.laterHooks ?? [])];

  const overview = () => `<div class="xp-table"><table class="stack"><thead><tr><th>Use case</th><th>Hook points</th><th>Where</th><th>Needs</th><th>Verdict</th></tr></thead><tbody>${CASES.map(
    (c) => `<tr><td><a href="#uc-${esc(c.id)}">${esc(c.name)}</a></td><td>${codes(hooksOf(c))}</td><td>${esc(placeOf(c))}</td><td class="xp-nowrap">${esc(PHASE[c.phase])}</td><td>${status(VERDICT[c.verdict])}</td></tr>`,
  ).join("")}</tbody></table></div>`;

  const facts = (c) =>
    `<dl class="ap-facts" style="grid-template-columns:repeat(auto-fit,minmax(150px,1fr))">${[
      ["Where", placeOf(c)],
      ["Runtime", c.runtime],
      ["The app needs", PHASE[c.phase]],
      ["The tool", c.size],
    ].map(([l, v]) => `<div class="ap-fact"><dt>${esc(l)}</dt><dd>${esc(v)}</dd></div>`).join("")}</dl>`;

  const previewOf = (c) => {
    if (c.preview) return `<div class="xp-place">${renderPlace(c.name, c.preview)}</div>`;
    if (c.toast) return `<div class="xp-place xp-uc-toast"><div class="ap-toast" role="status"><span class="ap-toast__text">${esc(c.toast)}</span></div><span class="xp-uc-note">No view: a command answered with a toast.</span></div>`;
    return `<div class="xp-place xp-uc-toast"><span class="xp-uc-note">No view: it works in the background, on events. What it does shows as your tags changing, and its line in the Queue.</span></div>`;
  };

  const caseSection = (c) => {
    const m = manifestOf(c);
    const later = [...(c.manifest.laterHooks ?? []), ...(c.manifest.laterPermissions ?? [])];
    return `<section class="xp-uc" id="uc-${esc(c.id)}">
<h3 class="xp-uc__title">${esc(c.name)}</h3>
<p class="xp-block-meta">${status(VERDICT[c.verdict])}<span>Hook points: ${codes(hooksOf(c))}</span></p>
<p>${esc(c.for)}</p>
${facts(c)}
${c.why ? `<div class="ap-banner ap-banner--warn" role="note">${icon(ICONS.info)}<span class="ap-banner__text">${esc(c.why)}</span></div>` : ""}
<h4>How it works</h4>
<ol class="xp-uc__steps">${c.steps.map((s) => `<li>${esc(s)}</li>`).join("")}</ol>
<p class="xp-uc__perm">Asks for ${codes(m.permissions)}.${later.length ? ` Not yet in the protocol: ${codes(later)}.` : ""}</p>
<div class="xp-pair">${previewOf(c)}<div class="ap-snippet"><span class="ap-snippet__label">extension.json</span><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">${json(m)}</pre></div></div></div>
${c.code ? `<div class="ap-snippet"><span class="ap-snippet__label">The heart of the tool</span><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">${esc(c.code)}</pre></div></div>` : ""}
${c.limits?.length ? `<h4>Limits</h4><ul>${c.limits.map((l) => `<li>${esc(l)}</li>`).join("")}</ul>` : ""}
</section>`;
  };

  // Each part is drawn where the page has its place: this page has all of them; the site's guide (internal/productsite)
  // places them in its article of ideas, with these same files.
  const fill = (selector, html) => {
    const el = document.querySelector(selector);
    if (el) el.innerHTML = html;
  };
  const counts = Object.fromEntries(Object.keys(VERDICT).map((k) => [k, CASES.filter((c) => c.verdict === k).length]));
  fill("[data-counts]", `<dl class="ap-facts" style="grid-template-columns:repeat(auto-fit,minmax(150px,1fr))">${[
    ["Ideas", String(CASES.length), "in five groups"],
    ["As extensions", String(counts.ext), "with the hook points designed now"],
    ["Need a later hook point", String(counts.later), "tag.view, faces.view, tags.suggest, files.create"],
    ["Better in the app", String(counts.app), "drawn as extensions only to try them"],
  ].map(([l, v, n]) => `<div class="ap-fact"><dt>${esc(l)}</dt><dd>${esc(v)}</dd><dd class="ap-fact__note">${esc(n)}</dd></div>`).join("")}</dl>`);
  fill("[data-overview]", overview());
  fill("[data-cases]", GROUPS.map(
    ([g, title]) => `<h2 id="g-${g}">${esc(title)}</h2>${CASES.filter((c) => c.group === g).map(caseSection).join("")}`,
  ).join(""));
  fill("[data-not]", NOT.map(([what, why, instead]) => `<tr><td>${esc(what)}</td><td>${esc(why)}</td><td>${esc(instead)}</td></tr>`).join(""));

  const rail = [["Overview", [["overview", "All the ideas"], ["how", "How to read a case"]]], ...GROUPS.map(([g, t]) => [t, CASES.filter((c) => c.group === g).map((c) => [`uc-${c.id}`, c.name])]), ["And", [["not", "What cannot be one"]]]]
    .map(([title, links]) => `<div class="ap-heading ap-heading--l3"><div class="ap-heading__line"><h3 class="ap-heading__title">${esc(title)}</h3></div></div><div class="site-rows">${links.map(([id, label]) => `<a class="ap-row" href="#${esc(id)}"><span class="ap-row__label">${esc(label)}</span></a>`).join("")}</div>`)
    .join("");
  for (const el of document.querySelectorAll("[data-rail]")) el.innerHTML = rail;

  // The canvases a preview holds: a still of what the extension's component would draw.
  const STILLS = {
    timer: (g, w, h) => {
      g.fillStyle = "#6b7f93"; g.fillRect(w * 0.3, h * 0.08, w * 0.4, h * 0.84);
      g.lineWidth = 10; g.strokeStyle = "#e9e4dc"; g.beginPath(); g.arc(w * 0.14, h * 0.22, 48, 0, Math.PI * 2); g.stroke();
      g.strokeStyle = "#ff5c8a"; g.beginPath(); g.arc(w * 0.14, h * 0.22, 48, -Math.PI / 2, Math.PI * 0.9); g.stroke();
      g.fillStyle = "#151515"; g.font = "600 28px sans-serif"; g.textAlign = "center"; g.fillText("0:42", w * 0.14, h * 0.22 + 10);
    },
    overlay: (g, w, h) => {
      g.fillStyle = "#8c7767"; g.fillRect(w * 0.25, h * 0.1, w * 0.5, h * 0.8);
      g.globalAlpha = 0.5; g.strokeStyle = "#151515"; g.lineWidth = 4; g.strokeRect(w * 0.28, h * 0.14, w * 0.47, h * 0.78); g.globalAlpha = 1;
    },
  };
  for (const c of document.querySelectorAll("[data-canvas]")) {
    const draw = STILLS[c.dataset.canvas];
    const el = c.querySelector("canvas");
    if (draw && el) draw(el.getContext("2d"), el.width, el.height);
  }
  window.SMIDJA_USE_CASES = CASES.map((c) => ({ id: c.id, later: Boolean(c.manifest.laterHooks || c.manifest.laterPermissions), manifest: manifestOf(c), preview: c.preview }));
}
