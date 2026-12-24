// The last chosen look, theme and sidebar state, carried between the windows
// of different folders (look.go). Runs before the panel's own script, which
// reads the same keys and draws by them: nothing flickers.
(function () {
  "use strict";
  var last = window.execaiLook, pre = "execai:ui:", keys = ["skin", "theme", "side"], store;
  try { store = window.localStorage; } catch (e) { return; }
  function now() {
    var v = {};
    keys.forEach(function (k) { v[k] = store.getItem(pre + k) || ""; });
    return v;
  }
  // The look with its theme, and the sidebar, each on its own. What was
  // picked in this window stays; what was only carried here ("given") follows
  // the last choice.
  function give(name, group) {
    var line = function (v) { return group.map(function (k) { return v[k]; }).join("|"); };
    var mine = line(now()), next = line(last), none = group.map(function () { return ""; }).join("|");
    if (next === none || (mine !== none && mine !== store.getItem(pre + "given:" + name))) return;
    group.forEach(function (k) { if (last[k]) store.setItem(pre + k, last[k]); else store.removeItem(pre + k); });
    store.setItem(pre + "given:" + name, next);
  }
  try { give("look", ["skin", "theme"]); give("side", ["side"]); } catch (e) { /* no storage: the defaults */ }

  var sending = false, again = false;
  function send() {
    if (sending) { again = true; return; }
    sending = true;
    var done = function () { sending = false; if (again) { again = false; send(); } };
    fetch("/look", { method: "POST", keepalive: true, headers: { "Content-Type": "application/json" }, body: JSON.stringify(now()) }).then(done, done);
  }
  // The panel writes its picks one key at a time; they go together.
  var timer = 0, set = Storage.prototype.setItem;
  Storage.prototype.setItem = function (k, v) {
    set.call(this, k, v);
    if (this === store && keys.indexOf(String(k).slice(pre.length)) >= 0 && String(k).indexOf(pre) === 0) {
      clearTimeout(timer);
      timer = setTimeout(send, 0);
    }
  };
  // Nothing is kept yet, and this window has a choice from before.
  try {
    var v = now();
    if (!last.skin && !last.theme && !last.side && (v.skin || v.theme || v.side)) send();
  } catch (e) { /* no storage */ }
})();
