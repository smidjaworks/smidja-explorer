// The site's few behaviours: the narrow header's menu, a screenshot seen whole, the section in view in On this
// page, and the guide's search over guide/search.json. Every page works without it: then the menu's pages show
// under the header, a picture opens on its own and the search field is hidden.
(function () {
  "use strict";
  document.documentElement.classList.add("has-js");
  var text = JSON.parse(document.getElementById("site-text").textContent);

  function menu() {
    var head = document.querySelector(".ap-site-head");
    var button = head && head.querySelector(".site-menu");
    if (!button) return;
    button.addEventListener("click", function () {
      var open = head.classList.toggle("is-open");
      button.setAttribute("aria-expanded", String(open));
    });
  }

  function lightbox() {
    var dialog = document.querySelector(".site-lightbox");
    var shots = Array.prototype.slice.call(document.querySelectorAll("a.site-shot"));
    if (!dialog || !shots.length) return;
    var img = dialog.querySelector("img");
    var caption = dialog.querySelector(".site-lightbox__caption");
    var place = dialog.querySelector(".site-lightbox__place");
    var at = 0;
    function show(i) {
      at = (i + shots.length) % shots.length;
      var a = shots[at];
      img.src = a.getAttribute("href");
      img.alt = a.querySelector("img").alt;
      caption.textContent = a.getAttribute("data-caption");
      place.textContent = text.of.replace("{n}", at + 1).replace("{count}", shots.length);
      dialog.querySelectorAll(".site-step").forEach(function (b) { b.hidden = shots.length < 2; });
    }
    shots.forEach(function (a, i) {
      a.addEventListener("click", function (e) {
        e.preventDefault();
        show(i);
        dialog.showModal();
      });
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

  menu();
  lightbox();
  onThisPage();
  search();
})();
