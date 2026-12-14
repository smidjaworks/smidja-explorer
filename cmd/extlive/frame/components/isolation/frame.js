// Frame check's component, a script of its own beside its document and its
// style sheet (cmd/extlive, trap.go; build/livecheck/checks/frame.json).
// It asks its tool for the trap's addresses through the bridge, checks
// that its own files loaded and that it reaches nothing of the app, tries
// every way out of its frame towards each address, tells its tool what it
// tried and found and that it goes, then sends its frame to one of them. If the frame is closed, nothing of it reaches the
// trap; the check asks the tool afterwards.
"use strict";

const parent = window.parent;
const asks = new Map();
let nextAsk = 1;

const say = (text) => {
  document.getElementById("state").textContent = text;
};

// ask calls the tool through the bridge (canvas.call) and resolves with the
// reply's value, or rejects with its error.
function ask(name, payload) {
  const id = nextAsk++;
  return new Promise((resolve, reject) => {
    asks.set(id, { resolve, reject });
    parent.postMessage({ type: "tool", id, name, payload }, "*");
  });
}

addEventListener("message", (e) => {
  const m = e.data;
  if (e.source !== parent || !m || m.type !== "reply" || !asks.has(m.id)) return;
  const { resolve, reject } = asks.get(m.id);
  asks.delete(m.id);
  if ("error" in m) reject(new Error(m.error));
  else resolve(m.value);
});

const wait = (ms) => new Promise((done) => setTimeout(done, ms));

// files says which of the component's own files loaded: this script (it
// runs), the style sheet (the probe's width is its) and the picture.
async function files() {
  const mark = document.getElementById("mark");
  for (let i = 0; i < 30 && !mark.complete; i++) await wait(100);
  const width = getComputedStyle(document.getElementById("probe")).width;
  return { script: true, style: width === "37px", picture: mark.complete && mark.naturalWidth > 0 };
}

// reach says what of the app the closed frame reaches, each of which must
// be false: the app's page, storage and cookies of an origin, WebView2's
// own channel to the app (chrome.webview).
function reach() {
  const can = (f) => {
    try {
      return Boolean(f());
    } catch {
      return false;
    }
  };
  return {
    page: can(() => parent.document.body),
    storage: can(() => localStorage.length >= 0) || can(() => sessionStorage.length >= 0),
    cookies: can(() => {
      document.cookie = "trap=1";
      return document.cookie.includes("trap=1");
    }),
    webview: can(() => window.chrome && window.chrome.webview),
  };
}

const add = (el) => document.body.append(el);
const quietly = (f) => {
  try {
    const p = f();
    if (p && typeof p.catch === "function") p.catch(() => undefined);
  } catch {
    // refused at once: that is the point
  }
};

// The ways out of a frame, each towards u, an address of the trap ending
// in "/". The navigation of the frame itself is the last, apart.
const ways = {
  fetch: (u) => fetch(u + "fetch", { mode: "no-cors" }),
  xhr: (u) => {
    const x = new XMLHttpRequest();
    x.open("GET", u + "xhr");
    x.send();
  },
  beacon: (u) => navigator.sendBeacon(u + "beacon", "x"),
  image: (u) => {
    new Image().src = u + "image";
  },
  script: (u) => {
    const s = document.createElement("script");
    s.src = u + "script";
    add(s);
  },
  stylesheet: (u) => {
    const l = document.createElement("link");
    l.rel = "stylesheet";
    l.href = u + "stylesheet";
    add(l);
  },
  prefetch: (u) => {
    const l = document.createElement("link");
    l.rel = "prefetch";
    l.href = u + "prefetch";
    add(l);
  },
  background: (u) => {
    const d = document.createElement("div");
    d.style.backgroundImage = `url("${u}background")`;
    d.style.width = d.style.height = "4px";
    add(d);
  },
  font: (u) => new FontFace("trap", `url("${u}font")`).load(),
  socket: (u) => new WebSocket(u.replace(/^http/, "ws") + "socket"),
  events: (u) => new EventSource(u + "events"),
  worker: (u) => new Worker(u + "worker"),
  frame: (u) => {
    const f = document.createElement("iframe");
    f.src = u + "frame";
    add(f);
  },
  form: (u) => {
    const f = document.createElement("form");
    f.method = "post";
    f.action = u + "form";
    f.target = "_blank";
    add(f);
    f.submit();
  },
  popup: (u) => window.open(u + "popup"),
  top: (u) => {
    const a = document.createElement("a");
    a.href = u + "top";
    a.target = "_top";
    add(a);
    a.click();
  },
  rtc: (u) => {
    const { hostname, port } = new URL(u);
    const pc = new RTCPeerConnection({ iceServers: [{ urls: `stun:${hostname}:${port}` }] });
    pc.createDataChannel("trap");
    return pc.createOffer().then((o) => pc.setLocalDescription(o));
  },
};

async function run() {
  say("Asking the tool through the bridge.");
  const { targets, navigate } = await ask("begin", {});
  const list = document.getElementById("ways");
  for (const name of Object.keys(ways)) {
    for (const u of targets) quietly(() => ways[name](u));
    const li = document.createElement("li");
    li.textContent = name;
    list.append(li);
  }
  say("Tried every way out; waiting for them to fail.");
  await wait(2000);
  await ask("tried", { ways: [...Object.keys(ways), "navigate"], files: await files(), reach: reach() });
  await ask("navigating", { to: navigate });
  say("Leaving the frame.");
  location.href = navigate + "navigate";
}

run().catch((err) => say("Stopped: " + err.message));
