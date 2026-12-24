// The choice of the project folder in the page of execai ui (folder.go). The
// panel itself comes from vscode-vbai and knows nothing of this: the script
// adds a button with the folder's name to its head, an entry to its menu, and
// a dialog of its own, drawn with the panel's colours. Which folder may be
// opened is judged by the server; here it is only shown.
(function () {
  "use strict";
  var X = window.execaiFolder, T = X.t;
  var box = null, before = null, gone = false, hidden = false;
  var at = null;      // the folder on screen, as the server gave it
  var recent = [];    // asked for once per opening
  var seq = 0;        // the last request: an answer to an earlier one is late
  var waiting = false, says = "", bad = false, confirmBusy = false;
  var ui = {};

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text) n.textContent = text;
    return n;
  }
  function button(cls, text, on) {
    var b = el("button", cls, text);
    b.type = "button";
    b.onclick = on;
    return b;
  }
  function base(p) { return p.replace(/[\/\\]+$/, "").split(/[\/\\]/).pop() || p; }

  function call(url, body) {
    var o = body ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) } : {};
    return fetch(url, o).then(function (r) {
      if (r.status !== 200 && r.status !== 409 && r.status !== 422) throw new Error("HTTP " + r.status);
      return r.json().then(function (v) { return { status: r.status, v: v }; });
    });
  }
  function say(text, isBad) { says = text || ""; bad = !!isBad; }

  // go shows a folder. focus: "list" — the keyboard goes to the first folder
  // in it, or to the one named by from; "" — it stays where it is.
  function go(path, focus, from) {
    var n = ++seq, first = !at;
    waiting = true;
    confirmBusy = false;
    say("");
    // A quick answer must not make the list blink.
    var slow = setTimeout(function () { if (n === seq && box) { say(T.loading); draw(); } }, 250);
    call("/folder?path=" + encodeURIComponent(path) + (hidden ? "&hidden=1" : "") + (first ? "&recent=1" : "")).then(function (r) {
      clearTimeout(slow);
      if (n !== seq || !box) return;
      waiting = false;
      if (r.status !== 200) { say(r.v.error, true); draw(); return; }
      at = r.v;
      if (first) recent = at.recent || [];
      ui.path.value = at.path;
      say("");
      list();
      places();
      draw();
      if (focus === "list") {
        var rows = ui.list.querySelectorAll("button"), to = rows[0];
        for (var i = 0; i < rows.length; i++) if (rows[i].dataset.path === from) to = rows[i];
        if (to) pick(to); else ui.list.focus();
      }
      // The end of a long path tells more; a field that loses the focus goes
      // back to its start, so this comes last.
      ui.path.scrollLeft = ui.path.scrollWidth;
    }, function () {
      clearTimeout(slow);
      if (n !== seq || !box) return;
      waiting = false;
      say(T.lost, true);
      draw();
    });
  }
  function up() { if (at && at.parent) go(at.parent, "list", at.path); }

  function open(mode) {
    var n = ++seq;
    waiting = true;
    say("");
    draw();
    call("/folder", { path: ui.path.value, mode: mode, confirm: mode === "here" && confirmBusy }).then(function (r) {
      if (n !== seq || !box) return;
      waiting = false;
      if (r.status === 409) { confirmBusy = true; say(r.v.message); draw(); ui.here.focus(); return; }
      if (r.status !== 200) { say(r.v.error, true); draw(); return; }
      if (r.v.result === "moving") { gone = true; say(T.restarting); draw(); ui.close.focus(); return; }
      say(r.v.message);
      draw();
    }, function () {
      if (n !== seq || !box) return;
      waiting = false;
      say(T.lost, true);
      draw();
    });
  }

  function pick(b) {
    ui.list.querySelectorAll("button").forEach(function (x) { x.tabIndex = -1; });
    b.tabIndex = 0;
    b.focus();
  }
  function icon(name) {
    var ns = "http://www.w3.org/2000/svg", s = document.createElementNS(ns, "svg"), p = document.createElementNS(ns, "path");
    s.setAttribute("viewBox", "0 0 16 16");
    s.setAttribute("class", "xf-ic");
    s.setAttribute("aria-hidden", "true");
    p.setAttribute("d", name === "up" ? "M8 13V3.500M3.800 7.500 8 3.300l4.200 4.200" : "M1.800 4.200c0-.7.5-1.200 1.200-1.200h3.200l1.500 1.700H13c.7 0 1.200.5 1.200 1.200v5.900c0 .7-.5 1.200-1.200 1.200H3c-.7 0-1.200-.5-1.200-1.200z");
    s.appendChild(p);
    return s;
  }
  // list — the folders inside; one of them is in the Tab order, arrows move.
  function list() {
    ui.list.textContent = "";
    ui.list.scrollTop = 0;
    at.entries.forEach(function (e, i) {
      var b = button("xf-row", "", function () { go(e.path, "list"); });
      b.dataset.path = e.path;
      b.tabIndex = i ? -1 : 0;
      b.appendChild(icon("folder"));
      b.appendChild(el("span", "xf-t", e.name));
      ui.list.appendChild(b);
    });
    if (!at.entries.length) ui.list.appendChild(el("p", "xf-none", T.empty));
    ui.list.tabIndex = at.entries.length ? -1 : 0;
  }
  // places — home, the folders used before, the drives.
  function places() {
    ui.places.textContent = "";
    var add = function (name, path, mark) {
      var b = button("xf-row", "", function () { go(path, ""); });
      b.title = path;
      if (path === at.path) b.setAttribute("aria-current", "true");
      b.appendChild(icon("folder"));
      b.appendChild(el("span", "xf-t", name));
      if (mark) b.appendChild(el("small", "", mark));
      ui.places.appendChild(b);
    };
    var had = document.activeElement && document.activeElement.parentNode === ui.places ? document.activeElement.title : "";
    add(T.home, at.home);
    if (recent.length) {
      ui.places.appendChild(el("h3", "", T.recent));
      recent.forEach(function (r) { add(r.name, r.path, r.open ? T.isOpen : ""); });
    }
    if ((at.roots || []).length > 1) {
      ui.places.appendChild(el("h3", "", T.drives));
      at.roots.forEach(function (r) { add(r, r); });
    }
    if (had) ui.places.querySelectorAll("button").forEach(function (b) { if (b.title === had) b.focus(); });
  }

  // draw — everything but the two lists: what is said and what can be done.
  function draw() {
    if (!box) return;
    var typed = !at || ui.path.value !== at.path; // not looked at yet: the server will say
    ui.up.disabled = !at || !at.parent || gone;
    var why = !typed && !says && at.refuse || "";
    ui.say.textContent = says || why;
    ui.say.className = "xf-say" + (bad ? " xf-err" : confirmBusy && says ? " xf-warn" : "");
    ui.note.textContent = at && !typed && at.note || "";
    var no = gone || waiting || (!typed && !!at.refuse) || !ui.path.value.trim();
    ui.here.disabled = no;
    ui.here.textContent = X.first ? T.open : confirmBusy ? T.hereNow : T.here;
    if (ui.fresh) ui.fresh.disabled = no;
    ui.here.hidden = gone;
    if (ui.fresh) ui.fresh.hidden = gone;
    ui.body.inert = gone;
  }

  function show() {
    if (box) return;
    before = document.activeElement;
    at = null; recent = []; gone = false; confirmBusy = false; waiting = true;
    say("");
    box = el("div");
    box.id = "xfBox";
    if (X.first) box.className = "xf-first";
    var card = el("div", "xf-card");
    card.setAttribute("role", "dialog");
    card.setAttribute("aria-modal", "true");
    card.setAttribute("aria-labelledby", "xfTitle");
    var h = el("h2", "", X.first ? T.titleFirst : T.title);
    h.id = "xfTitle";
    card.appendChild(h);
    if (X.first) card.appendChild(el("p", "xf-intro", T.intro));

    ui.body = el("div", "xf-body");
    var line = el("form", "xf-line");
    ui.up = button("xf-b xf-up", "", up);
    ui.up.title = T.up;
    ui.up.setAttribute("aria-label", T.up);
    ui.up.appendChild(icon("up"));
    ui.path = el("input", "xf-path");
    ui.path.type = "text";
    ui.path.spellcheck = false;
    ui.path.autocomplete = "off";
    ui.path.setAttribute("aria-label", T.path);
    ui.path.oninput = function () { confirmBusy = false; if (!waiting) say(""); draw(); };
    var enter = el("button", "xf-b", T.go);
    enter.type = "submit";
    line.onsubmit = function (e) { e.preventDefault(); go(ui.path.value, "list"); };
    line.appendChild(ui.up);
    line.appendChild(ui.path);
    line.appendChild(enter);
    ui.body.appendChild(line);

    var cols = el("div", "xf-cols");
    ui.places = el("div", "xf-places");
    ui.list = el("div", "xf-list");
    ui.list.setAttribute("role", "group");
    ui.list.setAttribute("aria-label", T.list);
    cols.appendChild(ui.places);
    cols.appendChild(ui.list);
    ui.body.appendChild(cols);
    ui.note = el("p", "xf-note");
    ui.body.appendChild(ui.note);
    var lab = el("label", "xf-hid"), chk = el("input");
    chk.type = "checkbox";
    chk.checked = hidden;
    chk.onchange = function () { hidden = chk.checked; if (at) go(at.path, ""); };
    lab.appendChild(chk);
    lab.appendChild(el("span", "", T.hidden));
    ui.body.appendChild(lab);
    card.appendChild(ui.body);

    ui.say = el("p", "xf-say");
    ui.say.setAttribute("role", "status");
    card.appendChild(ui.say);
    var foot = el("div", "xf-foot");
    ui.close = button("xf-b", T.close, close);
    if (!X.first) foot.appendChild(ui.close);
    ui.fresh = X["new"] ? button("xf-b", T["new"], function () { open("new"); }) : null;
    if (ui.fresh) foot.appendChild(ui.fresh);
    ui.here = button("xf-b xf-main", "", function () { open("here"); });
    foot.appendChild(ui.here);
    card.appendChild(foot);
    box.appendChild(card);
    box.onmousedown = function (e) { if (e.target === box) close(); };
    document.body.appendChild(box);
    draw();
    ui.path.focus();
    go("", "list");
  }
  function close() {
    if (!box || X.first) return;
    seq++;
    box.remove();
    box = null;
    if (before && before.isConnected) before.focus();
  }

  // Keys stay in the dialog: in the panel under it Escape stops the turn.
  addEventListener("keydown", function (e) {
    if (!box) return;
    e.stopImmediatePropagation();
    var a = document.activeElement, inside = box.contains(a);
    if (e.key === "Escape") { e.preventDefault(); close(); return; }
    if (e.key === "Tab") {
      e.preventDefault();
      var f = Array.prototype.filter.call(box.querySelectorAll("button,input,[tabindex]"), function (n) {
        return n.tabIndex >= 0 && !n.disabled && n.offsetParent && !n.closest("[inert]");
      });
      if (!f.length) return;
      var i = f.indexOf(a);
      f[i < 0 ? 0 : (i + (e.shiftKey ? f.length - 1 : 1)) % f.length].focus();
      return;
    }
    if (!inside) { e.preventDefault(); return; }
    if (e.altKey && e.key === "ArrowUp") { e.preventDefault(); up(); return; }
    if (a === ui.path && e.key === "ArrowDown") {
      var one = ui.list.querySelector('button[tabindex="0"]');
      if (one) { e.preventDefault(); one.focus(); }
      return;
    }
    var col = ui.list.contains(a) ? ui.list : ui.places.contains(a) ? ui.places : null;
    if (!col || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "Backspace" && col === ui.list) { e.preventDefault(); up(); return; }
    var rows = Array.prototype.slice.call(col.querySelectorAll("button")), k = rows.indexOf(a), to = -1;
    if (!rows.length) return;
    if (e.key === "ArrowDown") to = Math.min(k + 1, rows.length - 1);
    else if (e.key === "ArrowUp") to = Math.max(k - 1, 0);
    else if (e.key === "Home") to = 0;
    else if (e.key === "End") to = rows.length - 1;
    else if (e.key === "PageDown") to = Math.min(k + 10, rows.length - 1);
    else if (e.key === "PageUp") to = Math.max(k - 10, 0);
    else if (e.key.length === 1 && e.key !== " ") {
      // A letter goes to the next folder that begins with it.
      for (var j = 1; j <= rows.length && to < 0; j++) {
        var r = rows[(k + j) % rows.length];
        if (r.querySelector(".xf-t").textContent.toLowerCase().indexOf(e.key.toLowerCase()) === 0) to = (k + j) % rows.length;
      }
      e.preventDefault();
    }
    if (to < 0) return;
    e.preventDefault();
    if (col === ui.list) pick(rows[to]); else rows[to].focus();
  }, true);

  // The button beside the look controls (every look shows one set of them).
  function badge() {
    document.querySelectorAll(".lookctl").forEach(function (m) {
      var b = button("lookbtn xf-badge", "", show);
      b.title = T.current + X.cwd;
      b.setAttribute("aria-label", b.title);
      b.setAttribute("aria-haspopup", "dialog");
      b.appendChild(icon("folder"));
      b.appendChild(el("span", "xf-t", base(X.cwd)));
      m.parentNode.insertBefore(b, m);
    });
  }
  function menuEntry(menu) {
    var after = menu.querySelector('[data-mi="newchat"]');
    if (!after || menu.querySelector('[data-mi="folder"]')) return;
    var d = el("div", "mi");
    d.setAttribute("data-mi", "folder");
    d.setAttribute("role", "menuitem");
    d.tabIndex = -1;
    d.appendChild(el("span", "check"));
    d.appendChild(el("span", "grow", T.menu));
    d.appendChild(el("small", "", base(X.cwd)));
    d.onclick = function () { menu.classList.remove("open"); show(); };
    menu.insertBefore(d, after.nextSibling);
  }

  var css = "#xfBox{position:fixed;inset:0;z-index:80;background:rgba(0,0,0,.42);display:flex;align-items:flex-start;justify-content:center;padding:8vh 16px 0}" +
    "#xfBox.xf-first{background:none}" +
    ".xf-card{box-sizing:border-box;width:min(700px,100%);max-height:84vh;overflow:auto;padding:18px 20px;background:var(--bg,#fff);color:var(--fg,#1a1e26);border:1px solid var(--line2,#c3c8d1);border-radius:8px;font-size:13.5px;line-height:1.45}" +
    ".xf-card h2{margin:0 0 12px;font-size:15px;font-weight:600}.xf-card p{margin:0}.xf-card .xf-intro{margin:-6px 0 14px;color:var(--dim,#4a5261)}" +
    ".xf-ic{width:16px;height:16px;flex:none;fill:none;stroke:currentColor;stroke-width:1.3;stroke-linecap:round;stroke-linejoin:round}" +
    ".xf-line{display:flex;gap:8px;margin:0 0 10px}" +
    ".xf-path{box-sizing:border-box;flex:1;min-width:0;height:32px;padding:0 10px;border:1px solid var(--line2,#c3c8d1);border-radius:6px;background:var(--bg,#fff);color:inherit;font:12.5px var(--mono,ui-monospace,monospace)}" +
    ".xf-b{min-height:32px;padding:0 14px;border:1px solid var(--line2,#c3c8d1);border-radius:6px;background:var(--bg,#fff);color:inherit;font:inherit;font-weight:500;cursor:pointer}" +
    ".xf-b:hover:not(:disabled){background:var(--hover,#e3e6ec)}.xf-b:disabled{opacity:.5;cursor:default}.xf-b[hidden]{display:none}" +
    ".xf-main,.xf-main:hover:not(:disabled){background:var(--accent-bg,#1d5bd0);border-color:var(--accent-bg,#1d5bd0);color:var(--accent-fg,#fff)}" +
    ".xf-up{display:inline-flex;align-items:center;padding:0 8px}" +
    ".xf-cols{display:grid;grid-template-columns:190px 1fr;border:1px solid var(--line,#dcdfe5);border-radius:6px;overflow:hidden}" +
    ".xf-places,.xf-list{box-sizing:border-box;height:min(300px,40vh);overflow:auto;padding:4px}.xf-places{border-right:1px solid var(--line,#dcdfe5)}" +
    ".xf-places h3{margin:8px 8px 2px;font-size:11.5px;font-weight:600;color:var(--mute,#5c6575)}" +
    ".xf-row{display:flex;align-items:center;gap:8px;box-sizing:border-box;width:100%;min-height:28px;padding:3px 8px;border:0;border-radius:5px;background:none;color:inherit;font:inherit;text-align:left;cursor:pointer}" +
    ".xf-row:hover,.xf-row[aria-current]{background:var(--hover,#e3e6ec)}.xf-row .xf-ic{color:var(--mute,#5c6575)}" +
    ".xf-t{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.xf-row small{margin-left:auto;flex:none;color:var(--mute,#5c6575);font-size:11.5px}" +
    ".xf-row:focus-visible,.xf-b:focus-visible,.xf-path:focus-visible,.xf-list:focus-visible{outline:2px solid var(--focus,#1d5bd0);outline-offset:-2px}.xf-main:focus-visible{outline-offset:2px}" +
    ".xf-card .xf-none{padding:6px 8px;color:var(--mute,#5c6575)}.xf-card .xf-note{margin-top:6px;color:var(--mute,#5c6575);font-size:12.5px}.xf-card .xf-note:empty,.xf-card .xf-say:empty{display:none}" +
    ".xf-hid{display:inline-flex;align-items:center;gap:7px;margin-top:10px;color:var(--dim,#4a5261);cursor:pointer}.xf-hid input{margin:0;accent-color:var(--accent-bg,#1d5bd0)}" +
    ".xf-card .xf-say{margin-top:12px;overflow-wrap:anywhere;user-select:text}.xf-card .xf-err{color:var(--err,#bf3328)}" +
    ".xf-card .xf-warn{padding:8px 10px;background:var(--warn-soft,#fff7e0);border:1px solid var(--warn-line,#d6a535);border-radius:6px}" +
    ".xf-foot{display:flex;flex-wrap:wrap;gap:8px;justify-content:flex-end;margin-top:14px}.xf-body[inert]{opacity:.5}" +
    ".sk-teletype .xf-card,.sk-teletype .xf-b,.sk-teletype .xf-path,.sk-teletype .xf-cols,.sk-teletype .xf-row,.sk-teletype .xf-warn{border-radius:0}" +
    ".sk-beseda .xf-card{border-radius:20px}.sk-beseda .xf-b,.sk-beseda .xf-path{border-radius:999px}.sk-beseda .xf-path{padding:0 14px}.sk-beseda .xf-cols{border-radius:14px}.sk-beseda .xf-row{border-radius:10px}" +
    ".app .xf-badge{margin-right:6px;align-self:center;max-width:200px;color:var(--fg)}" +
    // Short of room, the title of the chat comes first; this header names the
    // folder under it as well.
    "@container hdr (max-width:860px){.head .xf-badge .xf-t{display:none}}" +
    "@media (max-width:640px){#xfBox{padding:8px 8px 0}.xf-card{max-height:calc(100vh - 16px);padding:14px}" +
    ".xf-cols{grid-template-columns:1fr}.xf-places{height:auto;max-height:24vh;border-right:0;border-bottom:1px solid var(--line,#dcdfe5)}.xf-list{height:34vh}" +
    ".xf-foot .xf-b{flex:1 1 auto}.app .xf-badge{flex:none}.xf-badge .xf-t{display:none}}";

  document.addEventListener("DOMContentLoaded", function () {
    document.head.appendChild(el("style", "", css));
    if (X.first) { show(); return; }
    badge();
    var menu = document.getElementById("menu");
    if (menu) new MutationObserver(function () { menuEntry(menu); }).observe(menu, { childList: true });
  });
})();
