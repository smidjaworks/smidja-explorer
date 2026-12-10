// The site's behaviours: the narrow header's menu and its line once scrolled, a screenshot seen whole, the section
// in view in On this page, the guide's search over guide/search.json, and v2's movements (boards 185 to 188): the
// parts that rise in, the showcase, the story (its v3, board 203: the points lit in turn, the frame moving in on
// each), the search to try, the screenshots' stage and the Features page's filter. Every page works without it: then the menu's pages show
// under the header, a picture opens on its own, the search fields are hidden and the home page is v1's, every part
// in its place and still. Under reduced motion nothing moves.
(function () {
  "use strict";
  document.documentElement.classList.add("has-js");
  var text = JSON.parse(document.getElementById("site-text").textContent);
  var still = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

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

  // The hero's showcase: the tabs shown, a screen every motion-turn with a line filling under its tab, waiting
  // under the pointer or the focus, staying where the visitor chose; never moving on under reduced motion.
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
      fill.addEventListener("animationend", function () { set(at + 1); });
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

  // The features' story: the words scroll by, the sticky frame shows the screen of the step in the middle of the
  // view. Without script, or on a medium page, the steps stay FeatureBlocks each with its own screen.
  // The tallest of the steps' words.
  function wordsHeight(steps) {
    return steps.reduce(function (m, s) {
      return Math.max(m, s.firstElementChild ? s.firstElementChild.offsetHeight : 0);
    }, 0);
  }

  function story(root) {
    if (!window.IntersectionObserver) return;
    var steps = all(".ap-story__step", root);
    var slides = all(".ap-story__slide", root);
    root.classList.remove("ap-story--stacked");
    // Each step as tall as the frame (and a gap), the frame in the middle of the view: the next words come as
    // the frame is passed, never a view of empty page between them.
    // Alternating, each step also holds its words' height, so the frame changes sides while no words stand beside
    // it and never slides over the next ones (board 186, D7).
    var stage = root.querySelector(".ap-story__stage");
    var alternate = root.classList.contains("ap-story--alternate");
    if (stage && window.ResizeObserver) {
      var ro = new ResizeObserver(function () {
        root.style.setProperty("--story-frame", stage.offsetHeight + "px");
        if (alternate) root.style.setProperty("--story-text", wordsHeight(steps) + "px");
      });
      ro.observe(stage);
      steps.forEach(function (s) { if (s.firstElementChild) ro.observe(s.firstElementChild); });
    }
    // The step at the middle line of the view: one line, so the change comes at the same place scrolling down
    // or up, while no words stand beside the frame (board 186, D7).
    var read = root.classList.contains("ap-story--lens") ? lens(root, steps, slides) : null;
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) {
        if (!e.isIntersecting) return;
        var at = Number(e.target.getAttribute("data-step"));
        steps.forEach(function (s, k) { s.classList.toggle("is-current", k === at); });
        slides.forEach(function (s, k) { s.classList.toggle("is-current", k === at); });
        all(".ap-story__glow > span", root).forEach(function (g, k) { g.classList.toggle("is-current", k === at); });
        root.classList.toggle("is-flipped", at % 2 === 1);
        if (read) read(at);
      });
    }, { rootMargin: "-49.5% 0px -49.5% 0px" });
    steps.forEach(function (s) { io.observe(s); });
  }

  // Which point of a step is lit at progress p: none before 15% and from 85%, the rest shared evenly (board 203).
  function storyPoint(p, n) {
    if (!n || p < 0.15 || p >= 0.85) return -1;
    return Math.min(n - 1, Math.floor((p - 0.15) / 0.7 * n));
  }

  // Lights one point of a step and moves its frame in on that point's spot, the rest dimmed round it, or out to
  // the whole screen (-1).
  function lightPoint(step, slide, k) {
    var spots = JSON.parse(step.getAttribute("data-spots") || "[]");
    var spot = k >= 0 && spots[k] && spots[k].length === 2 ? spots[k] : null;
    var list = step.querySelector(".ap-feature__points");
    if (list) {
      list.classList.toggle("has-lit", k >= 0);
      all("li", list).forEach(function (li, i) { li.classList.toggle("is-lit", i === k); });
    }
    var dim = slide.querySelector(".ap-story__spot");
    if (!spot) { dim.classList.remove("is-on"); slide.style.removeProperty("--story-z"); return; }
    slide.style.setProperty("--story-z", "var(--story-zoom)");
    slide.style.setProperty("--story-x", spot[0] + "%");
    slide.style.setProperty("--story-y", spot[1] + "%");
    dim.style.left = spot[0] + "%";
    dim.style.top = spot[1] + "%";
    dim.classList.add("is-on");
  }

  // Version 3 (board 203): the scroll a step takes is read, its counter's line fills, its points are lit in turn
  // and the frame moves in on each one's spot. Returns what the story calls when another step becomes current.
  function lens(root, steps, slides) {
    var at = 0, lit = null, queued = false;
    function measure() {
      queued = false;
      var r = steps[at].getBoundingClientRect();
      var p = Math.max(0, Math.min(1, (window.innerHeight / 2 - r.top) / r.height));
      steps[at].style.setProperty("--story-p", p.toFixed(3));
      var k = storyPoint(p, all(".ap-feature__points li", steps[at]).length);
      if (k === lit) return;
      lit = k;
      lightPoint(steps[at], slides[at], k);
    }
    function soon() { if (!queued) { queued = true; requestAnimationFrame(measure); } }
    window.addEventListener("scroll", soon, { passive: true });
    window.addEventListener("resize", soon);
    soon();
    return function (k) {
      if (k === at) return;
      lightPoint(steps[at], slides[at], -1);
      at = k; lit = null;
      soon();
    };
  }

  // Whether a picture of the demo answers what was typed, as internal/site's demoFinds: each word the start of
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

  // The search to try (board 187): samples typed by themselves once in view, until the visitor types or picks
  // one; the pictures that match slide to the front, the rest dimmed.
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
    var state = { active: null, touched: false, timer: null, wait: null };
    root.querySelector("form").hidden = false;
    root.querySelector(".ap-trydemo__samples").hidden = false;
    root.querySelector("form").addEventListener("submit", function (e) { e.preventDefault(); });

    function answer(query, sample) {
      if (!query.trim()) return { order: ids, hits: null };
      var hits = sample && sample.matches ? sample.matches.slice() : ids.filter(function (id) { return demoFinds(data.tiles[id], query); });
      return { order: hits.concat(ids.filter(function (id) { return hits.indexOf(id) < 0; })), hits: hits };
    }
    function draw(query, sample) {
      var res = answer(query, sample);
      var was = {};
      cells.forEach(function (c) { was[c.getAttribute("data-tile")] = c.getBoundingClientRect(); });
      res.order.forEach(function (id) {
        byId[id].classList.toggle("is-out", !!res.hits && res.hits.indexOf(id) < 0);
        grid.appendChild(byId[id]);
      });
      slide(was);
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
      state.active = i;
      chips.forEach(function (c, k) { c.parentNode.className = "ap-chip ap-chip--" + (k === i ? "filter" : "tag") + " is-pressable"; });
    }
    function stop() { clearInterval(state.timer); clearTimeout(state.wait); state.timer = state.wait = null; }
    function play(i) {
      var sample = data.samples[i];
      stop();
      mark(i);
      var step = motion(root, "motion-type", 40);
      if (still || step <= 0) { field.value = sample.query; draw(sample.query, sample); return; }
      var k = 0;
      field.value = "";
      state.timer = setInterval(function () {
        field.value = sample.query.slice(0, ++k);
        if (k < sample.query.length) return;
        stop();
        draw(sample.query, sample);
        next(3600);
      }, step);
    }
    function next(ms) {
      if (state.touched || still) return;
      state.wait = setTimeout(function () { play(state.active === null ? 0 : (state.active + 1) % data.samples.length); }, ms);
    }
    chips.forEach(function (c, i) { c.addEventListener("click", function () { state.touched = true; play(i); }); });
    field.addEventListener("input", function () { state.touched = true; stop(); mark(null); draw(field.value, null); });
    whenSeen([root], function () { next(600); });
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
  all("[data-story]").forEach(story);
  all("[data-demo]").forEach(demo);
  all("[data-stage]").forEach(stage);
  all("[data-features-filter]").forEach(featureFilter);
})();
