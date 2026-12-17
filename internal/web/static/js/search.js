// The card view, the search bar, the card size, and the keyboard shortcuts
// of the search page. Datastar loads the results and the card view. This
// file only reacts to the user.
(() => {
  // A page without the search page frame, such as the 404 page, needs
  // nothing of this file.
  if (!document.documentElement.dataset.size) return;
  ("use strict");

  const sizeKey = "kfsearch.size";
  // The desk range of the slider comes from the page (web.SizeData):
  // "min,max,step,default".
  const [minSize, maxSize, step, defaultSize] = document.documentElement.dataset.size
    .split(",")
    .map(Number);

  // On a narrow screen the slider sets the number of columns, from maxCols
  // at the left end to one card wide at the right end.
  const colsKey = "kfsearch.cols";
  const maxCols = 7;
  const narrow = window.matchMedia("(max-width: 720px)");

  const load = (key) => {
    try {
      return Number(localStorage.getItem(key)) || 0;
    } catch {
      return 0;
    }
  };

  const save = (key, n) => {
    try {
      localStorage.setItem(key, String(n));
    } catch {
      // Storage can be off. The size then lasts for this page only.
    }
  };

  // range sets the slider bounds and value, and the filled part of the
  // track, for the browsers without a progress pseudo-element.
  const range = (input, min, max, stepBy, value) => {
    input.min = String(min);
    input.max = String(max);
    input.step = String(stepBy);
    input.value = String(value);
    input.style.setProperty("--fill", `${((value - min) / (max - min)) * 100}%`);
  };

  // setSize takes a slider value: the tile width in pixels, or on a narrow
  // screen maxCols + 1 - the number of columns.
  const setSize = (n) => {
    const input = document.getElementById("size");
    if (narrow.matches) {
      const v = Math.min(maxCols, Math.max(1, n));
      const cols = maxCols + 1 - v;
      document.documentElement.style.setProperty("--cols", String(cols));
      if (input) range(input, 1, maxCols, 1, v);
      save(colsKey, cols);
      return;
    }
    const size = Math.min(maxSize, Math.max(minSize, n));
    document.documentElement.style.setProperty("--tile", `${size}px`);
    if (input) range(input, minSize, maxSize, step, size);
    save(sizeKey, size);
  };

  // current returns the slider value of the saved size.
  const current = () =>
    narrow.matches ? maxCols + 1 - (load(colsKey) || 2) : load(sizeKey) || defaultSize;
  const grow = () => (narrow.matches ? 1 : step);
  narrow.addEventListener("change", () => setSize(current()));

  const $ = (id) => document.getElementById(id);
  const zoom = () => $("zoom");
  const input = () => $("q");

  // ---- The card view -------------------------------------------------

  // The URL holds the open card (/card/ID), so a reload and the back button
  // work. A card view that the page opened puts a history entry, so back
  // closes it or goes to the card before.
  let opener = null;
  let fromHistory = false;
  // fromCard is set while a filter from the card view runs: it holds the
  // card view's scroll place.
  let fromCard = null;
  // pressed is the card view filter button of a long press: its click
  // excludes the value. The facets package has its own long press.
  let pressed = null;
  let pressTimer = 0;
  const longPress = 500;
  const pressable = "#zoom .cv-filter, #zoom .set-filter";

  document.addEventListener("pointerdown", (e) => {
    const b = e.target.closest?.(pressable);
    clearTimeout(pressTimer);
    pressed = null;
    if (!b || e.pointerType === "mouse") return;
    pressTimer = setTimeout(() => {
      pressed = b;
    }, longPress);
  });
  for (const t of ["pointerup", "pointercancel", "pointermove"]) {
    document.addEventListener(t, (e) => {
      if (t !== "pointermove" || Math.abs(e.movementX) + Math.abs(e.movementY) > 4) {
        clearTimeout(pressTimer);
      }
    });
  }
  // A long press opens no context menu on a filter button.
  document.addEventListener("contextmenu", (e) => {
    if (e.target.closest?.(pressable)) e.preventDefault();
  });

  // A filter of the card view can be a link with role="button". Enter
  // follows a link. Space presses a button, so Space clicks it too. The
  // facets package does the same for the sidebar values.
  document.addEventListener("keydown", (e) => {
    if (e.defaultPrevented) return;
    if (e.key !== " " || e.repeat || e.metaKey || e.ctrlKey || e.altKey) return;
    const a = e.target.closest?.('a[role="button"]');
    if (!a) return;
    e.preventDefault();
    a.click();
  });

  // An open card view has the card page URL (/card/ID), with the query of
  // the results. home is the path of the results under it: "/", or a
  // browse page such as "/house/dis". An old link with card=ID works too.
  const cardPath = "/card/";
  let home = location.pathname.startsWith(cardPath) ? "/" : location.pathname;

  const cardParam = () =>
    location.pathname.startsWith(cardPath)
      ? decodeURIComponent(location.pathname.slice(cardPath.length))
      : new URLSearchParams(location.search).get("card");

  const withCard = (id) => {
    const url = new URL(location.href);
    url.searchParams.delete("card");
    url.pathname = id ? cardPath + encodeURIComponent(id) : home;
    return url;
  };

  const hideZoom = () => {
    const z = zoom();
    if (!z || z.hidden) return false;
    z.hidden = true;
    if (opener && document.contains(opener)) opener.focus();
    return true;
  };

  const closeZoom = () => {
    const z = zoom();
    if (!z || z.hidden) return false;
    // Each card viewed from the card view is a history entry, so back and
    // forward step between the cards. Closing goes back past all of them in
    // one step, to the results.
    if (history.state && history.state.kfcard) {
      history.go(-(history.state.depth || 1));
    } else {
      history.replaceState(history.state, "", withCard(""));
      hideZoom();
    }
    return true;
  };

  // openCard asks the server for the card view of a card.
  const openCard = (id, p) => {
    const b = $("cardload");
    if (!b || !id) return;
    b.dataset.id = id;
    b.dataset.p = p == null ? "" : String(p);
    b.click();
  };

  // showPrinting shows the image, the card text, the flavor text, and the
  // artist of one printing.
  const showPrinting = (btn) => {
    const z = zoom();
    const img = $("zoom-img");
    if (img && btn.dataset.img) img.src = btn.dataset.img;
    for (const f of z.querySelectorAll(".kf-cv-facts [data-print], .kf-cv-text[data-print]")) {
      f.hidden = f.dataset.print !== btn.dataset.print;
    }
    // A house button marks itself and its set row. The set row keeps the
    // shown house, so the row shows that printing again.
    const row = btn.closest("li");
    const main = row?.querySelector(".kf-cv-set-row");
    if (main && btn !== main) {
      main.dataset.print = btn.dataset.print;
      main.dataset.img = btn.dataset.img;
    }
    for (const b of z.querySelectorAll(".kf-cv-print[data-print]")) {
      const on =
        b === btn ||
        (b === main && b.closest("li") === row) ||
        (btn === main &&
          b.classList.contains("kf-cv-variant") &&
          b.dataset.print === btn.dataset.print);
      b.classList.toggle("active", on);
      b.setAttribute("aria-pressed", String(on));
      if (on) b.setAttribute("aria-current", "true");
      else b.removeAttribute("aria-current");
    }
  };

  // stepCard opens the card of the result d places from the open card: the
  // next result (1) or the one before (-1). The left and right arrow keys
  // and a swipe call it. It returns false if there is no such result.
  let stepping = false;
  const stepCard = (d) => {
    const z = zoom();
    if (!z || z.hidden) return false;
    const all = tiles();
    let i =
      opener && document.contains(opener) && opener.dataset.id === z.dataset.card
        ? all.indexOf(opener)
        : all.findIndex((t) => t.dataset.id === z.dataset.card);
    if (i < 0) return false;
    i += d;
    if (i < 0 || i >= all.length) return false;
    const t = all[i];
    // The grid behind the view follows, so the next batch loads in time.
    t.scrollIntoView({ block: "nearest" });
    stepping = true;
    opener = t;
    openCard(t.dataset.id, t.dataset.p);
    return true;
  };

  // updateSteps shows the step bar of the card view with the place of the
  // card in the results, and hides the button at either end of the
  // results. A card page without results hides the bar.
  const updateSteps = () => {
    const z = zoom();
    if (!z) return;
    const all = tiles();
    const i = all.findIndex((t) => t.dataset.id === z.dataset.card);
    // The results load in batches: the count of the search is the total.
    const n = Math.max(all.length, Number($("count")?.dataset.count) || 0);
    // Set an attribute or a text only when it changes, so the observer of
    // the view does not call this again.
    const set = (b, h) => {
      if (b && b.hidden !== h) b.hidden = h;
    };
    set(z.querySelector(".zoom-bar"), i < 0 || n < 2);
    set(z.querySelector(".mk-peek-prev"), i <= 0);
    set(z.querySelector(".mk-peek-next"), i < 0 || i >= all.length - 1);
    const count = z.querySelector(".zoom-count");
    const text = i < 0 ? "" : `${i + 1} / ${n.toLocaleString("en-US")}`;
    if (count && count.textContent !== text) count.textContent = text;
  };

  // A swipe to the left or the right in the card view steps through the
  // results. A pinch-zoomed page pans instead.
  let swipe = null;
  document.addEventListener(
    "touchstart",
    (e) => {
      const z = zoom();
      swipe = null;
      if (!z || z.hidden || e.touches.length !== 1 || !z.contains(e.target)) return;
      if ((window.visualViewport?.scale || 1) > 1.01) return;
      swipe = { x: e.touches[0].clientX, y: e.touches[0].clientY };
    },
    { passive: true },
  );
  document.addEventListener(
    "touchend",
    (e) => {
      if (!swipe || e.changedTouches.length !== 1) return;
      const dx = e.changedTouches[0].clientX - swipe.x;
      const dy = e.changedTouches[0].clientY - swipe.y;
      swipe = null;
      if (Math.abs(dx) > 60 && Math.abs(dx) > 2 * Math.abs(dy)) stepCard(dx < 0 ? 1 : -1);
    },
    { passive: true },
  );

  window.addEventListener("popstate", () => {
    const id = cardParam();
    const z = zoom();
    if (!id) {
      hideZoom();
      return;
    }
    if (z && !z.hidden && z.dataset.card === id) return;
    fromHistory = true;
    openCard(id);
  });

  // ---- The live search calls these from the server's scripts --------

  // swapping is set while a new card view loads hidden (swapIn).
  let swapping = 0;

  window.kfsearch = {
    // swapParam asks the server for a hidden card view when the card view
    // is open, so swapIn can show it without a close and an open.
    swapParam() {
      const z = zoom();
      return z && !z.hidden ? "&swap=1" : "";
    },
    // swapIn shows the card view that loaded hidden (#zoom-pending) in place
    // of the open one, after its image is loaded. A newer swap wins.
    async swapIn(id) {
      const n = ++swapping;
      const next = $("zoom-pending");
      if (!next) return;
      const img = next.querySelector("img");
      if (img && !img.complete) {
        await new Promise((done) => {
          img.addEventListener("load", done, { once: true });
          img.addEventListener("error", done, { once: true });
          setTimeout(done, 2500);
        });
      }
      if (n !== swapping || !document.contains(next)) return;
      const z = zoom();
      next.id = "zoom";
      if (z) z.replaceWith(next);
      else document.querySelector("main")?.append(next);
      this.opened(id);
    },
    opened(id) {
      const z = zoom();
      if (!z) return;
      // One modal at a time: the card view replaces an open dialog.
      for (const d of document.querySelectorAll("dialog[open]")) d.close();
      const wasOpen = !z.hidden;
      z.hidden = false;
      if (id && cardParam() !== id && !fromHistory) {
        // depth counts the card entries since the results, so closing can go
        // back to the results in one step.
        const depth =
          wasOpen && history.state && history.state.kfcard
            ? (history.state.depth || 1) + (stepping ? 0 : 1)
            : 1;
        // A step to the next result replaces the card entry: back goes to
        // the results, not through every card on the way.
        if (stepping && wasOpen) history.replaceState({ kfcard: true, depth }, "", withCard(id));
        else history.pushState({ kfcard: true, depth }, "", withCard(id));
      }
      fromHistory = false;
      stepping = false;
      updateSteps();
      z.querySelector(".mk-card-close")?.focus({ preventScroll: true });
    },
    // filterURL returns the live search URL for a filter button in the card
    // view: the button's term, negated for an Alt-click or a long press, and
    // the open card with its shown printing, so the server sends the card
    // view back with the new marks.
    filterURL(el, evt) {
      const z = zoom();
      const exclude = evt.altKey || pressed === el;
      pressed = null;
      const term = (exclude ? "-" : "") + el.dataset.term;
      const p = z?.querySelector(".kf-cv-print.active[data-print]")?.dataset.print || "0";
      fromCard = { scroll: z?.querySelector(".zoom .mk-card")?.scrollTop || 0 };
      const u = new URLSearchParams({ op: "toggle", term, card: z?.dataset.card || "", p });
      return "/results?" + u;
    },
    // update puts a new query in the URL and the title. It drops the place
    // in the results (at=N) and closes the card view, because the results
    // are new. A filter from the card view keeps the card view open: the
    // results under it are new, and closing it shows them.
    update({ url, title }) {
      const now = new URL(location.href);
      const next = new URL(url, location.href);
      // The results are new if the path of the results or the query is.
      const was = home + "?" + now.searchParams.get("q");
      home = next.pathname;
      if (was !== home + "?" + next.searchParams.get("q")) {
        window.scrollTo(0, 0);
        const z = zoom();
        if (fromCard && z && !z.hidden) {
          // The card entries behind this one have the old query, so the
          // card view now closes in place (closeZoom without a card state).
          next.pathname = cardPath + encodeURIComponent(z.dataset.card);
          history.replaceState(null, "", next);
          const card = z.querySelector(".zoom .mk-card");
          if (card) card.scrollTop = fromCard.scroll;
        } else {
          history.replaceState(null, "", next);
          hideZoom();
        }
      }
      fromCard = null;
      if (title) document.title = title;
    },
  };

  // ---- Autocomplete ----------------------------------------------------

  // The search bar completes the word at the caret. A focus or a click
  // opens the list: with no word at the caret, it shows every field with a
  // short description. After "field:" it shows the values of the field.

  let acData = null;
  const acFields = () => {
    if (acData) return acData;
    try {
      acData = JSON.parse($("acdata")?.dataset.json || "{}").fields || [];
    } catch {
      acData = [];
    }
    return acData;
  };

  // The text folding is in text.js, which the tests check against Go.
  const { fold, norm } = globalThis.kfText;

  const opRe = /(!=|<=|>=|=|:|<|>)/;
  const empty = { items: [], at: -1, start: 0, end: 0 };
  let ac = empty;

  const closeAC = () => {
    const ul = $("ac");
    if (ul) {
      ul.hidden = true;
      ul.replaceChildren();
    }
    input()?.setAttribute("aria-expanded", "false");
    ac = empty;
  };

  // maxItems is the most values in the list, for a field with many values
  // such as the card names.
  const maxItems = 50;

  // valueItem is a value in the list: its name first ("Star Alliance"),
  // then the text that the query takes ("staralliance").
  const valueItem = (f, v, insert) => {
    const name = f.labels && f.labels[v];
    return {
      text: name || v,
      insert,
      note: name && fold(name) !== fold(v) ? v : "",
      icon: f.icons && f.icons[v],
    };
  };

  // loadRemote fetches the values of a field that the page does not hold,
  // such as the card names, once, and then suggests again.
  const loadRemote = (f) => {
    if (f.loading) return;
    f.loading = true;
    fetch(f.remote)
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))))
      .then((d) => {
        f.values = d.values || [];
        f.labels = d.labels || {};
        suggest();
      })
      .catch(() => {
        f.loading = false;
      });
  };

  // label is the text of a field in the list: "house:" or "is:".
  const label = (f) => `${f.name}:`;

  // fieldItems are the fields whose name or alias starts with the prefix.
  const fieldItems = (p) =>
    acFields()
      .filter((f) => !p || f.name.startsWith(p) || (f.alias && f.alias.startsWith(p)))
      .map((f) => ({
        text: label(f),
        insert: label(f),
        note: f.alias ? `${f.alias}: · ${f.desc || ""}` : f.desc || "",
        field: true,
      }));

  // opItems are the operators that can follow a term.
  const opItems = (p) =>
    [
      { text: "or", insert: "or ", note: "Either side matches" },
      { text: "not", insert: "not ", note: "The next term does not match" },
      { text: "(", insert: "(", note: "Start a group" },
    ].filter((o) => !p || o.text.startsWith(p));

  // numItems are the comparisons that can follow a field or a key that
  // takes a number. base is the text before the operator ("power",
  // "keyword:assault"), and rangeBase is the text before a range.
  const numItems = (base, rangeBase) =>
    [
      ["=", "Equal to"],
      ["!=", "Not equal to"],
      ["<", "Less than"],
      ["<=", "Less than or equal to"],
      [">", "More than"],
      [">=", "More than or equal to"],
    ]
      .map(([o, note]) => ({ text: o, insert: base + o, note, num: true }))
      .concat([
        {
          text: ":2..4",
          insert: rangeBase,
          note: "A range: type the low and the high number",
          num: true,
        },
      ]);

  // norm is a value without case and punctuation, as the query compares it.
  // wordAt returns the word around the caret: its start and end, and the
  // part before the caret. A word ends at a space or a parenthesis.
  const wordAt = (q) => {
    const caret = q.selectionStart ?? q.value.length;
    const before = q.value.slice(0, caret);
    const after = q.value.slice(caret);
    const start = caret - (before.match(/[^\s()]*$/)?.[0].length ?? 0);
    const end = caret + (after.match(/^[^\s()]*/)?.[0].length ?? 0);
    return { start, end, word: q.value.slice(start, caret), caret };
  };

  // suggest fills the list for the word at the caret.
  const suggest = () => {
    const q = input();
    if (!q || document.activeElement !== q) return closeAC();
    const { start, end, word } = wordAt(q);
    const neg = word.startsWith("-") ? 1 : 0;
    const w = word.slice(neg);
    let items = [];
    let from = start + neg;
    const op = w.match(opRe);
    if (op) {
      const name = w.slice(0, op.index).toLowerCase();
      const f = acFields().find((x) => x.name === name || x.alias === name);
      const rest = w.slice(op.index + op[0].length);
      // After "power:" or "keyword:assault", where a number goes, suggest
      // the comparisons.
      if (f && op[0] === ":" && rest === "" && f.num) {
        const base = w.slice(0, op.index);
        // A keyed field (enhance) also offers its keys after the
        // comparisons: enhance:capture, enhance:dis.
        const keys = (f.values || []).map((v) => valueItem(f, v, base + ":" + v));
        ac = { items: numItems(base, base + ":").concat(keys), at: -1, start: start + neg, end };
        return render();
      }
      if (f && op[0] === ":" && rest && (f.numkeys || []).includes(norm(rest))) {
        ac = { items: numItems(w, w + ":"), at: -1, start: start + neg, end };
        return render();
      }
      if (f && f.remote && !f.values) {
        loadRemote(f);
        return closeAC();
      }
      if (!f || !f.values) return closeAC();
      let vs = op.index + op[0].length;
      if (f.list) {
        const comma = w.lastIndexOf(",");
        if (comma >= vs) vs = comma + 1;
      }
      if (f.name === "sort" && w[vs] === "-") vs++;
      const p = fold(w.slice(vs));
      // A value matches by its query text or by its label: "worlds" finds
      // wc, whose label is "Worlds Collide".
      const label = (v) => (f.labels && f.labels[v]) || "";
      const starts = f.values.filter((v) => fold(v).startsWith(p) || fold(label(v)).startsWith(p));
      const has = f.values.filter(
        (v) => !starts.includes(v) && (fold(v).includes(p) || fold(label(v)).includes(p)),
      );
      items = starts
        .concat(has)
        .filter((v) => fold(v) !== p)
        .slice(0, maxItems)
        .map((v) => valueItem(f, v, v));
      from = start + neg + vs;
    } else {
      const p = w.toLowerCase();
      const before = q.value.slice(0, start).trim();
      // After a term, the operators come first. At the start of the query
      // or after "(", "or", or "not", only the fields make sense.
      const afterTerm = before !== "" && !/(^|\s)(or|and|not)$|\($/i.test(before);
      items = fieldItems(p);
      if (afterTerm && !neg) items = opItems(p).concat(items);
    }
    if (items.length === 0) return closeAC();
    // No item is chosen at first, so Enter still runs the query. Tab takes
    // the first item, and the arrow keys choose one.
    ac = { items, at: -1, start: from, end };
    render();
  };

  const render = () => {
    const ul = $("ac");
    if (!ul) return;
    ul.replaceChildren(
      ...ac.items.map((it, i) => {
        const li = document.createElement("li");
        li.role = "option";
        li.id = `ac-${i}`;
        li.dataset.i = String(i);
        li.setAttribute("aria-selected", String(i === ac.at));
        // A house or an enhance value shows its icon before the text.
        if (it.icon) {
          const ic = document.createElement(it.icon.mask ? "span" : "img");
          ic.className = it.icon.mask ? "ico mask" : "ico";
          if (it.icon.mask) ic.style.setProperty("--ico", `url(${it.icon.url})`);
          else ic.src = it.icon.url;
          ic.setAttribute("aria-hidden", "true");
          li.append(ic);
        }
        const t = document.createElement("span");
        t.className = "ac-text";
        t.textContent = it.text;
        li.append(t);
        if (it.note) {
          const n = document.createElement("span");
          n.className = "ac-note";
          n.textContent = it.note;
          li.append(n);
        }
        return li;
      }),
    );
    ul.hidden = false;
    const q = input();
    q?.setAttribute("aria-expanded", "true");
    if (ac.at >= 0) {
      q?.setAttribute("aria-activedescendant", `ac-${ac.at}`);
      ul.children[ac.at]?.scrollIntoView({ block: "nearest" });
    } else {
      q?.removeAttribute("aria-activedescendant");
    }
  };

  // accept puts the chosen completion in place of the word at the caret.
  const accept = (i) => {
    const q = input();
    const it = ac.items[i];
    if (!q || it == null) return;
    q.value = q.value.slice(0, ac.start) + it.insert + q.value.slice(ac.end);
    const caret = ac.start + it.insert.length;
    q.setSelectionRange(caret, caret);
    closeAC();
    q.dispatchEvent(new Event("input", { bubbles: true }));
    // The list stays open with the next suggestions: after a field, an
    // operator, or a value such as keyword:assault that takes a number. After
    // a comparison the user types the number, so the list stays closed.
    if (!it.num) suggest();
  };

  // ---- Keys and clicks -------------------------------------------------

  const tiles = () => Array.from(document.querySelectorAll(".tile"));

  // move gives focus to the tile dx columns and dy rows away.
  const move = (dx, dy) => {
    const all = tiles();
    if (all.length === 0) return;
    let i = all.indexOf(document.activeElement);
    if (i < 0) {
      all[0].focus();
      return;
    }
    const top = all[0].offsetTop;
    let cols = all.findIndex((t) => t.offsetTop !== top);
    if (cols < 0) cols = all.length;
    i = Math.min(all.length - 1, Math.max(0, i + dx + dy * cols));
    all[i].focus();
    all[i].scrollIntoView({ block: "nearest" });
  };

  const typing = (el) => el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement;

  const keys = {
    ArrowLeft: () => move(-1, 0),
    ArrowRight: () => move(1, 0),
    ArrowUp: () => move(0, -1),
    ArrowDown: () => move(0, 1),
    h: () => move(-1, 0),
    l: () => move(1, 0),
    k: () => move(0, -1),
    j: () => move(0, 1),
    "+": () => setSize(current() + grow()),
    "=": () => setSize(current() + grow()),
    "-": () => setSize(current() - grow()),
  };

  // The standard keys (/, ?, r, t, Esc) are in ui.js of mklv-ui. The
  // gallery sets its own r: a random card in the open view replaces its
  // history entry, as a step through the results does.
  if (globalThis.mklvUI) {
    globalThis.mklvUI.keys.r = () => {
      opener = null;
      stepping = !zoom()?.hidden;
      $("random")?.click();
    };
  }

  // A dialog of the header opens over the page: the card view closes.
  document.addEventListener("mklv:open", () => closeZoom());

  // The search bar's keys run in the capture phase, before Datastar's
  // Enter handler, so the autocomplete list can take Enter and Tab.
  document.addEventListener(
    "keydown",
    (e) => {
      if (e.target !== input()) return;
      const stop = () => {
        e.preventDefault();
        e.stopImmediatePropagation();
      };
      // A search input clears its text on Escape. Esc here only closes the
      // list, or leaves the bar, so the query stays.
      if (e.key === "Escape") e.preventDefault();
      const open = !$("ac")?.hidden && ac.items.length > 0;
      if (open) {
        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
          stop();
          const d = e.key === "ArrowDown" ? 1 : -1;
          const n = ac.items.length;
          ac.at = ac.at < 0 ? (d > 0 ? 0 : n - 1) : (ac.at + d + n) % n;
          render();
          return;
        }
        if (e.key === "Tab" || (e.key === "Enter" && ac.at >= 0)) {
          stop();
          accept(Math.max(ac.at, 0));
          return;
        }
        if (e.key === "Enter") closeAC();
        if (e.key === "Escape") {
          stop();
          closeAC();
          return;
        }
      } else if (e.key === "Escape") {
        // Esc steps out: the list, a dialog beside the page (ui.js closes
        // it), the card view, then the bar.
        if (document.querySelector("dialog[open][data-mk-beside]")) return;
        stop();
        if (!closeZoom()) input().blur();
      } else if (e.key === "ArrowDown") {
        // ArrowDown opens a closed list.
        stop();
        suggest();
      }
    },
    true,
  );

  document.addEventListener("keydown", (e) => {
    // ui.js of mklv-ui runs first. A key that it took is done.
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "Escape") {
      if (document.querySelector("dialog[open]")) return;
      if (closeZoom()) return;
      if (typing(e.target)) e.target.blur();
      return;
    }
    if (typing(e.target)) return;
    // With a dialog open, the arrow keys scroll it, and the other shortcuts
    // wait.
    if (document.querySelector("dialog[open]")) return;
    const z = zoom();
    // In the card view the left and right arrow keys step through the
    // results.
    if (z && !z.hidden && (e.key === "ArrowLeft" || e.key === "ArrowRight")) {
      e.preventDefault();
      stepCard(e.key === "ArrowRight" ? 1 : -1);
      return;
    }
    // A shortcut of the grid closes the card view first. Other keys, such
    // as Shift or Tab, leave it open.
    const f = keys[e.key];
    if (!f) return;
    if (z && !z.hidden) closeZoom();
    e.preventDefault();
    f();
  });

  document.addEventListener("click", (e) => {
    const li = e.target.closest("#ac li");
    if (li) {
      e.preventDefault();
      accept(Number(li.dataset.i));
      input()?.focus();
      return;
    }
    const link = e.target.closest("a[data-card]");
    if (link && !(e.metaKey || e.ctrlKey || e.shiftKey)) {
      e.preventDefault();
      openCard(link.dataset.card);
      return;
    }
    const z = zoom();
    if (z && !z.hidden && z.contains(e.target)) {
      // The step buttons open the result before or after the open card.
      const step = e.target.closest(".mk-peek-step");
      if (step) {
        stepCard(step.classList.contains("mk-peek-prev") ? -1 : 1);
        return;
      }
      // "All sets" opens and closes the side-by-side view of the printings.
      const all = e.target.closest(".all-sets-toggle");
      if (all) {
        const s = $("all-sets");
        if (s) s.hidden = !s.hidden;
        all.setAttribute("aria-expanded", String(!s?.hidden));
        return;
      }
      const btn = e.target.closest(".kf-cv-print[data-print]");
      if (btn) {
        showPrinting(btn);
        return;
      }
      // A click on the backdrop or the close button closes the view. A
      // click in the card's text does not, so the user can select text.
      if (e.target === z || e.target.closest(".mk-card-close")) closeZoom();
      return;
    }
    const tile = e.target.closest(".tile");
    if (tile) opener = tile;
  });

  document.addEventListener("input", (e) => {
    if (e.target.id === "size") setSize(Number(e.target.value));
    if (e.target.id === "q") suggest();
  });

  // A focus, a click, or a caret move in the bar opens the list for the
  // word at the caret. The focus of the page load (data-mk-focus) does not:
  // the list opens after the first key or press of the reader.
  let acted = false;
  const act = () => (acted = true);
  document.addEventListener("keydown", act, true);
  document.addEventListener("pointerdown", act, true);
  document.addEventListener("focusin", (e) => {
    if (e.target.id === "q" && acted) suggest();
  });
  document.addEventListener("mouseup", (e) => {
    if (e.target.id === "q") suggest();
  });
  document.addEventListener("keyup", (e) => {
    if (e.target.id === "q" && ["ArrowLeft", "ArrowRight", "Home", "End"].includes(e.key)) {
      suggest();
    }
  });
  // A press on the list keeps the focus in the bar.
  document.addEventListener("mousedown", (e) => {
    if (e.target.closest("#ac")) e.preventDefault();
  });

  // A press outside the bar closes the list. A phone keeps the focus in
  // the bar after a tap on the page, so the focus alone does not close it.
  document.addEventListener("pointerdown", (e) => {
    if (!$("ac")?.hidden && !e.target.closest?.(".mk-qwrap")) closeAC();
  });

  document.addEventListener("focusout", (e) => {
    if (e.target.id === "q") setTimeout(closeAC, 150);
  });

  // ---- The header height ----------------------------------------------

  // The header of mklv-ui stays on the screen. ui.js keeps its height in
  // --mk-top and makes it one line on a phone after a scroll down. The card
  // view starts below it, so the user can type a new query with a card
  // open.
  const header = document.getElementById("mk-header");

  // ---- The place in the results ----------------------------------------

  // The page keeps the index of the top tile in the URL (at=N), so a reload
  // or a back navigation comes back to it. The server renders the tiles up
  // to that index. The parameter is not part of the query text.
  if ("scrollRestoration" in history) history.scrollRestoration = "manual";

  const topH = () => (header ? header.offsetHeight : 0);

  const topTile = () => {
    const y = topH();
    for (const t of document.querySelectorAll(".tile")) {
      if (t.getBoundingClientRect().bottom > y) return t;
    }
    return null;
  };

  const savePlace = () => {
    const t = topTile();
    const at = t ? Number(t.dataset.i) : 0;
    const url = new URL(location.href);
    const old = url.searchParams.get("at") || "0";
    if (String(at) === old) return;
    if (at > 0) url.searchParams.set("at", String(at));
    else url.searchParams.delete("at");
    history.replaceState(history.state, "", url);
  };

  let pending = 0;
  window.addEventListener(
    "scroll",
    () => {
      if (pending) return;
      pending = setTimeout(() => {
        pending = 0;
        savePlace();
      }, 250);
    },
    { passive: true },
  );

  // moved is true after the user scrolls. A late layout change (a web
  // font, the facets) can move the grid, so the page restores the place
  // again when the fonts and images are loaded, unless the user moved.
  let moved = false;
  for (const ev of ["wheel", "touchmove", "keydown", "mousedown"]) {
    window.addEventListener(
      ev,
      () => {
        moved = true;
      },
      { passive: true, once: true },
    );
  }

  // restorePlace scrolls the tile at=N to the top, under the header. If the
  // results have fewer tiles now, it goes to the last tile.
  const restorePlace = () => {
    const at = Number(new URLSearchParams(location.search).get("at"));
    if (!at || moved) return;
    let t = document.querySelector(`.tile[data-i="${at}"]`);
    if (!t) {
      const all = tiles();
      t = all.filter((x) => Number(x.dataset.i) <= at).pop() || all.pop();
    }
    if (t) {
      window.scrollTo(0, t.getBoundingClientRect().top + window.scrollY - topH());
    }
  };

  document.addEventListener("DOMContentLoaded", () => {
    // A page that opens with a card (/card/ID, or an old ?card=ID link)
    // gets a results entry under the card entry, so that closing the card
    // view goes to the results. The card entry keeps the card page URL.
    const z0 = zoom();
    const id0 = cardParam();
    if (id0 && z0 && !z0.hidden && !(history.state && history.state.kfcard)) {
      history.replaceState(null, "", withCard(""));
      history.pushState({ kfcard: true, depth: 1 }, "", withCard(id0));
    }
    updateSteps();
    setSize(current());
    // A new query replaces the results and the slider in them. Set the new
    // slider to the current size.
    const main = document.querySelector("main");
    if (main && "MutationObserver" in window) {
      // A morph of the results can put the server's slider attributes
      // back while the input keeps its old value, so the thumb moves. Set
      // the slider again after each change of the results.
      new MutationObserver(() => {
        if (document.getElementById("size")) setSize(current());
      }).observe(main, { childList: true, subtree: true });
      // A morph of the card view puts the server's hidden attribute back on
      // the step buttons, and a new query changes the results. Set the step
      // buttons again after each.
      new MutationObserver(updateSteps).observe(main, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ["hidden"],
      });
    }
    restorePlace();
    document.fonts?.ready.then(restorePlace);
  });
  window.addEventListener("load", restorePlace);

  // A click on an example query in the Help dialog adds the example to the
  // query in the search bar, and the dialog stays open. An example with
  // "or" goes in parentheses, so it keeps its meaning next to other terms.
  // A click with a modifier key opens the link as usual.
  document.addEventListener("click", (e) => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
      return;
    const a = e.target.closest?.('#mk-help .syntax a[href^="/?q="]');
    const q = document.getElementById("q");
    if (!a || !q) return;
    e.preventDefault();
    let add = new URL(a.href).searchParams.get("q") || "";
    if (/(^|\s)or(\s|$)/i.test(add)) add = `(${add})`;
    const next = [q.value.trim(), add].filter(Boolean).join(" ");
    if (!q.hasAttribute("data-bind:q")) {
      // A page without the live search opens the results with the dialog.
      location.href = `/?q=${encodeURIComponent(next)}&dialog=mk-help`;
      return;
    }
    q.value = next;
    q.dispatchEvent(new Event("input", { bubbles: true }));
    q.form?.requestSubmit();
  });

  // The sort button of the field table of the search examples sorts the
  // rows A to Z, and back to the order of the file. The Help dialog loads
  // the table after the page, so the handler is on the document.
  document.addEventListener("click", (e) => {
    const btn = e.target.closest?.(".syntax-sort");
    const body = btn?.closest("table")?.tBodies[0];
    if (!body) return;
    const mode = btn.dataset.mode === "alpha" ? "natural" : "alpha";
    const rows = [...body.rows].sort((a, b) =>
      mode === "alpha"
        ? a.dataset.name.localeCompare(b.dataset.name)
        : Number(a.dataset.o) - Number(b.dataset.o),
    );
    body.append(...rows);
    btn.dataset.mode = mode;
    btn.querySelector(".mk-facet-mode").dataset.mode = mode;
    btn.title =
      mode === "alpha"
        ? "Sorted A to Z. Click to sort in the default order"
        : "Sorted in the default order. Click to sort A to Z";
  });
})();

// The first visit opens the quick examples (#intro). The browser keeps the
// choice in localStorage: "seen" after the first time, or "always" after a
// click on "Show on each visit", which opens them on each visit. For a
// signed-in reader the account keeps it too (the setting gallery.intro),
// so the choice follows the reader to each browser: the page waits for the
// account settings (mklv:account) before it decides.
(() => {
  const KEY = "kfsearch.intro";
  const SETTING = "gallery.intro";
  const get = () => {
    try {
      return localStorage.getItem(KEY);
    } catch {
      return null;
    }
  };
  const set = (v) => {
    try {
      localStorage.setItem(KEY, v);
    } catch {
      // A browser without storage shows the examples on each visit.
    }
  };
  const save = (v) => {
    set(v);
    globalThis.mklvAccount?.save(SETTING, v);
  };
  const sync = () => {
    for (const b of document.querySelectorAll("[data-intro-always]")) {
      b.setAttribute("aria-pressed", String(get() === "always"));
    }
  };

  document.addEventListener("click", (e) => {
    if (!e.target.closest?.("[data-intro-always]")) return;
    save(get() === "always" ? "seen" : "always");
    sync();
  });
  // The Help dialog loads its text when it opens, with the button in it.
  document.addEventListener("mklv:open", () => setTimeout(sync, 300));

  const intro = document.getElementById("intro");
  const linked = new URLSearchParams(location.search).has("dialog");
  let decided = false;
  const decide = () => {
    if (decided) return;
    decided = true;
    const v = get();
    if (intro && !linked && (v === null || v === "always")) {
      if (v === null) save("seen");
      const show = () => globalThis.mklvUI?.open("intro");
      if (globalThis.mklvUI) show();
      else addEventListener("load", show, { once: true });
    }
    sync();
  };

  const settled = (settings) => {
    const v = settings?.[SETTING];
    // The account wins; a first sign-in gives the account the choice of
    // this browser.
    if (v) set(v);
    else if (get()) globalThis.mklvAccount?.save(SETTING, get());
    decide();
    sync();
  };
  document.addEventListener("mklv:account", (e) => settled(e.detail?.settings));
  if (globalThis.mklvAccount?.settings) settled(globalThis.mklvAccount.settings);
  // Without an answer of the account, the page decides by the browser.
  setTimeout(decide, 1500);
  sync();
})();
