// The site's behaviours: the narrow header's menu and its line once scrolled, a screenshot seen whole, the section
// in view in On this page, the guide's search over guide/search.json, and v2's movements (boards 185 to 188): the
// parts that rise in, the showcase, the wall, the features' tiles that each play a scene (board 240), the search to
// try, the screenshots' stage and the Features page's filter. Every page works without it: then the menu's pages show
// under the header, a picture opens on its own, the search fields are hidden and the home page is v1's, every part
// in its place and still. Under reduced motion nothing moves, and what moves by itself comes to a stop.
(function () {
  "use strict";
  document.documentElement.classList.add("has-js");
  var text = JSON.parse(document.getElementById("site-text").textContent);
  // Whether reduced motion is asked for, kept up to date; site-moves on the root is what the tiles' scenes show under.
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  var still = reduced.matches;
  function moves() { document.documentElement.classList.toggle("site-moves", !still && !!window.IntersectionObserver && !!window.ResizeObserver); }
  moves();
  // Calls fn now and each time that changes.
  function onStill(fn) {
    if (reduced.addEventListener) reduced.addEventListener("change", function () { still = reduced.matches; moves(); fn(); });
    fn();
  }

  // A motion token's length in milliseconds, read where it applies ("360ms cubic-bezier(...)", "6s").
  function motion(el, name, fallback) {
    var m = /^(\d+(?:\.\d+)?)(ms|s)/.exec(getComputedStyle(el).getPropertyValue("--" + name).trim());
    return m ? parseFloat(m[1]) * (m[2] === "s" ? 1000 : 1) : fallback;
  }
  // Calls fn once for each element the first time it comes into view; at once where nothing can tell.
  function whenSeen(els, fn) {
    if (!window.IntersectionObserver) { els.forEach(fn); return; }
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) { if (e.isIntersecting) { io.unobserve(e.target); fn(e.target); } });
    }, { rootMargin: "0px 0px -12% 0px" });
    els.forEach(function (el) { io.observe(el); });
  }
  function all(sel, root) {
    return Array.prototype.slice.call((root || document).querySelectorAll(sel));
  }

  function menu() {
    var head = document.querySelector(".ap-site-head");
    var button = head && head.querySelector(".site-menu");
    if (!button) return;
    button.addEventListener("click", function () {
      var open = head.classList.toggle("is-open");
      button.setAttribute("aria-expanded", String(open));
    });
  }

  // The line under the header once the page has scrolled (board 186, D5).
  function headLine() {
    var head = document.querySelector(".ap-site-head");
    if (!head) return;
    function check() { head.classList.toggle("is-scrolled", window.scrollY > 0); }
    window.addEventListener("scroll", check, { passive: true });
    check();
  }

  // Each Reveal rises in once in view; armed only here, so without script nothing is hidden (board 186, D1, D4).
  function reveals() {
    var els = all(".ap-reveal");
    if (still || !window.IntersectionObserver) return;
    els.forEach(function (el) { el.classList.add("is-armed"); });
    whenSeen(els, function (el) { el.classList.add("is-shown"); });
  }

  // The shots a picture seen whole steps through: those of its showcase or stage, else those that can be seen.
  function shotsOf(a) {
    var group = a.closest("[data-showcase], [data-stage]");
    if (group) return all("a.site-shot", group);
    return all("a.site-shot").filter(function (x) {
      return x.getClientRects().length && !x.closest("[aria-hidden=true], [data-showcase], [data-stage]");
    });
  }

  function lightbox() {
    var dialog = document.querySelector(".site-lightbox");
    if (!dialog) return;
    var shots = [];
    var img = dialog.querySelector("img");
    var caption = dialog.querySelector(".site-lightbox__caption");
    var place = dialog.querySelector(".site-lightbox__place");
    var at = 0;
    function show(i) {
      at = (i + shots.length) % shots.length;
      var a = shots[at];
      if (img.getAttribute("src") !== a.getAttribute("href")) {
        img.classList.add("is-loading");
        img.src = a.getAttribute("href");
      }
      img.alt = a.querySelector("img").alt;
      caption.textContent = a.getAttribute("data-caption");
      place.textContent = text.of.replace("{n}", at + 1).replace("{count}", shots.length);
      dialog.querySelectorAll(".site-step").forEach(function (b) { b.hidden = shots.length < 2; });
    }
    img.addEventListener("load", function () { img.classList.remove("is-loading"); });
    document.addEventListener("click", function (e) {
      var a = e.target.closest && e.target.closest("a.site-shot");
      if (!a) return;
      e.preventDefault();
      shots = shotsOf(a);
      show(shots.indexOf(a));
      dialog.showModal();
    });
    dialog.querySelector(".site-prev").addEventListener("click", function () { show(at - 1); });
    dialog.querySelector(".site-next").addEventListener("click", function () { show(at + 1); });
    dialog.querySelector(".site-close").addEventListener("click", function () { dialog.close(); });
    dialog.addEventListener("keydown", function (e) {
      if (e.key === "ArrowLeft") show(at - 1);
      if (e.key === "ArrowRight") show(at + 1);
    });
    dialog.addEventListener("click", function (e) { if (e.target === dialog) dialog.close(); });
  }

  function onThisPage() {
    var rows = document.querySelectorAll(".site-rail--page a.ap-row");
    if (!rows.length || !window.IntersectionObserver) return;
    var byId = {};
    rows.forEach(function (r) { byId[r.getAttribute("href").slice(1)] = r; });
    var seen = new IntersectionObserver(function (entries) {
      entries.forEach(function (e) {
        if (!e.isIntersecting || !byId[e.target.id]) return;
        rows.forEach(function (r) { r.classList.remove("is-current"); r.removeAttribute("aria-current"); });
        byId[e.target.id].classList.add("is-current");
        byId[e.target.id].setAttribute("aria-current", "location");
      });
    }, { rootMargin: "0px 0px -70% 0px" });
    document.querySelectorAll(".ap-article__body h2[id]").forEach(function (h) { seen.observe(h); });
  }

  // Search: the words typed, each the start of a word of the article, case and diacritics ignored; the title
  // ranks over a section's heading over its text (board 165, D3).
  function fold(s) {
    return s.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase();
  }
  function words(s) {
    return fold(s).split(/[^\p{L}\p{N}]+/u).filter(Boolean);
  }
  function has(list, w) {
    for (var i = 0; i < list.length; i++) if (list[i].indexOf(w) === 0) return true;
    return false;
  }
  function score(a, query) {
    var best = null;
    var title = words(a.title + " " + a.lead);
    a.sections.forEach(function (s) {
      var head = words(s.title);
      var body = words(s.text);
      var points = 0;
      for (var i = 0; i < query.length; i++) {
        var w = query[i];
        if (has(title, w)) points += 3;
        else if (has(head, w)) points += 2;
        else if (has(body, w)) points += 1;
        else return;
      }
      if (!best || points > best.points) best = { points: points, section: s };
    });
    return best;
  }
  function plural(forms, n) {
    var form = new Intl.PluralRules(document.documentElement.lang).select(n);
    return (forms[form] || forms.other).replace("{n}", n);
  }
  function row(a, hit) {
    var link = document.createElement("a");
    link.className = "ap-row";
    link.href = a.href + (hit.section.id ? "#" + hit.section.id : "");
    link.innerHTML = text.book;
    var label = document.createElement("span");
    label.className = "ap-row__label";
    label.textContent = a.title;
    link.appendChild(label);
    if (hit.section.title) {
      var note = document.createElement("span");
      note.className = "ap-row__note";
      note.textContent = hit.section.title;
      link.appendChild(note);
    }
    return link;
  }
  function search() {
    var field = document.getElementById("site-search");
    var results = document.querySelector(".site-results");
    var chapters = document.querySelector(".site-cards--chapters");
    if (!field || !results) return;
    var index = null;
    fetch("search.json").then(function (r) { return r.json(); }).then(function (data) { index = data; run(); });
    function run() {
      var query = words(field.value);
      results.hidden = !query.length;
      chapters.hidden = !!query.length;
      if (!query.length || !index) return;
      var hits = index.map(function (a) { return { a: a, hit: score(a, query) }; }).filter(function (x) { return x.hit; });
      hits.sort(function (x, y) { return y.hit.points - x.hit.points; });
      var title = results.querySelector(".ap-heading__title");
      var list = results.querySelector(".site-rows");
      var empty = results.querySelector(".ap-empty");
      list.textContent = "";
      hits.forEach(function (x) { list.appendChild(row(x.a, x.hit)); });
      title.parentNode.parentNode.hidden = !hits.length;
      title.textContent = plural(text.matches, hits.length);
      empty.hidden = !!hits.length;
      empty.querySelector(".ap-empty__title").textContent = text.nothing.replace("{q}", field.value.trim());
    }
    field.addEventListener("input", run);
    field.addEventListener("keydown", function (e) {
      if (e.key === "Escape") { field.value = ""; run(); }
    });
    var q = new URLSearchParams(location.search).get("q");
    if (q) field.value = q;
  }

  // The hero's showcase: the tabs shown, a screen every motion-turn with a line filling under its tab, once round and
  // back to the first, waiting under the pointer or the focus, staying where the visitor chose; never moving on under
  // reduced motion.
  function showcase(root) {
    var tabs = all(".ap-showcase__tab", root);
    var slides = all(".ap-showcase__slide", root);
    var panel = root.querySelector(".ap-showcase__stage");
    var at = 0;
    var chose = still || tabs.length < 2;
    root.querySelector(".ap-showcase__tabs").hidden = false;
    function set(i) {
      at = (i + tabs.length) % tabs.length;
      tabs.forEach(function (t, k) {
        var cur = k === at;
        t.classList.toggle("is-current", cur);
        t.setAttribute("aria-selected", String(cur));
        t.tabIndex = cur ? 0 : -1;
        t.querySelector(".ap-showcase__bar").textContent = "";
      });
      slides.forEach(function (s, k) { s.classList.toggle("is-current", k === at); s.setAttribute("aria-hidden", String(k !== at)); s.inert = k !== at; });
      panel.setAttribute("aria-labelledby", tabs[at].id);
      if (chose) return;
      var fill = document.createElement("span");
      fill.className = "ap-showcase__fill";
      fill.addEventListener("animationend", function () { if (at === tabs.length - 1) pick(0); else set(at + 1); });
      tabs[at].querySelector(".ap-showcase__bar").appendChild(fill);
    }
    function pick(i) { chose = true; set(i); }
    tabs.forEach(function (t, i) {
      t.addEventListener("click", function () { pick(i); });
      t.addEventListener("keydown", function (e) {
        var to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: tabs.length - 1 }[e.key];
        if (to === undefined) return;
        e.preventDefault();
        pick(to);
        tabs[at].focus();
      });
    });
    function pause(on) { return function () { root.classList.toggle("is-paused", on); }; }
    root.addEventListener("mouseenter", pause(true));
    root.addEventListener("mouseleave", pause(false));
    root.addEventListener("focusin", pause(true));
    root.addEventListener("focusout", pause(false));
    set(0);
  }

  // The wall of the demo library drifts for half a minute from when it is first seen, then stays.
  function wall(root) {
    whenSeen([root], function () { setTimeout(function () { root.classList.add("is-still"); }, 30000); });
  }

  // What moves by itself on the home page takes turns, so one thing moves at a time: take() is refused while another
  // has the turn, and whoever waits asks again when it is given back. What the visitor asks for goes first (at once):
  // the other is brought to its end.
  var turn = { who: "", end: null, waiting: [] };
  function take(who, end, now) {
    if (turn.who && turn.who !== who) {
      if (!now) return false;
      turn.who = "";
      turn.end();
    }
    turn.who = who;
    turn.end = end;
    return true;
  }
  function give(who) {
    if (turn.who !== who) return;
    turn.who = "";
    turn.waiting.forEach(function (f) { f(); });
  }

  // The button of what plays by itself: Pause while it plays, then Play, or Play again once all of it has; gone, its
  // place kept, while it has nothing to say.
  function playing(button) {
    button.hidden = false;
    return function (state) {
      button.classList.toggle("is-idle", state === "idle");
      button.classList.toggle("is-resting", state === "play" || state === "playAgain");
      button.classList.toggle("is-over", state === "playAgain");
      button.lastElementChild.textContent = text[state === "idle" ? "pause" : state];
    };
  }

  // Calls fn with whether el is in view, each time that changes.
  function watch(el, threshold, fn) {
    new IntersectionObserver(function (es) { fn(es[es.length - 1].isIntersecting); }, { threshold: threshold }).observe(el);
  }

  // Lays a scene's pictures out, so many columns across. They keep their places in rows of `row`, so a larger size
  // only moves the last ones out at the right; a search puts what it finds first and the rest fades.
  function lay(scene, columns, how) {
    var area = scene.querySelector(".site-scene__area");
    var thumbs = all(".site-scene__thumb", area);
    var gap = parseFloat(getComputedStyle(area).columnGap);
    var width = area.clientWidth - parseFloat(getComputedStyle(scene).paddingRight);
    if (width <= 0) return;
    var row = how.row || columns;
    var cell = (width - gap * (columns - 1)) / columns;
    var base = thumbs[0].offsetWidth;
    thumbs.forEach(function (t, i) {
      var at = how.finds ? how.finds.indexOf(i) : i;
      t.classList.toggle("is-out", at < 0);
      if (at < 0) return;
      var x = (at % row) * (cell + gap);
      var y = (Math.floor(at / row) - (how.up || 0)) * (cell * 0.75 + gap);
      t.style.transform = "translate(" + x + "px," + y + "px) scale(" + cell / base + ")";
    });
  }
  function roomy(scene) { return scene.clientWidth > 560; }

  // Each scene's steps in turn and how long each is shown; the last is how it stays. What a step draws is in site.css,
  // by data-at; the pictures' places are drawn here.
  var SCENES = {
    browse: {
      steps: [0, 1, 2, 3], times: [500, 1500, 1500, 700],
      draw: function (scene, at) {
        var row = roomy(scene) ? 8 : 6;
        lay(scene, at === 0 ? row : row === 8 ? 5 : 3, { row: row, up: at > 1 ? 1 : 0 });
      }
    },
    // Four files ticked, the wrong one unticked, the rest confirmed and gone from the list; then as it was, one unticked.
    review: { steps: [0, 1, 2, 3, 1], times: [900, 1300, 200, 2200, 700] },
    search: {
      steps: [0, 1, 2], times: [400, 1600, 900],
      draw: function (scene, at) {
        var step = at && all("[data-query]", scene)[at - 1];
        lay(scene, roomy(scene) ? 6 : 4, { finds: step ? step.getAttribute("data-finds").split(" ").map(Number) : null });
      }
    },
    copies: { steps: [0, 1, 2, 3], times: [600, 1100, 1500, 700] }
  };

  // One scene: play() goes through its steps and calls done at the end, rest() leaves it as it stays, rewind() as it
  // waits.
  function player(scene) {
    var plan = SCENES[scene.getAttribute("data-scene")];
    var last = plan.steps.length - 1;
    var typed = scene.querySelector(".site-scene__typed");
    var queries = [""].concat(all("[data-query]", scene).map(function (q) { return q.getAttribute("data-query"); }));
    var timer = null, at = 0;
    function draw() { if (plan.draw) plan.draw(scene, plan.steps[at]); }
    function show(i) {
      at = i;
      scene.setAttribute("data-at", plan.steps[i]);
      if (typed) typed.textContent = queries[i];
      draw();
    }
    function type(i, then) {
      var n = queries[i - 1].length;
      timer = setInterval(function () {
        typed.textContent = queries[i].slice(0, ++n);
        if (n < queries[i].length) return;
        clearInterval(timer);
        timer = setTimeout(then, 250);
      }, 110);
    }
    function step(i, done) {
      function next() {
        show(i);
        timer = setTimeout(function () { if (i === last) done(); else step(i + 1, done); }, plan.times[i]);
      }
      if (typed && i > 0) type(i, next); else next();
    }
    function stopped(fn) { return function (a) { clearTimeout(timer); clearInterval(timer); fn(a); }; }
    if (plan.draw) {
      new ResizeObserver(function () {
        scene.classList.add("is-placed");
        draw();
        void scene.offsetWidth;
        scene.classList.remove("is-placed");
      }).observe(scene);
    }
    return {
      play: stopped(function (done) { step(0, done); }),
      rest: stopped(function () { show(last); }),
      rewind: stopped(function () { show(0); })
    };
  }

  // Calls fn once a scene's pictures have come, asked for at once, or after some seconds: none plays over empty places.
  function pictures(scene, fn) {
    var left = setTimeout(go, 5000);
    function go() { clearTimeout(left); if (fn) fn(); fn = null; }
    Promise.all(all("img", scene).map(function (img) {
      img.loading = "eager";
      return img.decode().catch(function () {});
    })).then(go);
  }

  // The light at a tile's edge follows the pointer.
  function edge(tile) {
    var dot = tile.querySelector(".ap-ftile__light i");
    tile.addEventListener("pointermove", function (e) {
      if (e.pointerType !== "mouse" || still) return;
      var r = tile.getBoundingClientRect();
      dot.style.transform = "translate(" + (e.clientX - r.left) + "px," + (e.clientY - r.top) + "px)";
    });
  }

  // The features' tiles (board 240): one scene at a time, each once by itself when it is in view, then they rest. The
  // pointer or the keyboard on a tile plays its scene again, as does the button. Where the page is scrolled to lets a
  // scene start or sends it back to its start, never moves it.
  function tiles(root) {
    if (!window.IntersectionObserver || !window.ResizeObserver) return;
    var els = all(".ap-ftile", root);
    var button = root.querySelector(".site-playing");
    var say = playing(button);
    var players = els.map(function (t) { return player(t.querySelector(".site-scene")); });
    var ready = [], seen = [], played = [];
    var now = -1, paused = false, wait = null;
    function over() { return els.every(function (_, i) { return played[i]; }); }
    function label() {
      say(still ? "idle" : paused || (now < 0 && over()) ? (over() ? "playAgain" : "play") : now < 0 ? "idle" : "pause");
    }
    // Leaves the scene that plays as it stays, and it counts as played.
    function settle() {
      if (now < 0) return;
      players[now].rest();
      played[now] = true;
      now = -1;
      label();
    }
    function start(i, asked) {
      if (!take("tiles", settle, asked)) return;
      settle();
      now = i;
      label();
      players[i].play(function () { played[i] = true; now = -1; next(); });
    }
    function next() {
      if (now >= 0) return;
      for (var i = 0; i < els.length && !still && !paused && !document.hidden; i++) {
        if (seen[i] && ready[i] && !played[i]) { start(i); break; }
      }
      label();
      if (now < 0) give("tiles");
    }
    function halt() {
      if (now >= 0) players[now].rewind();
      now = -1;
    }
    // The light in the rims, like the scenes, only where something may move.
    function light() { root.classList.toggle("has-light", !still); }
    light();
    turn.waiting.push(next);
    els.forEach(function (tile, i) {
      edge(tile);
      var scene = tile.querySelector(".site-scene");
      watch(tile.querySelector(".ap-figure"), 0.7, function (is) {
        seen[i] = is;
        if (!is && now === i) halt();
        if (is && !ready[i] && !still) pictures(scene, function () { ready[i] = true; next(); });
        next();
      });
      function again() {
        clearTimeout(wait);
        wait = setTimeout(function () { if (!still && !paused && now !== i && played[i]) start(i, true); }, 180);
      }
      tile.addEventListener("pointerenter", function (e) { if (e.pointerType === "mouse") again(); });
      tile.addEventListener("pointerleave", function () { clearTimeout(wait); });
      tile.addEventListener("focusin", function (e) { if (e.target.matches(":focus-visible")) again(); });
    });
    button.addEventListener("click", function () {
      if (!button.classList.contains("is-resting")) {
        paused = true;
        settle();
      } else {
        paused = false;
        if (over()) { played = []; players.forEach(function (p) { p.rewind(); }); }
      }
      next();
    });
    document.addEventListener("visibilitychange", function () { if (document.hidden) halt(); next(); });
    onStill(function () {
      light();
      halt();
      players.forEach(function (p, i) { p[still || played[i] ? "rest" : "rewind"](); });
      if (!still) seen.forEach(function (is, i) {
        if (is && !ready[i]) pictures(els[i].querySelector(".site-scene"), function () { ready[i] = true; next(); });
      });
      next();
    });
  }

  // Whether a picture of the demo answers what was typed, as internal/productsite's demoFinds: each word the start of
  // one of its words; a word after minus leaves out, a key before a colon (tag:) is read past, words under three
  // letters are ignored.
  function demoFinds(own, query) {
    return query.toLowerCase().split(/\s+/).filter(Boolean).every(function (w) {
      var not = w.charAt(0) === "-";
      var word = not ? w.slice(1) : w;
      var keyed = /^[^:]+:/.test(word);
      word = word.replace(/^[^:]+:/, "");
      if (!word || (word.length < 3 && !not && !keyed)) return true;
      var hit = own.some(function (o) { return o.indexOf(word) === 0; });
      return not ? !hit : hit;
    });
  }

  // The search to try (board 187): its samples typed by themselves once each while it is in view and no tile plays,
  // until the visitor goes to the field, picks one or pauses; the pictures that match slide to the front, the rest
  // dimmed.
  function demo(root) {
    var data = JSON.parse(document.getElementById("site-demo").textContent);
    var grid = root.querySelector(".ap-trydemo__grid");
    var cells = all(".ap-trydemo__cell", grid);
    var ids = cells.map(function (c) { return c.getAttribute("data-tile"); });
    var byId = {};
    cells.forEach(function (c) { byId[c.getAttribute("data-tile")] = c; });
    var field = root.querySelector("input");
    var chips = all("[data-sample]", root);
    var count = root.querySelector(".ap-trydemo__count");
    var button = root.querySelector(".site-playing");
    var say = playing(button);
    // timer types, wait is until the next sample; sample is the one being typed; to is the next to play by itself.
    var state = { timer: null, wait: null, sample: null, to: 0, seen: false, paused: false };
    root.querySelector("form").hidden = false;
    root.querySelector(".ap-trydemo__samples").hidden = false;
    root.querySelector("form").addEventListener("submit", function (e) { e.preventDefault(); });

    function answer(query, sample) {
      if (!query.trim()) return { order: ids, hits: null };
      var hits = sample && sample.matches ? sample.matches.slice() : ids.filter(function (id) { return demoFinds(data.tiles[id], query); });
      return { order: hits.concat(ids.filter(function (id) { return hits.indexOf(id) < 0; })), hits: hits };
    }
    function draw(query, sample, at) {
      var res = answer(query, sample);
      var was = {};
      cells.forEach(function (c) { was[c.getAttribute("data-tile")] = c.getBoundingClientRect(); });
      res.order.forEach(function (id) {
        byId[id].classList.toggle("is-out", !!res.hits && res.hits.indexOf(id) < 0);
        grid.appendChild(byId[id]);
      });
      if (!at) slide(was);
      count.textContent = !res.hits ? root.getAttribute("data-all")
        : !res.hits.length ? root.getAttribute("data-empty")
        : root.getAttribute("data-count").replace("{n}", res.hits.length).replace("{count}", ids.length);
    }
    function slide(was) {
      if (still || !grid.animate) return;
      var ms = motion(grid, "motion-reveal", 360);
      cells.forEach(function (c) {
        var a = was[c.getAttribute("data-tile")], b = c.getBoundingClientRect();
        if (a.left === b.left && a.top === b.top) return;
        c.animate([{ transform: "translate(" + (a.left - b.left) + "px," + (a.top - b.top) + "px)" }, { transform: "none" }],
          { duration: ms, easing: "cubic-bezier(0.2, 0, 0, 1)" });
      });
    }
    function mark(i) {
      chips.forEach(function (c, k) { c.parentNode.className = "ap-chip ap-chip--" + (k === i ? "filter" : "tag") + " is-pressable"; });
    }
    function stop() { clearInterval(state.timer); clearTimeout(state.wait); state.timer = state.wait = null; }
    function label() {
      var over = state.to >= data.samples.length;
      say(still ? "idle" : state.paused || (over && !state.timer && !state.wait) ? (over ? "playAgain" : "play") : state.seen ? "pause" : "idle");
    }
    // The sample being typed is answered at once, with nothing sliding.
    function settle() {
      var sample = state.sample;
      stop();
      state.sample = null;
      cells.forEach(function (c) { if (c.getAnimations) c.getAnimations().forEach(function (a) { a.finish(); }); });
      if (!sample) return;
      field.value = sample.query;
      draw(sample.query, sample, true);
    }
    // Types a sample and draws its answer; done when the pictures are in their places.
    function play(i, done) {
      var sample = data.samples[i];
      var step = motion(root, "motion-type", 40);
      var k = 0;
      stop();
      mark(i);
      state.sample = sample;
      if (still || step <= 0) { settle(); done(); return; }
      field.value = "";
      state.timer = setInterval(function () {
        field.value = sample.query.slice(0, ++k);
        if (k < sample.query.length) return;
        stop();
        state.sample = null;
        draw(sample.query, sample);
        state.wait = setTimeout(done, motion(grid, "motion-reveal", 360));
      }, step);
    }
    function next() {
      var can = !still && !state.paused && state.seen && !document.hidden && !state.timer && !state.wait;
      if (can && state.to < data.samples.length && take("demo", settle)) {
        count.setAttribute("aria-live", "off");
        play(state.to++, function () {
          state.wait = setTimeout(function () { state.wait = null; next(); }, 3600);
          give("demo");
        });
      }
      label();
    }
    // The visitor's own search goes first, and nothing more is typed by itself until Play.
    function own(fn) {
      return function () {
        take("demo", settle, true);
        settle();
        state.paused = true;
        count.setAttribute("aria-live", "polite");
        fn();
        label();
      };
    }
    function free() { state.wait = null; give("demo"); }
    chips.forEach(function (c, i) { c.addEventListener("click", own(function () { play(i, free); })); });
    field.addEventListener("focus", own(free));
    field.addEventListener("input", own(function () { mark(null); draw(field.value, null); free(); }));
    button.addEventListener("click", function () {
      if (!button.classList.contains("is-resting")) {
        state.paused = true;
        settle();
        free();
      } else {
        state.paused = false;
        if (state.to >= data.samples.length) state.to = 0;
      }
      next();
    });
    turn.waiting.push(next);
    function away() { if (!state.seen || document.hidden || still) { settle(); free(); } }
    if (window.IntersectionObserver) {
      watch(root.querySelector("form"), 0.9, function (is) { state.seen = is; away(); next(); });
    }
    document.addEventListener("visibilitychange", function () { away(); next(); });
    onStill(function () { away(); next(); });
  }

  // Screenshots v2 (board 188): one on the stage, moved on by Previous, Next, the arrow keys, the strip or a swipe,
  // the next crossfading in; each named in the address, so one can be linked.
  function stage(root) {
    var slides = all(".site-stage__slide", root);
    var thumbs = all(".ap-film__thumb", root);
    var box = root.querySelector(".site-stage__slides");
    var words = root.querySelector(".site-stage__words");
    var place = root.querySelector(".site-stage__place");
    var narrow = window.matchMedia("(max-width: 640px)");
    var at = -1;
    function show(i, scroll) {
      i = (i + slides.length) % slides.length;
      if (i === at) return;
      at = i;
      slides.forEach(function (s, k) { s.classList.toggle("is-current", k === at); s.inert = !narrow.matches && k !== at; });
      thumbs.forEach(function (t, k) {
        t.setAttribute("aria-current", String(k === at));
        t.firstElementChild.className = "ap-tile ap-tile--" + (k === at ? "selected" : "default");
      });
      words.textContent = slides[at].getAttribute("data-caption");
      place.textContent = text.of.replace("{n}", at + 1).replace("{count}", slides.length);
      if (scroll !== "first" && history.replaceState) history.replaceState(null, "", "#" + slides[at].id);
      if (scroll && narrow.matches) box.scrollTo({ left: slides[at].offsetLeft - box.offsetLeft, behavior: still ? "auto" : "smooth" });
      strip(thumbs[at]);
    }
    // The strip scrolls its own way to the one shown, never the page (as Strip does).
    function strip(t) {
      var film = t.parentNode, b = film.getBoundingClientRect(), r = t.getBoundingClientRect();
      if (r.left < b.left) film.scrollLeft -= b.left - r.left;
      else if (r.right > b.right) film.scrollLeft += r.right - b.right;
    }
    all("[data-step]", root).forEach(function (b) {
      b.addEventListener("click", function () { show(at + Number(b.getAttribute("data-step")), true); });
    });
    thumbs.forEach(function (t, i) { t.addEventListener("click", function () { show(i, true); }); });
    document.addEventListener("keydown", function (e) {
      if (document.querySelector("dialog[open]") || /INPUT|TEXTAREA/.test(e.target.tagName)) return;
      if (e.key === "ArrowLeft") show(at - 1, true);
      if (e.key === "ArrowRight") show(at + 1, true);
    });
    box.addEventListener("scroll", function () {
      if (narrow.matches) show(Math.round(box.scrollLeft / box.clientWidth), false);
    }, { passive: true });
    var named = slides.map(function (s) { return s.id; }).indexOf(location.hash.slice(1));
    show(Math.max(0, named), "first");
  }

  // Features (board 202, D6): the SegmentedControl shows only the rows of one status, in their groups, and drops a
  // group left empty; arrow keys move along it as a radio group. Without script it stays hidden and every row shows.
  // Narrow, it fills the width (SegmentedControl's fill) with its shorter words (D7).
  function featureFilter(seg) {
    var buttons = all("button", seg);
    var rows = all("[data-status]");
    var groups = all("[data-features-group]");
    var narrow = window.matchMedia("(max-width: 640px)");
    function fit() {
      seg.classList.toggle("ap-seg--fill", narrow.matches);
      buttons.forEach(function (b) { b.textContent = b.getAttribute(narrow.matches ? "data-short" : "data-label"); });
    }
    function choose(b, focus) {
      var show = b.getAttribute("data-show");
      buttons.forEach(function (o) {
        o.setAttribute("aria-checked", String(o === b));
        o.tabIndex = o === b ? 0 : -1;
      });
      rows.forEach(function (r) { r.hidden = show !== "all" && r.getAttribute("data-status") !== show; });
      groups.forEach(function (g) { g.hidden = !g.querySelector("[data-status]:not([hidden])"); });
      if (focus) b.focus();
    }
    buttons.forEach(function (b, i) {
      b.addEventListener("click", function () { choose(b, false); });
      b.addEventListener("keydown", function (e) {
        var step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
        if (!step) return;
        e.preventDefault();
        choose(buttons[(i + step + buttons.length) % buttons.length], true);
      });
    });
    if (narrow.addEventListener) narrow.addEventListener("change", fit);
    fit();
    seg.hidden = false;
  }

  menu();
  headLine();
  reveals();
  lightbox();
  onThisPage();
  search();
  all("[data-showcase]").forEach(showcase);
  all(".ap-tilewall").forEach(wall);
  all("[data-tiles]").forEach(tiles);
  all("[data-demo]").forEach(demo);
  all("[data-stage]").forEach(stage);
  all("[data-features-filter]").forEach(featureFilter);
})();
