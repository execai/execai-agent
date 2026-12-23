// The update of the agent in the page of execai ui (update.go). The panel
// itself comes from vscode-vbai and knows nothing of this: the script adds an
// entry to its menu, a button to its head while there is a newer version, and
// a dialog of its own, drawn with the panel's colours.
(function () {
  "use strict";
  var T = window.execaiUpdateTexts, state = null, box = null, timer = 0, gone = false, confirmBusy = false, askNote = "";

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text) n.textContent = text;
    return n;
  }
  function moving() { return !!state && (state.phase === "checking" || state.phase === "updating"); }
  function call(body) {
    var o = body ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) } : {};
    return fetch("/update", o).then(function (r) {
      if (r.status !== 200 && r.status !== 409) throw new Error("HTTP " + r.status);
      return r.json().then(function (s) { state = s; return r.status; });
    });
  }
  function next() {
    clearTimeout(timer);
    if (!gone) timer = setTimeout(poll, moving() ? 400 : box ? 5000 : 15 * 60 * 1000);
  }
  function poll() { call().then(draw, function () { if (box && !gone) lost(); }).then(next); }
  function act(body) {
    askNote = "";
    call(body).then(draw, lost).then(next);
  }
  function lost() { if (state) { state.error = T.lost; draw(); } }

  function restart() {
    call({ action: "restart", confirm: confirmBusy }).then(function (code) {
      if (code === 409) { confirmBusy = true; askNote = state.note || ""; draw(); return; }
      gone = true;
      clearTimeout(timer);
      draw();
    }, lost);
  }

  function button(id, text, main, on) {
    var b = el("button", "xu-b" + (main ? " xu-main" : ""), text);
    b.type = "button";
    b.id = id;
    b.onclick = on;
    return b;
  }
  function row(list, k, v, id) {
    if (!v) return;
    list.appendChild(el("dt", "", k));
    var d = el("dd", "", v);
    d.id = id;
    list.appendChild(d);
  }

  function draw() {
    badge();
    if (!box || !state) return;
    var card = box.firstChild, had = document.activeElement && card.contains(document.activeElement) ? document.activeElement.id : "";
    card.textContent = "";
    var h = el("h2", "", T.title);
    h.id = "xuTitle";
    card.appendChild(h);
    var l = el("dl");
    row(l, T.running, state.running, "xuRunning");
    row(l, T.latest, state.latest, "xuLatest");
    row(l, T.file, state.target, "xuFile");
    card.appendChild(l);
    var say = el("div");
    say.setAttribute("role", "status");
    card.appendChild(say);
    var line = function (id, cls, text) {
      if (!text) return;
      var p = el("p", cls, text);
      p.id = id;
      say.appendChild(p);
    };
    line("xuMsg", "", gone ? T.restarting : state.message + (state.percent >= 0 ? " " + state.percent + "%" : ""));
    if (!gone && moving()) {
      var bar = el("progress");
      if (state.percent >= 0) { bar.max = 100; bar.value = state.percent; }
      bar.setAttribute("aria-label", state.message);
      card.appendChild(bar);
    }
    if (!gone) {
      line("xuErr", "xu-err", state.error);
      line("xuNote", "", askNote || state.note);
    }
    var foot = el("div", "xu-foot");
    card.appendChild(foot);
    var done = state.phase === "done";
    if (!gone && !moving()) {
      if (done) {
        foot.appendChild(button("xuRestart", askNote ? T.restartNow : T.restart, true, restart));
      } else {
        if (state.can_update) foot.appendChild(button("xuUpdate", T.update, true, function () { act({ action: "update" }); }));
        if (state.can_user) {
          var u = button("xuUser", T.updateUser, true, function () { act({ action: "update_user" }); });
          u.title = state.user_target;
          foot.appendChild(u);
        }
        foot.appendChild(button("xuCheck", T.check, false, function () { act({ action: "check" }); }));
      }
    }
    foot.appendChild(button("xuClose", done && !gone ? T.later : T.close, false, close));
    var f = (had && document.getElementById(had)) || foot.firstChild;
    f.focus();
  }

  var before = null;
  function open() {
    if (box) return;
    before = document.activeElement;
    confirmBusy = false;
    askNote = "";
    box = el("div");
    box.id = "xuBox";
    var card = el("div");
    card.setAttribute("role", "dialog");
    card.setAttribute("aria-modal", "true");
    card.setAttribute("aria-labelledby", "xuTitle");
    box.appendChild(card);
    box.onmousedown = function (e) { if (e.target === box) close(); };
    document.body.appendChild(box);
    draw();
    poll();
  }
  function close() {
    if (!box) return;
    box.remove();
    box = null;
    if (before && before.isConnected) before.focus();
    next();
  }
  // Keys stay in the dialog: in the panel under it Escape stops the turn.
  addEventListener("keydown", function (e) {
    if (!box) return;
    e.stopImmediatePropagation();
    if (e.key === "Escape") { e.preventDefault(); close(); return; }
    if (e.key !== "Tab") {
      if (!box.contains(document.activeElement)) e.preventDefault();
      return;
    }
    e.preventDefault();
    var b = Array.prototype.slice.call(box.querySelectorAll("button")), i = b.indexOf(document.activeElement);
    b[(i + (e.shiftKey ? b.length - 1 : 1)) % b.length].focus();
  }, true);

  // The button beside the look controls (every look shows one set of them):
  // only while there is something to do.
  function badge() {
    var on = !!state && !gone && (state.available || state.phase === "done");
    document.querySelectorAll(".xu-badge").forEach(function (b) { b.remove(); });
    if (!on) return;
    document.querySelectorAll(".lookctl").forEach(function (m) {
      var b = el("button", "btn2 xu-badge", (state.phase === "done" ? "↻ " : "↑ ") + state.latest);
      b.type = "button";
      b.title = state.phase === "done" ? T.restart : T.available + " " + state.latest;
      b.setAttribute("aria-label", b.title);
      b.onclick = open;
      m.parentNode.insertBefore(b, m);
    });
  }

  function menuEntry(menu) {
    if (!menu.querySelector('[data-mi="newchat"]') || menu.querySelector('[data-mi="updates"]')) return;
    var d = el("div", "mi");
    d.setAttribute("data-mi", "updates");
    d.appendChild(el("span", "check"));
    d.appendChild(el("span", "grow", T.menu));
    if (state) d.appendChild(el("small", "", state.available ? state.running + " → " + state.latest : state.running));
    d.onclick = function () { menu.classList.remove("open"); open(); };
    menu.appendChild(el("div", "sep"));
    menu.appendChild(d);
  }

  var css = "#xuBox{position:fixed;inset:0;z-index:80;background:rgba(0,0,0,.42);display:flex;align-items:flex-start;justify-content:center;padding:12vh 16px 0}" +
    "#xuBox>div{box-sizing:border-box;width:min(460px,100%);max-height:76vh;overflow:auto;padding:18px 20px;background:var(--bg,#fff);color:var(--fg,#1a1e26);border:1px solid var(--line2,#c3c8d1);border-radius:8px;font-size:13.5px;line-height:1.45}" +
    ".sk-teletype #xuBox>div,.sk-teletype .xu-b{border-radius:0}.sk-beseda #xuBox>div{border-radius:20px}.sk-beseda .xu-b{border-radius:999px}" +
    "#xuBox h2{margin:0 0 12px;font-size:15px;font-weight:600}#xuBox dl{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;margin:0 0 12px}" +
    "#xuBox dt{color:var(--mute,#5c6575)}#xuBox dd{margin:0;overflow-wrap:anywhere;user-select:text}" +
    "#xuBox p{margin:0 0 10px;overflow-wrap:anywhere;white-space:pre-line;user-select:text}#xuBox .xu-err{color:var(--err,#d6453d)}" +
    "#xuBox progress{width:100%;height:6px;margin:0 0 10px;accent-color:var(--accent,#1d5bd0)}" +
    ".xu-foot{display:flex;flex-wrap:wrap;gap:8px;justify-content:flex-end;margin-top:6px}" +
    ".xu-b{min-height:30px;padding:0 14px;border:1px solid var(--line2,#c3c8d1);border-radius:6px;background:var(--bg,#fff);color:inherit;font:inherit;font-weight:500;cursor:pointer}" +
    ".xu-b:hover{background:var(--hover,#e3e6ec)}.xu-main,.xu-main:hover{background:var(--accent-bg,#1d5bd0);border-color:var(--accent-bg,#1d5bd0);color:var(--accent-fg,#fff)}" +
    ".xu-badge{flex:none;align-self:center;margin-right:6px}";

  document.addEventListener("DOMContentLoaded", function () {
    document.head.appendChild(el("style", "", css));
    var menu = document.getElementById("menu");
    if (menu) new MutationObserver(function () { menuEntry(menu); }).observe(menu, { childList: true });
    poll();
  });
})();
