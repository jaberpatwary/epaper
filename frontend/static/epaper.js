/* The Daily Star E-Paper viewer (Dhaka Edition and its supplements): the
   menu, the page fitted to the screen, the page list by supplement, the story
   beside the page (Text View, Full View, Dload Image, font-inc, Listen),
   search, date and page choice, all pages, PDF, sharing, full screen,
   keyboard and swipe, and the most popular stories. */
(function () {
  var EP = window.EP || {};
  var body = document.body;
  function $(s) { return document.querySelector(s); }
  function $$(s, root) { return Array.prototype.slice.call((root || document).querySelectorAll(s)); }
  function on(el, ev, fn) { if (el) el.addEventListener(ev, fn); }
  // A screen wider than a phone's, as the style sheet tells it (a phone's
  // innerWidth can still be 980 while the page first loads).
  var phoneMQ = window.matchMedia ? window.matchMedia('(max-width: 860px)') : null;
  function wide() { return phoneMQ ? !phoneMQ.matches : window.innerWidth > 860; }
  function toast(msg) {
    var t = $('[data-toast]');
    if (!t) return;
    t.textContent = msg;
    t.classList.add('show');
    clearTimeout(toast.t);
    toast.t = setTimeout(function () { t.classList.remove('show'); }, 2200);
  }

  // The menu (☰) slides in from the left.
  var nav = $('[data-nav]'), shade = $('[data-nav-shade]');
  function openNav(v) { nav.hidden = !v; shade.hidden = !v; }
  $$('[data-menu]').forEach(function (b) { on(b, 'click', function () { openNav(true); }); });
  on($('[data-nav-close]'), 'click', function () { openNav(false); });
  on(shade, 'click', function () { openNav(false); });

  // The reader's panel slides in from the right (their name in the tool bar).
  var acc = $('[data-acc]'), accShade = $('[data-acc-shade]'), userBtn = $('[data-user]');
  function openAcc(v) {
    if (!acc) return;
    acc.hidden = !v;
    accShade.hidden = !v;
    if (userBtn) userBtn.setAttribute('aria-expanded', v ? 'true' : 'false');
    if (v) $('[data-acc-close]').focus();
    else if (userBtn) userBtn.focus();
  }
  on(userBtn, 'click', function () { openAcc(true); });
  on($('[data-acc-close]'), 'click', function () { openAcc(false); });
  on(accShade, 'click', function () { openAcc(false); });

  // Most Popular Article: the day's stories readers opened most.
  var pop = $('[data-pop]'), popBody = $('[data-pop-body]');
  on($('[data-popular]'), 'click', function (e) {
    e.preventDefault();
    openNav(false);
    if (!pop) { window.location = '/epaper#popular'; return; } // from the FAQs
    var url = '/epaper/popular' + (EP.date ? '?date=' + EP.date : '');
    fetch(url).then(function (r) { return r.json(); }).then(function (list) {
      var box = document.createElement('div');
      box.className = 'ep-popular';
      var h = document.createElement('h2');
      h.textContent = 'Most Popular Article';
      box.appendChild(h);
      if (!list.length) {
        var p = document.createElement('p');
        p.textContent = 'No edition yet.';
        box.appendChild(p);
      }
      list.forEach(function (s, i) {
        var a = document.createElement('a');
        a.href = '#';
        if (s.Image) { var img = document.createElement('img'); img.src = s.Image; img.alt = ''; img.loading = 'lazy'; a.appendChild(img); }
        var t = document.createElement('span');
        var n = document.createElement('b'); n.textContent = (i + 1) + '. ';
        t.appendChild(n);
        t.appendChild(document.createTextNode(s.Title));
        var small = document.createElement('small'); small.textContent = s.Page;
        t.appendChild(small);
        a.appendChild(t);
        a.addEventListener('click', function (ev) {
          ev.preventDefault();
          pop.hidden = true;
          if (typeof window.EPgo === 'function') window.EPgo(s.No, s.ID, true);
        });
        box.appendChild(a);
      });
      popBody.innerHTML = '';
      popBody.appendChild(box);
      popShare(false);
      pop.hidden = false;
    }).catch(function () { toast('Could not load the list'); });
  });
  on(pop, 'click', function (e) { if (e.target === pop || e.target.closest('[data-pop-close]')) closePop(); });
  function closePop() { pop.hidden = true; stopListening(); }
  // (The pop-up's share button is a story's: hidden over anything else.)
  function popShare(v) { var b = pop && pop.querySelector('[data-share="pop"]'); if (b) b.hidden = !v; }

  // The line saying the edition asked for is not there (yet) closes.
  on($('[data-notice-close]'), 'click', function () { $('[data-notice]').hidden = true; });

  // Read aloud with the browser's own voice.
  var speaking = false;
  function stopListening() {
    if (window.speechSynthesis) window.speechSynthesis.cancel();
    speaking = false;
    var l = $('[data-listen-label]');
    if (l) l.textContent = 'Listen';
  }

  // The window scrolls as on the Star's e-paper: past 120 pixels the tool bar
  // and breaking news hold to the top (the small nameplate in place of Home)
  // and the button back to the top shows; it goes up in 0.8 seconds.
  var totop = $('[data-totop]');
  function onScroll() {
    var y = window.pageYOffset || document.documentElement.scrollTop;
    body.classList.toggle('ep-sticky', y >= 120);
    if (totop) totop.hidden = y <= 120;
  }
  window.addEventListener('scroll', onScroll, { passive: true });
  onScroll();
  function scrollToY(to, ms) {
    var from = window.pageYOffset, t0 = null;
    if (!ms || Math.abs(to - from) < 2) { window.scrollTo(0, to); return; }
    function step(t) {
      if (t0 === null) t0 = t;
      var p = Math.min(1, (t - t0) / ms);
      window.scrollTo(0, from + (to - from) * (0.5 - Math.cos(p * Math.PI) / 2)); // jQuery's "swing"
      if (p < 1) requestAnimationFrame(step);
    }
    requestAnimationFrame(step);
  }
  on(totop, 'click', function () { scrollToY(0, 800); });

  var stage = document.querySelector('[data-stage]');
  if (!stage) return;
  var pages = Array.prototype.slice.call(stage.querySelectorAll('.np-page'));
  var state = { page: Math.max(1, Math.min(pages.length, EP.page || 1)), view: EP.view === 1 ? 1 : 2, story: null, fs: 16, all: false };

  // The pages as set are kept in this browser (IndexedDB), named by the
  // edition's own markup (read here, before anything changes it) and the
  // version of the way they are set (the script tag's data-layout, else the
  // script's own): the same edition opened again is shown as set before, at
  // once; a changed edition (or setting) is set again.
  var layoutV = (function () {
    var js = document.querySelector('script[src*="epaper.js"]');
    return js ? (js.getAttribute('data-layout') || (js.src.split('v=')[1] || '')) : '';
  })();
  var laidKey = (function () {
    var h1 = 0x811c9dc5, h2 = 5381;
    pages.forEach(function (p) {
      var s = p.outerHTML;
      for (var i = 0; i < s.length; i++) {
        var c = s.charCodeAt(i);
        h1 = Math.imul(h1 ^ c, 16777619);
        h2 = (Math.imul(h2, 33) + c) | 0;
      }
    });
    return (EP.date || '') + ':' + (h1 >>> 0).toString(36) + (h2 >>> 0).toString(36) + ':' + layoutV + ':' + pages.length;
  })();
  EP.laidKey = laidKey;
  var laid = {
    open: function () {
      return new Promise(function (ok) {
        try {
          var r = indexedDB.open('epaper-laid', 1);
          r.onupgradeneeded = function () { r.result.createObjectStore('pages'); };
          r.onsuccess = function () { ok(r.result); };
          r.onerror = r.onblocked = function () { ok(null); };
        } catch (e) { ok(null); }
      });
    },
    get: function () {
      return laid.open().then(function (db) {
        if (!db) return null;
        return new Promise(function (ok) {
          try {
            var q = db.transaction('pages', 'readonly').objectStore('pages').get(laidKey);
            q.onsuccess = function () { ok(q.result || null); };
            q.onerror = function () { ok(null); };
          } catch (e) { ok(null); }
        });
      });
    },
    // Kept: this edition and the three latest others.
    put: function (value) {
      laid.open().then(function (db) {
        if (!db) return;
        try {
          var st = db.transaction('pages', 'readwrite').objectStore('pages');
          var keys = st.getAllKeys();
          keys.onsuccess = function () {
            keys.result.filter(function (k) { return k !== laidKey; }).sort().reverse().slice(3).forEach(function (k) { st.delete(k); });
            st.put(value, laidKey);
          };
        } catch (e) {}
      });
    }
  };
  // A page's size in the paper's units: 1008 x 1548 broadsheet, 792 x 1008 tabloid.
  function dims(p) { return { w: +p.dataset.w || 1008, h: +p.dataset.h || 1548 }; }

  // Each page sits in a box of its scaled size, so the stage lays it out.
  pages.forEach(function (p) {
    var box = document.createElement('div');
    box.className = 'ep-scale';
    p.parentNode.insertBefore(box, p);
    box.appendChild(p);
  });

  /* Setting the text as the paper does. Every box is where the Star's own
     page plan puts it; here its headline is sized to its width, its text runs
     down its columns (the paper's 145-unit columns, 14 apart) around its
     pictures, line on line, and the rest of a story that goes on ("SEE PAGE
     2 COL 4") is set in its box on the later page ("FROM PAGE 1"). */
  var LH = 9.8, GUT = 14;
  var jumps = {};
  var setting = false, setNote = null; // the pages are being set (setPages)
  function textItems(src) {
    var out = [];
    if (!src) return out;
    $$('.np-bitem', src).forEach(function (b) { out.push(b.cloneNode(true)); });
    if (out.length) return out;
    $$('p, h2, h3, h4, li', src).forEach(function (n) {
      if (n.parentNode !== src && n.parentNode.closest('p, li')) return;
      var t = n.textContent.replace(/\s+/g, ' ').trim();
      if (!t) return;
      var p = document.createElement('p');
      p.textContent = t;
      // (An older story's headline in the IN BRIEF column: its date under it.)
      var dated = /^H[234]$/.test(n.tagName) && n.querySelector('.np-dated');
      if (dated) {
        p.textContent = n.textContent.replace(dated.textContent, ' ').replace(/\s+/g, ' ').trim();
        var sp = document.createElement('span');
        sp.className = 'np-dated';
        sp.textContent = dated.textContent.trim();
        p.appendChild(sp);
      }
      if (/^H[234]$/.test(n.tagName)) p.className = 'np-sub';
      else if (EP.ds && n.tagName === 'P' && n.children.length === 1 && /^(B|STRONG)$/.test(n.children[0].tagName) &&
        n.children[0].textContent.replace(/\s+/g, ' ').trim() === t) {
        p.className = t.length <= 100 ? 'np-sub' : 'np-bold'; // a paragraph all in bold: the site's subhead
      }
      if (n.dataset && n.dataset.story) p.dataset.story = n.dataset.story; // a brief's headline opens its story
      if (!p.className || p.className === 'np-bold') p.textContent = hyph(t);
      out.push(p);
    });
    if (!out.length) {
      var t = src.textContent.replace(/\s+/g, ' ').trim();
      if (t) { var p = document.createElement('p'); p.textContent = hyph(t); out.push(p); }
    }
    return out;
  }
  // The Daily Star edition's text with soft hyphens in its long words
  // (hyphen.js): justified in a narrow column, a browser that has no English
  // hyphenation of its own (headless Chrome, which sets the kept pages and
  // the PDF) else leaves wide gaps between the words. (Headlines are not.)
  var hyphed = new Map();
  function hyph(t) {
    if (!EP.ds || !window.epHyphenate) return t;
    var h = hyphed.get(t);
    if (h === undefined) { h = window.epHyphenate(t); hyphed.set(t, h); } // (a box is set again many times)
    return h;
  }
  // A box with less of its room empty than this is let be: the Daily Star
  // edition's a fiftieth (the end of a story's last column a few lines
  // short: its photo or type a little larger fills it), others' a
  // twenty-fifth.
  function fillMin() { return EP.ds ? 0.02 : 0.04; }
  function rectOf(el) { return { x: el.offsetLeft, y: el.offsetTop, w: el.offsetWidth, h: el.offsetHeight }; }
  // The free stretches of a column, top to bottom, round what stands in it.
  function spans(col, H, obst) {
    var out = [[0, H]];
    obst.forEach(function (o) {
      if (o.x >= col.x + col.w - 1 || o.x + o.w <= col.x + 1) return;
      var next = [];
      out.forEach(function (s) {
        var a = o.y, b = o.y + o.h;
        if (b <= s[0] || a >= s[1]) { next.push(s); return; }
        if (a > s[0]) next.push([s[0], a]);
        if (b < s[1]) next.push([b, s[1]]);
      });
      out = next;
    });
    return out;
  }
  function segments(W, H, cols, obst, lh) {
    lh = lh || LH;
    var cw = (W - GUT * (cols - 1)) / cols, segs = [];
    for (var c = 0; c < cols; c++) {
      var col = { x: c * (cw + GUT), w: cw };
      spans(col, H, obst).forEach(function (s) {
        var h = Math.floor((s[1] - s[0]) / lh) * lh;
        if (h >= lh * 2 - 0.1) segs.push({ x: col.x, y: s[0], w: cw, h: h });
      });
    }
    return segs;
  }
  // A paragraph that does not fit is cut at the last word that does; the
  // rest starts the next column. Where the column ends is read off the
  // paragraph as it stands, then checked (the words up to there fit, one
  // more does not); should that not hold, it is found by halves. (Each
  // check sets the column again: reading it off first saves most of them.)
  function splitP(p, col, h) {
    var words = p.textContent.split(' '), lim = h + 0.5;
    var fit = function (m) { p.textContent = words.slice(0, m).join(' '); return col.scrollHeight <= lim; };
    var lo = -1, e = wordsIn(p, col, h, words);
    if (e >= 0 && e < words.length && (e === 0 ? !fit(1) : fit(e) && !fit(e + 1))) lo = e;
    if (lo < 0) {
      lo = 0;
      var hi = words.length;
      while (lo < hi) {
        var mid = Math.ceil((lo + hi) / 2);
        if (fit(mid)) lo = mid; else hi = mid - 1;
      }
    }
    if (lo === 0) { p.textContent = words.join(' '); return null; }
    p.textContent = words.slice(0, lo).join(' ');
    p.classList.add('np-split');
    var rest = document.createElement('p');
    rest.className = 'np-cont' + (p.classList.contains('np-sub') ? ' np-sub' : '');
    rest.textContent = words.slice(lo).join(' ');
    for (var k in p.dataset) rest.dataset[k] = p.dataset[k]; // whose text it is
    return rest;
  }
  // How many of a paragraph's first words stand within its column's height
  // (h), read off the paragraph as it is set now; -1 when it cannot tell.
  // (A word cut by a hyphen ends on the next line: it does not stand within.)
  function wordsIn(p, col, h, words) {
    var t = p.firstChild;
    if (!t || t.nodeType !== 3 || p.childNodes.length !== 1 || t.data !== words.join(' ')) return -1;
    var cr = col.getBoundingClientRect();
    if (!(cr.height > 0) || !(h > 0)) return -1;
    var foot = cr.top + (h + 0.5) * (cr.height / h); // (the page may be shown scaled)
    var ends = [], at = 0;
    for (var i = 0; i < words.length; i++) {
      if (!words[i]) return -1;
      at += words[i].length;
      ends.push(at);
      at += 1;
    }
    var r = document.createRange();
    var within = function (m) { // the m-th word ends within the column
      r.setStart(t, ends[m - 1] - words[m - 1].length);
      r.setEnd(t, ends[m - 1]);
      var rs = r.getClientRects(), b = -Infinity;
      for (var j = 0; j < rs.length; j++) b = Math.max(b, rs[j].bottom);
      return rs.length > 0 && b <= foot;
    };
    var lo = 0, hi = words.length;
    while (lo < hi) {
      var mid = Math.ceil((lo + hi) / 2);
      if (within(mid)) lo = mid; else hi = mid - 1;
    }
    return lo;
  }
  // The first of list's nodes from i on that a column has no room for, as
  // putting them in one by one would find it (the column then holds those
  // before it, and it); list.length when it holds them all. They go in
  // about a column's worth at a time, and where the column runs over is
  // read off where they stand, then checked: the nodes up to the one before
  // fit, with it they do not. (Each check sets the column again.)
  function overflowAt(col, list, i, g) {
    var lim = g.h + 0.5, k = i;
    var cap = Math.max(200, g.w / (LH * 0.42) * (g.h / LH) * 1.2); // about the characters a column holds, and some
    for (;;) {
      var first = k, chars = 0, frag = document.createDocumentFragment();
      while (k < list.length && (k === first || chars < cap)) {
        var n = list[k++];
        chars += n.tagName === 'FIGURE' ? cap / 4 : n.textContent.length + 40;
        frag.appendChild(n);
      }
      col.appendChild(frag);
      if (col.scrollHeight > lim) break;
      if (k >= list.length) return list.length;
    }
    // It runs over at one of list[first..k-1]: the first set past its foot.
    var c = k - 1;
    for (var j = first; j < k; j++) {
      if (list[j].offsetTop + list[j].offsetHeight > lim) { c = j; break; }
    }
    for (var m = k - 1; m > c; m--) col.removeChild(list[m]);
    var over = null; // (null: not measured yet)
    for (;;) {
      if (over === null) over = col.scrollHeight > lim;
      if (!over) {
        if (c + 1 >= list.length) return list.length;
        col.appendChild(list[++c]);
        over = null;
        continue;
      }
      if (c === i) return c;
      col.removeChild(list[c]);
      if (col.scrollHeight <= lim) { col.appendChild(list[c]); return c; }
      c--;
      over = true; // (list[i..c] runs over: just measured)
    }
  }
  function pour(box, list, segs) {
    var i = 0, last = null;
    for (var s = 0; s < segs.length && i < list.length; s++) {
      var g = segs[s], col = document.createElement('div');
      col.className = 'np-col' + (EP.ds && g.w < 112 ? ' np-narrow' : ''); // (too narrow to justify: wide gaps between its words)
      col.style.cssText = 'left:' + g.x + 'px;top:' + g.y + 'px;width:' + g.w + 'px;height:' + g.h + 'px';
      box.appendChild(col);
      last = col;
      i = overflowAt(col, list, i, g);
      if (i >= list.length) break;
      var n = list[i];
      if (n.tagName === 'P' && !n.classList.contains('np-sub')) {
        var rest = splitP(n, col, g.h);
        if (rest) list[i] = rest; else col.removeChild(n);
      } else if (col.children.length > 1 || ((n.classList.contains('np-stackhead') || n.tagName === 'FIGURE') && g.y + g.h < box.offsetHeight - LH * 2)) {
        // It starts the next stretch: so does a headline or photo too big
        // for a stretch that ends on a picture, not to run over it.
        col.removeChild(n);
      } else {
        i++; // a brief longer than a whole column keeps what fits
      }
      // A headline is not left at the foot of a stretch: it goes on with
      // its story's first lines.
      var foot = col.lastElementChild;
      if (foot && col.children.length > 1 && i > 0 && list[i - 1] === foot && (foot.classList.contains('np-stackhead') || foot.classList.contains('np-sub'))) {
        col.removeChild(foot);
        i--;
      }
    }
    return { rest: list.slice(i), last: last };
  }
  // A story cut short ends on a whole sentence.
  function endOnSentence(col) {
    var p = col && col.lastElementChild;
    if (!p || p.tagName !== 'P' || !p.classList.contains('np-split')) return;
    var t = p.textContent, at = Math.max(t.lastIndexOf('. '), t.lastIndexOf('." '), t.lastIndexOf('.” '));
    if (at > 0) { p.textContent = t.slice(0, t.indexOf(' ', at + 1) > 0 ? t.indexOf(' ', at + 1) : at + 1); p.classList.remove('np-split'); }
  }
  // The headline takes its size from the box's width, then steps down until
  // it sits in three lines (four in a single column).
  // The headline takes its size from the box's width (the front page's lead
  // biggest), then steps down until it sits in three lines (four in a single
  // column) and, with its deck, clears any picture below it.
  function fitHead(box, head, cols, maxH) {
    var h3 = head.querySelector('h3'), deck = head.querySelector('.np-deck');
    if (!h3) return;
    var c = Math.min(cols, 6) - 1, jump = box.classList.contains('np-k-jump');
    var size = jump ? 17 : !box.classList.contains('np-lead') ? [20, 25, 29, 32, 36, 38][c]
      : box.closest('.np-front') ? [30, 38, 44, 48, 52, 56][c] : [24, 30, 34, 38, 42, 44][c];
    var maxLines = cols === 1 ? 4 : 3;
    if (box.dataset.hs) { size = +box.dataset.hs; maxLines += 2; } // set bigger by fillBox
    box.style.setProperty('--hs', size + 'px');
    for (var k = 0; k < 40 && size > 13; k++) {
      var lines = Math.round(h3.offsetHeight / (size * 1.02));
      if (lines <= maxLines && head.offsetHeight <= maxH) break;
      if (deck && deck.style.display !== 'none' && lines <= maxLines) { deck.style.display = 'none'; continue; }
      size -= 1;
      box.style.setProperty('--hs', size + 'px');
    }
  }
  function placeHead(box, head, W, H, pics) {
    var y = 0, left = 0, right = W;
    pics.forEach(function (p) { if (p.y < 4 && p.w > W * 0.6) y = Math.max(y, p.y + p.h + 6); });
    pics.forEach(function (p) {
      if (p.w > W * 0.6 || p.y > y + 40 || p.y + p.h <= y) return;
      if (box.dataset.headTop && p.y >= 4) return; // (its photo set under it: headOverPic)
      if (p.x + p.w / 2 < W / 2) left = Math.max(left, p.x + p.w + GUT); else right = Math.min(right, p.x - GUT);
    });
    if (right - left < W * 0.4) {
      // Too narrow beside the picture: under it, across the box; but not
      // where that leaves the story no room (it stays beside the picture,
      // in a column at least).
      var below = y;
      pics.forEach(function (p) { if (p.y <= y + 40) below = Math.max(below, p.y + p.h + 6); });
      if (H - below >= LH * 6 + 70 || right - left < 140) { y = below; left = 0; right = W; }
    }
    // The head ends above the first picture under it.
    var maxH = H - y - LH * 3;
    pics.forEach(function (p) {
      if (p.y > y && p.x < right && p.x + p.w > left) maxH = Math.min(maxH, p.y - y - 8);
    });
    head.style.cssText = 'left:' + left + 'px;top:' + y + 'px;width:' + (right - left) + 'px';
    fitHead(box, head, Math.max(1, Math.floor((right - left + 10) / 150)), Math.max(maxH, 30));
    return { x: left, y: 0, w: right - left, h: y + head.offsetHeight + 7 };
  }
  // The Daily Star edition: a box's one photo takes whole columns of its
  // text, as the paper sets one (the Star's plan draws it on the page's
  // columns, the box's text has its own): one that runs a little into a
  // column gives it up, one that takes most of a column takes all of it, so
  // no strip beside it too narrow for a line of text is left blank.
  function snapPic(box, W, cols) {
    var figs = $$(':scope > .np-pic', box);
    if (figs.length !== 1 || cols < 1) return;
    var f = figs[0], cw = (W - GUT * (cols - 1)) / cols, step = cw + GUT;
    var l = f.offsetLeft, r = l + f.offsetWidth;
    if (r - l < 30 || f.style.visibility === 'hidden') return;
    var c = Math.max(0, Math.min(cols - 1, Math.floor(l / step))), off = l - c * step;
    var nl = off <= 1 ? c * step : off >= cw || off >= cw / 2 ? (c + 1) * step : c * step;
    c = Math.max(0, Math.min(cols - 1, Math.floor((r - 0.5) / step)));
    off = r - c * step;
    var nr = off >= cw - 1 || off > cw / 2 ? c * step + cw : c * step - GUT;
    if (nr - nl < cw - 1) { // (less than a column: the column it is most in)
      c = Math.max(0, Math.min(cols - 1, Math.floor((l + r) / 2 / step)));
      nl = c * step;
      nr = nl + cw;
    }
    nl = Math.max(0, Math.round(nl));
    nr = Math.min(W, Math.round(nr));
    if (Math.abs(nl - l) < 2 && Math.abs(nr - r) < 2) return;
    f.style.left = nl + 'px';
    f.style.width = (nr - nl) + 'px';
  }
  // A photo at a box's top, with a column of text beside it but too wide
  // for the headline to sit there: the headline goes across the top, the
  // photo under it, its text beside it and on below (the column beside a
  // photo is not left blank above a headline set under the photo).
  function headOverPic(box, W, H, cols) {
    var hd = box.querySelector(':scope > .np-head'), figs = $$(':scope > .np-pic', box);
    if (!hd || figs.length !== 1 || box.dataset.headTop) return;
    var f = figs[0], p = rectOf(f), cw = (W - GUT * (cols - 1)) / cols, side = W - p.w;
    if (p.y >= 4 || side < cw - 1 || (p.w <= W * 0.6 && side - GUT >= W * 0.4)) return;
    // (Not where a smaller box is set over the top of this one.)
    var me = rectOf(box), over = false;
    $$('.np-box', box.parentNode).forEach(function (o) {
      if (o === box || o.classList.contains('np-empty')) return;
      var r = rectOf(o);
      if (r.w * r.h < me.w * me.h && r.x < me.x + me.w && r.x + r.w > me.x && r.y < me.y + Math.min(me.h, p.h + 160) && r.y + r.h > me.y) over = true;
    });
    if (over) return;
    hd.style.cssText = 'left:0;top:0;width:' + W + 'px';
    fitHead(box, hd, Math.max(1, Math.floor((W + 10) / 150)), Math.round(H * 0.3));
    var hh = Math.ceil(hd.offsetHeight) + 8, ph = Math.min(p.h, H - hh - LH * 6);
    if (ph < 60) return;
    box.dataset.headTop = '1';
    f.style.top = hh + 'px';
    f.style.height = ph + 'px';
  }
  // The Daily Star edition: a pull quote's box (the Star's plan's) takes the
  // height its quote needs, in the middle of the room the plan gave it, when
  // a story's box lies under all of it: the story's text runs above and
  // below it, no blank round the quote.
  function fitQuote(box) {
    var q = box.querySelector('.np-quote');
    if (!q || box.dataset.fitted) return;
    box.dataset.fitted = '1';
    var r = rectOf(box), H = r.h;
    var under = $$('.np-box.np-k-story', box.parentNode).filter(function (o) {
      var s = rectOf(o);
      return o !== box && s.w * s.h > r.w * r.h && s.x <= r.x + 1 && s.x + s.w >= r.x + r.w - 1 && s.y <= r.y + 1 && s.y + s.h >= r.y + r.h - 1;
    });
    if (!under.length) return;
    // It takes whole columns of the story's text: those it lies over most
    // of, else the one it lies most in (the Star's plan sets it on the
    // page's columns: across two of the story's it would leave each only
    // a strip).
    var s = rectOf(under[0]), cols = +under[0].dataset.cols || 1;
    if (cols > 1) {
      var cw = (s.w - GUT * (cols - 1)) / cols, first = -1, last = -1, best = -1, most = 0;
      for (var c = 0; c < cols; c++) {
        var x0 = s.x + c * (cw + GUT), ov = Math.min(r.x + r.w, x0 + cw) - Math.max(r.x, x0);
        if (ov > cw / 2) { if (first < 0) first = c; last = c; }
        if (ov > most) { most = ov; best = c; }
      }
      if (first < 0) first = last = best;
      if (first >= 0) {
        r.x = Math.round(s.x + first * (cw + GUT));
        r.w = Math.round((last - first + 1) * cw + (last - first) * GUT);
        box.style.left = r.x + 'px';
        box.style.width = r.w + 'px';
      }
    }
    q.style.position = 'static';
    var need = Math.ceil(q.offsetHeight) + 6;
    q.style.position = '';
    if (need < 30 || need > H - LH * 4) return; // (no room above and below it for two lines: kept)
    box.style.top = (r.y + Math.round((H - need) / 2)) + 'px';
    box.style.height = need + 'px';
  }
  function layBox(box) {
    if (box.dataset.laid) return;
    box.dataset.laid = '1';
    var W = box.offsetWidth, H = box.offsetHeight, cols = +box.dataset.cols || 1;
    if (EP.ds && box.classList.contains('np-k-story')) {
      // A photo set a little below the box's top starts at its top: no strip
      // of text above it, no headline set over it.
      $$(':scope > .np-pic', box).forEach(function (f) {
        var t = f.offsetTop;
        if (t > 0 && t <= 40) { f.style.top = '0px'; f.style.height = (f.offsetHeight + t) + 'px'; }
      });
      snapPic(box, W, cols);
      headOverPic(box, W, H, cols);
    }
    var pics = $$(':scope > .np-pic', box).map(rectOf);
    var obst = pics.map(function (p) { return { x: p.x - 2, y: p.y - 2, w: p.w + 4, h: p.h + 8 }; });
    // A smaller box set over this one (a quote, a fact box, a photo): the
    // text runs round it, and the headline is set clear of it.
    var me = rectOf(box), insets = [], insetBox = [];
    $$('.np-box', box.parentNode).forEach(function (o) {
      if (o === box || o.classList.contains('np-empty')) return;
      var r = rectOf(o);
      if (r.w * r.h >= me.w * me.h) return;
      var x1 = Math.max(r.x, me.x), y1 = Math.max(r.y, me.y), x2 = Math.min(r.x + r.w, me.x + me.w), y2 = Math.min(r.y + r.h, me.y + me.h);
      if (x2 - x1 > 4 && y2 - y1 > 4) { insets.push({ x: x1 - me.x - 8, y: y1 - me.y - 6, w: x2 - x1 + 16, h: y2 - y1 + 12 }); insetBox.push(o); }
    });
    obst = obst.concat(insets);
    if (EP.ds && insets.length) {
      // A photo of its own that a smaller box set over it hides (nearly all
      // of it under the other) is not shown, its credit with it: no stray
      // line of it, and no room kept for it: the text runs round the box
      // over it only (none left blank under that box where the photo was).
      $$(':scope > .np-pic', box).forEach(function (f, i) {
        var p = pics[i], hid = 0;
        insets.forEach(function (o) {
          hid += Math.max(0, Math.min(p.x + p.w, o.x + o.w) - Math.max(p.x, o.x)) * Math.max(0, Math.min(p.y + p.h, o.y + o.h) - Math.max(p.y, o.y));
        });
        var gone = p.w * p.h > 0 && hid >= p.w * p.h * 0.85;
        f.style.visibility = gone ? 'hidden' : '';
        if (gone) pics[i] = obst[i] = { x: 0, y: 0, w: 0, h: 0 };
      });
    }
    if (box.classList.contains('np-k-photo')) {
      // The photos take the whole box above their caption, so a box grown
      // over the paper's advertisements is not left with empty room.
      var right = 0, bottom = 0;
      pics.forEach(function (p) { right = Math.max(right, p.x + p.w); bottom = Math.max(bottom, p.y + p.h); });
      var cap = box.querySelector('.np-caption'), cr = box.querySelector('.np-credit');
      var room = H - cap.offsetHeight - cr.offsetHeight - 8;
      // (Not when smaller boxes are set over this one: they keep their place.)
      if (right > 0 && bottom > 0 && room > 40 && obst.length === pics.length) {
        var one = pics.length === 1, sx = one ? 1 : W / right, sy = one ? 1 : room / bottom;
        $$(':scope > .np-pic', box).forEach(function (el, i) {
          var p = one ? { x: 0, y: 0, w: W, h: room } : { x: pics[i].x * sx, y: pics[i].y * sy, w: pics[i].w * sx, h: pics[i].h * sy };
          el.style.left = p.x + 'px'; el.style.width = p.w + 'px';
          el.style.top = p.y + 'px'; el.style.height = p.h + 'px';
        });
        bottom = room;
      }
      cap.style.top = (bottom + 4) + 'px';
      cr.style.top = (bottom + 4 + cap.offsetHeight) + 'px';
      return;
    }
    if (box.classList.contains('np-k-quote')) {
      var q = box.querySelector('.np-quote'), size = 18;
      while (size > 9 && q.scrollHeight > H) { size -= 1; q.style.fontSize = size + 'px'; }
      return;
    }
    var head = box.querySelector(':scope > .np-head, :scope > .np-brief-head');
    if (head) {
      var hr = head.classList.contains('np-head') ? placeHead(box, head, W, H, pics.concat(insets)) : { x: 0, y: 0, w: W, h: head.offsetHeight + 4 };
      obst.push(hr);
      if (EP.ds && head.classList.contains('np-head')) {
        // A quote's box over the headline or just under it (the photo
        // above grown, the headline set lower than the plan had it): the
        // quote goes down into the story's text, three lines under the
        // headline.
        insetBox.forEach(function (o, k) {
          var r = insets[k], oh = o.offsetHeight, top = Math.ceil(hr.y + hr.h + LH * (+box.dataset.ts || 1) * 3 + 7);
          if (o.classList.contains('np-k-photo')) {
            // A photo's box set a line or two under the headline: it moves
            // up to the headline (no strip of text over it), a photo of the
            // story's own it hides with it.
            var want = Math.ceil(hr.y + hr.h + 6), d = r.y + 6 - want;
            if (d <= 2 || d > LH * (+box.dataset.ts || 1) * 4 + 8 || r.x >= hr.x + hr.w || r.x + r.w <= hr.x) return;
            if (o.offsetTop < me.y || o.offsetTop + oh > me.y + H) return; // (wholly in this box)
            o.style.top = (o.offsetTop - d) + 'px';
            r.y -= d;
            $$(':scope > .np-pic', box).forEach(function (f) {
              if (f.style.visibility === 'hidden') f.style.top = (f.offsetTop - d) + 'px';
            });
            return;
          }
          if (!o.classList.contains('np-k-quote') || r.y >= top - 6.5 || r.y + r.h <= hr.y || r.x >= hr.x + hr.w || r.x + r.w <= hr.x) return;
          if (top + oh > H - LH * 3) return;
          o.style.top = (me.y + top) + 'px';
          r.y = top - 6;
          r.h = oh + 12;
        });
      }
      if (EP.ds && head.classList.contains('np-head') && hr.w < W - 4) {
        // A headline set beside a photo: the photo runs down to the foot of
        // the box, and the story's text under the headline (no strip of its
        // text under the photo, read before the headline).
        $$(':scope > .np-pic', box).forEach(function (f, i) {
          var p = pics[i];
          if (!p || p.y > 40 || H - (p.y + p.h) > H * 0.3 || p.y + p.h >= H) return;
          if (p.x + p.w <= hr.x + 1 || p.x >= hr.x + hr.w - 1) {
            p.h = H - p.y;
            f.style.height = p.h + 'px';
            obst[i] = { x: p.x - 2, y: p.y - 2, w: p.w + 4, h: p.h + 8 };
          }
        });
      }
      if (EP.ds && head.classList.contains('np-head')) {
        // A photo set a line or two under the headline: it moves up to the
        // headline, its foot where it was (no strip of text over it, read
        // before the photo and the rest under it, nor one left blank).
        var lh0 = LH * (+box.dataset.ts || 1);
        $$(':scope > .np-pic', box).forEach(function (f, i) {
          var p = pics[i];
          if (!p || f.style.visibility === 'hidden' || p.x >= hr.x + hr.w || p.x + p.w <= hr.x) return;
          var gap = p.y - (hr.y + hr.h);
          if (gap <= 2 || gap > lh0 * 4 + 8) return;
          p.h += gap - 2;
          p.y -= gap - 2;
          f.style.top = p.y + 'px';
          f.style.height = p.h + 'px';
          obst[i] = { x: p.x - 2, y: p.y - 2, w: p.w + 4, h: p.h + 8 };
        });
      }
    }
    // The text to set (made afresh for each setting: setting it cuts its
    // paragraphs where the columns end).
    var items = function () {
      var list = box.classList.contains('np-k-jump') ? (jumps[box.dataset.jump] || []).map(function (n) { return n.cloneNode(true); }) : textItems(box.querySelector('.np-src'));
      if (!list.length) return list;
      // The IN BRIEF column's text is marked brief by brief: should it go
      // on, the continuation pages head the rest with its brief's headline
      // (not "In brief"), and it opens that brief's story.
      // (An older story's brief, dated, that it has no room for whole is
      // taken out: printed whole or not at all.)
      if (box.classList.contains('np-k-brief') && !box.classList.contains('np-k-jump')) {
        var bid = '', btitle = '', older = {}, dropped = box.dataset.dropped ? box.dataset.dropped.split(',') : [];
        list = list.filter(function (n) {
          if (n.classList.contains('np-sub') && n.dataset.story) {
            bid = n.dataset.story;
            btitle = (n.firstChild && n.firstChild.nodeType === 3 ? n.firstChild.data : n.textContent).trim();
            if (n.querySelector('.np-dated')) older[bid] = true;
          } else if (bid) { n.dataset.of = bid; n.dataset.ofTitle = btitle; }
          return !bid || dropped.indexOf(bid) < 0;
        });
        box._olderBriefs = older;
        if (!list.length) return list;
      }
      // Its pull quotes (fillBox): spread through its own text.
      if (box._pull && !box.classList.contains('np-k-jump')) {
        var n0 = list.length;
        box._pull.forEach(function (q, k) {
          var d = document.createElement('div');
          d.className = 'np-pull' + (q.tight ? ' np-tight' : '');
          d.textContent = q.text;
          list.splice(Math.min(n0, Math.max(1, Math.round(n0 * q.at))) + k, 0, d);
        });
      }
      // Stories set under this one (fillBox): each under its own headline.
      // In the IN BRIEF column each is a brief: its headline and first lines.
      // Elsewhere a story set under another has its headline, its photo (the
      // column's width) and its text.
      var brief = box.classList.contains('np-k-brief');
      (box._stack || []).forEach(function (t) {
        var h = t.content.querySelector('.np-stackhead'), text = textItems(t.content.querySelector('.np-src'));
        if (brief) {
          var item = document.createElement('div');
          item.className = 'np-bitem';
          item.dataset.story = t.dataset.story;
          var h4 = document.createElement('h4');
          h4.textContent = h ? h.textContent.trim() : '';
          var p = document.createElement('p');
          var first = text.length ? text[0].textContent : '';
          p.textContent = first.length > 320 ? first.slice(0, first.lastIndexOf(' ', 320)) + ' …' : first;
          item.appendChild(h4);
          item.appendChild(p);
          list.push(item);
          return;
        }
        if (h) list.push(h.cloneNode(true));
        if (t.dataset.img) {
          var fig = document.createElement('figure');
          fig.className = 'np-stackfig';
          var img = document.createElement('img');
          img.alt = '';
          img.loading = 'lazy'; // fetched when its page is shown
          img.src = t.dataset.img;
          if (t.dataset.full) img.dataset.full = t.dataset.full; // the site's own, for InDesign
          img.onerror = function () { fig.remove(); };
          fig.appendChild(img);
          list.push(fig);
        }
        // Its text is marked as its own: should it go on, the continuation
        // pages head its rest with its headline.
        var hh = h && h.querySelector('h4');
        text.forEach(function (n) { n.dataset.of = t.dataset.story; n.dataset.ofTitle = hh ? hh.textContent : ''; });
        list = list.concat(text);
      });
      if (!box.classList.contains('np-k-jump') && list[0].tagName === 'P') list[0].classList.add('np-first');
      return list;
    };
    var list = items();
    if (!list.length) return;
    var lh = LH * (+box.dataset.ts || 1);
    var segs = segments(W, H, cols, obst, lh);
    var see = box.querySelector('.np-see');
    var r = pour(box, list, segs);
    // The IN BRIEF column has no room for an older story's brief whole: it
    // is taken out, and the column set again.
    if (EP.ds && r.rest.length && box._olderBriefs && box.classList.contains('np-k-brief')) {
      var drop = [];
      r.rest.forEach(function (n) {
        var id = n.dataset.of || n.dataset.story;
        if (id && box._olderBriefs[id] && drop.indexOf(id) < 0) drop.push(id);
      });
      if (drop.length) {
        box.dataset.dropped = (box.dataset.dropped ? box.dataset.dropped.split(',') : []).concat(drop).join(',');
        relay(box);
        return;
      }
    }
    if (see && r.rest.length && segs.length) {
      // It goes on: set again, a line kept at the foot for "SEE PAGE".
      $$(':scope > .np-col', box).forEach(function (c) { c.remove(); });
      segs[segs.length - 1].h -= lh;
      r = pour(box, items(), segs);
    }
    // How much of the room for text the text takes, for fillBox.
    var room = 0, used = 0;
    segs.forEach(function (g) { room += g.w * g.h; });
    $$(':scope > .np-col', box).forEach(function (c) {
      var last = c.lastElementChild;
      used += c.offsetWidth * Math.min(c.offsetHeight, last ? last.offsetTop + last.offsetHeight : 0);
    });
    box._fill = { rest: r.rest.length, room: room, used: used };
    if (see) {
      // Shown only while the story goes on (the box is set again as spares
      // and larger type are tried; the rest kept is the last setting's).
      if (r.rest.length && r.last) {
        var g = segs[segs.length - 1];
        see.hidden = false;
        see.style.cssText = 'left:' + g.x + 'px;top:' + (g.y + g.h) + 'px;width:' + g.w + 'px';
        jumps[box.dataset.jump] = r.rest;
      } else if (r.rest.length && EP.ds) {
        // No room at all for its text here (its photo and headline take the
        // box): all of it goes on, "SEE PAGE" under the headline.
        var hd = box.querySelector(':scope > .np-head, :scope > .np-brief-head');
        var at = hd ? Math.min(H - lh, hd.offsetTop + hd.offsetHeight + 2) : H - lh;
        see.hidden = false;
        see.style.cssText = 'left:' + (hd ? hd.offsetLeft : 0) + 'px;top:' + at + 'px;width:' + (hd ? hd.offsetWidth : W) + 'px';
        jumps[box.dataset.jump] = r.rest;
      } else {
        see.hidden = true;
        delete jumps[box.dataset.jump];
      }
    } else if (r.rest.length) {
      // The Daily Star edition cuts no story short: with no continuation
      // page to go on in, its type is set a little smaller until it fits.
      var ts0 = +(box.dataset.ts || 1);
      if (EP.ds && !box.dataset.grow && ts0 > 0.76) {
        box.dataset.ts = (ts0 - 0.05).toFixed(2);
        box.style.setProperty('--ts', box.dataset.ts);
        relay(box);
        return;
      }
      if (EP.ds && !box.dataset.grow) (window.EPerrors = window.EPerrors || []).push('cut short: ' + (box.dataset.story || ''));
      endOnSentence(r.last);
    }
  }
  function rules(page) {
    var all = $$('.np-box', page);
    all.forEach(function (b) {
      var x = b.offsetLeft;
      if (x < 60) return;
      // (Not by a box set over a bigger one, a photo or a quote in its
      // story's text: no line through that text.)
      if (EP.ds && all.some(function (o) {
        return o !== b && o.offsetWidth * o.offsetHeight > b.offsetWidth * b.offsetHeight && o.offsetLeft < x - 2 && o.offsetLeft + o.offsetWidth > x + 2 &&
          o.offsetTop <= b.offsetTop && o.offsetTop + o.offsetHeight >= b.offsetTop + b.offsetHeight;
      })) return;
      var r = document.createElement('i');
      r.className = 'np-rule';
      r.style.cssText = 'left:' + (x - 7.5) + 'px;top:' + b.offsetTop + 'px;height:' + b.offsetHeight + 'px';
      page.appendChild(r);
    });
  }
  // One box that cannot be set must not stop the others.
  function safeLay(b) {
    try { layBox(b); fillBox(b); } catch (e) { (window.EPerrors = window.EPerrors || []).push(String(e && e.stack || e)); }
  }
  function relay(box) {
    $$(':scope > .np-col', box).forEach(function (c) { c.remove(); });
    delete box.dataset.laid;
    layBox(box);
  }
  function emptyShare(box) {
    var f = box._fill;
    return !f || f.rest || !f.room ? 0 : 1 - f.used / f.room;
  }
  function fits(box) { return box._fill && !box._fill.rest; }
  // A column that ends short while its text goes on (the next story's
  // headline, a photo or a paragraph not cut there starts the next one):
  // the room left is spread between its paragraphs, a little more before a
  // headline, as a paper justifies its columns to their foot. (Not between
  // a headline and its first lines; a few points a paragraph at most, so
  // what more is left stays at its foot.) It measures only, and gives
  // what to set: all columns are measured before any is changed (no page
  // drawn again between them).
  function feather(col, set) {
    var kids = [].slice.call(col.children);
    if (kids.length < 2) return;
    var last = kids[kids.length - 1], lh = parseFloat(getComputedStyle(col).lineHeight) || LH;
    var left = col.clientHeight - (last.offsetTop + last.offsetHeight) - 1;
    if (left < lh * 0.6) return;
    var gaps = [];
    kids.forEach(function (k, i) {
      var prev = kids[i - 1];
      if (!prev || prev.tagName === 'FIGURE' || prev.classList.contains('np-stackhead') || prev.classList.contains('np-flowhead') || prev.classList.contains('np-sub')) return;
      var head = k.tagName !== 'P' || k.classList.contains('np-sub');
      gaps.push({ el: k, w: head ? 3 : 1, cap: head ? lh * 2.5 : lh * 0.8, add: 0 });
    });
    for (var round = 0; round < 6 && left > 0.5; round++) {
      var open = gaps.filter(function (g) { return g.add < g.cap - 0.01; });
      if (!open.length) break;
      var wsum = open.reduce(function (s, g) { return s + g.w; }, 0), used = 0;
      open.forEach(function (g) { var d = Math.min(g.cap - g.add, left * g.w / wsum); g.add += d; used += d; });
      left -= used;
    }
    gaps.forEach(function (g) {
      if (g.add < 0.3) return;
      if (g.el.tagName === 'P') set.push([g.el, 'paddingTop', g.add.toFixed(1) + 'px']);
      else set.push([g.el, 'marginTop', (parseFloat(getComputedStyle(g.el).marginTop) + g.add).toFixed(1) + 'px']);
    });
  }
  // Once all is set: each box's columns but its last (all of them, should
  // its story go on), and in the continuation pages every column but the
  // last of its run.
  function featherAll() {
    var run = {}, set = [], one = function (c) { feather(c, set); };
    $$('.np-box', stage).forEach(function (b) {
      var cols = $$(':scope > .np-col', b).filter(function (c) { return c.lastElementChild; });
      if (!cols.length) return;
      if (b.classList.contains('np-k-flow')) {
        var g = b.closest('.np-page').dataset.group || '';
        run[g] = (run[g] || []).concat(cols);
        return;
      }
      if (!(b._fill && b._fill.rest)) cols.pop();
      cols.forEach(one);
    });
    Object.keys(run).forEach(function (g) { run[g].pop(); run[g].forEach(one); });
    set.forEach(function (w) { w[0].style[w[1]] = w[2]; });
  }
  // The next story to set under a box's own: a box kept for a story's rest
  // takes its own story first, then the page's spares (anyPage: those of
  // any page of its edition; 'all': of any page at all).
  // The Daily Star edition prints no story twice and each on its desk's
  // pages: a box takes a story of the day only (an older one only on its
  // own page: a desk's page on a day it has nothing new), and from another
  // page only one of its page's desk; the Bangladesh desks (national, city,
  // district, the front and back pages) take each other's, the back page
  // the world's too, the editorial page the op-eds.
  var BD = { front: 1, back: 1, national: 1, city: 1, district: 1 };
  function mayTake(pageDesk, storyDesk) {
    return pageDesk === storyDesk || !!(BD[pageDesk] && BD[storyDesk]) ||
      (pageDesk === 'back' && storyDesk === 'world') || (pageDesk === 'editorial' && storyDesk === 'opinion');
  }
  function nextSpare(box, anyPage) {
    var alt = box.querySelector(':scope > template.np-alt');
    if (alt && !alt.dataset.used) return alt;
    var pg = box.closest('.np-page');
    var from = anyPage === 'all' ? pages : anyPage ? pages.filter(function (p) { return p.dataset.group === pg.dataset.group; }) : [pg];
    if (EP.ds) {
      var cands = [];
      from.forEach(function (p) {
        $$('template.np-spare', p).forEach(function (t) {
          if (t.dataset.used || t.dataset.filler) return;
          if (p !== pg && (t.dataset.older || !mayTake(pg.dataset.desk, t.dataset.desk))) return;
          if (t.dataset.older && box._skip && box._skip.indexOf(t) >= 0) return; // (too long to set here whole)
          cands.push(t);
        });
      });
      // The day's stories first (the page's desk's, then another's it may
      // take), then an older one of the page's (set in room the day's
      // leave: fillRoom).
      var pick = function (l) { return l.filter(function (t) { return t.dataset.desk === pg.dataset.desk; })[0] || l[0] || null; };
      return pick(cands.filter(function (t) { return !t.dataset.older; })) || pick(cands);
    }
    // (The copy's own edition: the day's stories first, then an older one.)
    for (var pass = 0; pass < (anyPage === 'all' ? 2 : 1); pass++) {
      for (var i = 0; i < from.length; i++) {
        var next = $$('template.np-spare', from[i]).filter(function (t) { return !t.dataset.used && !t.dataset.filler === !pass; })[0];
        if (next) return next;
      }
    }
    return null;
  }
  // Whether a story set under a box's own shows, besides its headline, a
  // line of its text under it (an IN BRIEF item, whether it shows at all).
  function showsText(box, t) {
    var h = box.querySelector('.np-col [data-story="' + t.dataset.story + '"]');
    if (!h) return false;
    if (h.classList.contains('np-bitem')) return true;
    for (var n = h.nextElementSibling; n; n = n.nextElementSibling) if (n.tagName === 'P') return true;
    return false;
  }
  // No room in a box is left empty. A story shorter than its box first gets
  // its photo (at the top of the box, as the paper sets one), and the photo
  // grows, no deeper than it is wide, until the text just reaches the foot of
  // the box; while an eighth of the box is still empty, another story of the
  // page is set under it, under its own headline, as the paper runs two
  // stories down a column (one with no room for a line under its headline is
  // taken out again); what is left is taken up by larger type, up to 1.45
  // times, the most that still fits (the IN BRIEF column too).
  function fillBox(box, anyPage) {
    var story = box.classList.contains('np-k-story'), jump = box.classList.contains('np-k-jump');
    if (!(story || jump || box.classList.contains('np-k-brief')) || !fits(box) || emptyShare(box) < fillMin()) return;
    if (EP.ds && box.classList.contains('np-k-brief')) { // IN BRIEF prints its stories whole
      fillBrief(box);
      if (anyPage === 'all') growType(box, DS_TYPE_MAX);
      return;
    }
    box.dataset.grow = '1';
    try { fillBoxNow(box, anyPage, story, jump); } finally { delete box.dataset.grow; }
  }
  // The Daily Star's IN BRIEF column with room left takes its page's older
  // stories (dated) that no box took, each whole or not at all, the
  // shortest first.
  function fillBrief(box) {
    var src = box.querySelector(':scope > .np-src'), pg = box.closest('.np-page');
    if (!src || !pg) return;
    var len = function (t) { var s = t.content.querySelector('.np-src'); return s ? s.textContent.length : 0; };
    var cands = $$('template.np-spare[data-older]', pg).filter(function (t) { return !t.dataset.used; });
    cands.sort(function (a, b) { return len(a) - len(b); });
    for (var i = 0; i < cands.length && fits(box) && emptyShare(box) >= 0.12; i++) {
      var t = cands[i], h = t.content.querySelector('.np-stackhead h4'), d = t.content.querySelector('.np-stackhead .np-dated');
      var h4 = document.createElement('h4');
      h4.dataset.story = t.dataset.story;
      h4.textContent = h ? h.textContent.trim() : '';
      if (d) {
        var sp = document.createElement('span');
        sp.className = 'np-dated';
        sp.textContent = d.textContent.trim();
        h4.appendChild(document.createTextNode(' '));
        h4.appendChild(sp);
      }
      var added = [h4];
      $$(':scope > *', t.content.querySelector('.np-src')).forEach(function (n) { added.push(n.cloneNode(true)); });
      added.forEach(function (n) { src.appendChild(n); });
      relay(box);
      if (!fits(box) || (box.dataset.dropped || '').split(',').indexOf(t.dataset.story) >= 0) {
        added.forEach(function (n) { n.remove(); }); // (not whole here: taken out again)
        relay(box);
        continue;
      }
      t.dataset.used = '1';
    }
  }
  function fillBoxNow(box, anyPage, story, jump) {
    if (anyPage && box.dataset.ts && !(EP.ds && +box.dataset.ts < 1)) { // set again from plain type (not a story set smaller to fit)
      delete box.dataset.ts;
      box.style.removeProperty('--ts');
      relay(box);
    }
    var W = box.offsetWidth, H = box.offsetHeight;
    var pics = $$(':scope > .np-pic', box);
    var added = null;
    if (story && !pics.length && box.dataset.img) {
      added = document.createElement('figure');
      added.className = 'np-pic';
      var img = document.createElement('img');
      img.alt = '';
      img.loading = 'lazy';
      img.src = box.dataset.img;
      if (box.dataset.full) img.dataset.full = box.dataset.full;
      img.onerror = function () { added.remove(); relay(box); if (!setting) markStories(); };
      var cap = document.createElement('figcaption');
      cap.textContent = box.hasAttribute('data-credit') ? box.dataset.credit : 'PHOTO: COLLECTED';
      added.appendChild(img);
      added.appendChild(cap);
      added.style.cssText = 'left:0;top:0;width:' + W + 'px;height:0';
      box.insertBefore(added, box.firstChild);
      pics = [added];
    }
    if (pics.length) {
      var pic = pics.reduce(function (a, b) { return a.offsetWidth * a.offsetHeight >= b.offsetWidth * b.offsetHeight ? a : b; });
      var lo = pic.offsetHeight, hi = Math.min(H * 0.75, pic.offsetWidth + 10, H - pic.offsetTop - LH * 4);
      // A photo set below the box's top does not grow down over its
      // headline set under it (where a smaller box set over this one's top
      // puts the headline: it does not move with the photo).
      var hd = box.querySelector(':scope > .np-head');
      if (hd && pic.offsetTop >= 4 && hd.offsetTop > pic.offsetTop &&
          hd.offsetLeft < pic.offsetLeft + pic.offsetWidth && pic.offsetLeft < hd.offsetLeft + hd.offsetWidth) {
        hi = Math.min(hi, hd.offsetTop - 6 - pic.offsetTop);
      }
      if (hi > lo + 4) {
        pic.style.height = hi + 'px';
        relay(box);
        if (!fits(box)) {
          for (var i = 0; i < 7; i++) {
            var mid = (lo + hi) / 2;
            pic.style.height = mid + 'px';
            relay(box);
            if (fits(box)) lo = mid; else hi = mid;
          }
          pic.style.height = lo + 'px';
          relay(box);
        }
      }
      if (added && pic.offsetHeight < 50) { added.remove(); relay(box); }
      if (emptyShare(box) < fillMin()) return;
    }
    if (story || jump || box.classList.contains('np-k-brief')) {
      for (var n = 0; n < 24 && fits(box) && emptyShare(box) >= 0.12; n++) {
        var t = nextSpare(box, anyPage);
        if (!t) break;
        t.dataset.used = '1';
        box._stack = (box._stack || []).concat([t]);
        relay(box);
        if (!fits(box) && (EP.ds || !showsText(box, t))) {
          // The Daily Star edition: a story of the day set under another
          // that does not fit goes on in the continuation pages ("SEE
          // PAGE"), as the paper runs a story into a page's gap, when its
          // headline and first lines show here.
          if (EP.ds && !t.dataset.older && box.querySelector('.np-see') && showsText(box, t) && (!t.dataset.filler || anyPage === 'all')) break;
          box._stack.pop();
          delete t.dataset.used;
          relay(box);
          // An older story is set whole or not at all: a shorter one is
          // tried in its place.
          if (EP.ds && t.dataset.older) { (box._skip = box._skip || []).push(t); continue; }
          break;
        }
      }
      if (!fits(box)) { if (!EP.ds) endOnSentence($$(':scope > .np-col', box).pop()); return; }
      if (emptyShare(box) < fillMin()) return;
    }
    var a = 1, b = EP.ds ? 1.2 : 1.45; // (the Daily Star edition's text stays near one size)
    box.dataset.ts = b;
    box.style.setProperty('--ts', b);
    relay(box);
    if (!fits(box)) {
      for (var k = 0; k < 6; k++) {
        var m = (a + b) / 2;
        box.dataset.ts = m;
        box.style.setProperty('--ts', m);
        relay(box);
        if (fits(box)) a = m; else b = m;
      }
      box.dataset.ts = a;
      box.style.setProperty('--ts', a);
      relay(box);
    }
    // Last, a story still short of its box takes a bigger headline, as the
    // paper gives a short story a big head.
    var h3 = story && box.querySelector(':scope > .np-head h3');
    if (h3 && fits(box) && emptyShare(box) >= 0.1) {
      // (The Daily Star edition's inside pages keep a short story's head
      // near its size: no banner over a few lines.)
      var hs = parseFloat(getComputedStyle(h3).fontSize), top = EP.ds && !box.closest('.np-front') ? Math.min(hs * 1.3, 40) : Math.min(hs * 2, 64);
      while (hs + 2 <= top) {
        box.dataset.hs = hs + 2;
        relay(box);
        if (!fits(box)) { box.dataset.hs = hs; relay(box); break; }
        hs += 2;
        if (emptyShare(box) < 0.06) break;
      }
    }
    // The Daily Star edition: a box still a sixth empty when no story of the
    // day is left for it (the last pass) takes, as the paper does, a pull
    // quote: a sentence of its own story's set large between rules; a box
    // still a third empty, a second one.
    if (EP.ds && story && anyPage === 'all' && fits(box) && emptyShare(box) >= 0.15) {
      var qs = pullQuotes(box);
      for (var qi = 0; qi < qs.length && emptyShare(box) >= (qi ? 0.3 : 0.15); qi++) {
        // The first a third of the way through the text, the second three
        // quarters (else nine tenths): two quotes stand in columns of their
        // own, not one over the other.
        var ok = false, at = qi ? [0.75, 0.9] : [0.33];
        for (var ti = 0; ti < at.length && !ok; ti++) {
          box._pull = (box._pull || []).concat([{ text: qs[qi], at: at[ti] }]);
          relay(box);
          var set = $$(':scope > .np-col > .np-pull', box);
          ok = fits(box) && !(set.length > 1 && set[0].parentNode === set[1].parentNode);
          if (!ok) { box._pull.pop(); relay(box); }
        }
        if (!ok) break;
      }
    }
    // Last, a Daily Star box still with room (no story short enough to set
    // under its own whole; a feature its photo and pull quotes do not fill):
    // its type larger, the most that still fits.
    if (EP.ds && anyPage === 'all') growType(box, DS_TYPE_MAX);
  }
  // The largest the Daily Star edition sets a box's type to fill its room
  // (1.2 by fillBox's first try; up to this when nothing else fills it).
  var DS_TYPE_MAX = 1.4;
  function growType(box, top) {
    top = top || 1.4;
    if (!fits(box) || emptyShare(box) < 0.05) return;
    var lo = +(box.dataset.ts || 1), hi = top;
    if (hi <= lo + 0.02) return;
    // (In the IN BRIEF column, larger type must not cost it an older brief:
    // a size that drops one does not fit.)
    var d0 = box.dataset.dropped || '';
    var set = function (t) { box.dataset.ts = t; box.style.setProperty('--ts', t); relay(box); };
    var ok = function () {
      if ((box.dataset.dropped || '') !== d0) {
        if (d0) box.dataset.dropped = d0; else delete box.dataset.dropped;
        return false;
      }
      return fits(box);
    };
    set(hi);
    if (ok()) return;
    for (var k = 0; k < 6; k++) {
      var m = (lo + hi) / 2;
      set(m);
      if (ok()) lo = m; else hi = m;
    }
    set(lo);
  }
  // A story's pull quotes: sentences of its own text (not its first
  // paragraph's), of 50 to 170 characters, those quoting someone first; two
  // at most.
  function pullQuotes(box, n) {
    var src = box.querySelector(':scope > .np-src');
    if (!src) return [];
    var sents = [];
    $$('p', src).slice(1).forEach(function (p) {
      var t = p.textContent.replace(/\s+/g, ' ').trim();
      (t.match(/[^.!?]+[.!?]+["”’]?/g) || []).forEach(function (s) {
        s = s.trim();
        if (s.length >= 50 && s.length <= 170 && /^["“‘A-Z0-9]/.test(s) && !/\b[A-Z][a-z]?\.$/.test(s)) sents.push(s);
      });
    });
    var quoting = sents.filter(function (s) { return /[“"]/.test(s); });
    return quoting.concat(sents.filter(function (s) { return quoting.indexOf(s) < 0; })).slice(0, n || 2);
  }
  // The Daily Star edition: a box whose own story ends well short of a
  // column's foot, the story set under it starting the next column (its
  // headline too tall for the room left), takes in that room a pull quote
  // of its own story, the longest that fits there: nothing else moves.
  function quoteShortLeg(box) {
    if (!box._fill || (box._pull && box._pull.length)) return;
    var cols = $$(':scope > .np-col', box), lh = LH * (+box.dataset.ts || 1), at = -1;
    for (var i = 0; i + 1 < cols.length && at < 0; i++) {
      var l = cols[i].lastElementChild, n = cols[i + 1].firstElementChild;
      if (l && n && n.classList.contains('np-stackhead') && !l.dataset.of && cols[i].clientHeight - (l.offsetTop + l.offsetHeight) >= lh * 5) at = i;
    }
    if (at < 0) return;
    // (Where in its text: among the paragraphs that column begins.)
    var own = 0, mine = [], els = [];
    cols.forEach(function (c, k) {
      $$(':scope > p', c).forEach(function (p) {
        if (p.dataset.of || p.classList.contains('np-cont')) return;
        if (k === at) mine.push(own);
        els.push(p);
        own++;
      });
    });
    if (mine.length < 2 || !own) return;
    var spot = mine[Math.floor(mine.length / 2)], head = cols[at + 1].firstElementChild.dataset.story;
    var rest = box._fill.rest, ts = box.dataset.ts;
    // (Not a sentence of the paragraphs beside it: a quote is read apart
    // from where the story says it.)
    var near = els.slice(Math.max(0, spot - 2), spot + 2).map(function (p) { return p.textContent.replace(/­/g, '').replace(/\s+/g, ' '); }).join(' ');
    var qs = pullQuotes(box, 8).filter(function (s) { return near.indexOf(s.slice(0, 40)) < 0; }).sort(function (a, b) { return b.length - a.length; });
    // (Those too deep for the room, measured there, are not tried.)
    var lastEl = cols[at].lastElementChild, room = cols[at].clientHeight - (lastEl.offsetTop + lastEl.offsetHeight);
    var probe = document.createElement('div');
    probe.className = 'np-pull np-tight';
    cols[at].appendChild(probe);
    qs = qs.filter(function (s) { probe.textContent = s; return probe.offsetHeight + 10 <= room; });
    probe.remove();
    for (var q = 0; q < qs.length; q++) {
      box._pull = [{ text: qs[q], at: (spot + 0.01) / own, tight: true }];
      relay(box);
      var c2 = $$(':scope > .np-col', box), pull = box.querySelector(':scope > .np-col > .np-pull');
      if (box._fill.rest <= rest && box.dataset.ts === ts && pull && pull.parentNode === c2[at] && c2[at + 1] && c2[at + 1].firstElementChild && c2[at + 1].firstElementChild.dataset.story === head) return;
      box._pull = [];
      if (ts) { box.dataset.ts = ts; box.style.setProperty('--ts', ts); } else { delete box.dataset.ts; box.style.removeProperty('--ts'); }
      relay(box);
    }
  }
  // A box kept for a story's rest that none came to (it fitted where it
  // began) sets its own story instead.
  function useAlt(box) {
    var alt = box.querySelector(':scope > template.np-alt');
    if (!alt) { box.classList.add('np-empty'); return; }
    $$(':scope > *', box).forEach(function (n) { if (n !== alt) n.remove(); });
    var c = alt.content.cloneNode(true);
    $$('.np-stackhead', c).forEach(function (n) { n.remove(); });
    box.appendChild(c);
    alt.dataset.used = '1';
    box.classList.remove('np-k-jump');
    box.classList.add('np-k-story');
    box.dataset.story = alt.dataset.story;
    if (alt.dataset.img) box.dataset.img = alt.dataset.img;
    delete box.dataset.jump;
    relay(box);
    fillBox(box);
  }
  // Work done in slices of about 30 ms: between them the page answers
  // clicks (the page list, the menu, the tools) and shows how far it is.
  // (jobs: a list, or a function giving the next job, null when none is
  // left.)
  function sliced(jobs, step, done) {
    var i = 0, list = typeof jobs !== 'function';
    var next = list ? function () { return i < jobs.length ? jobs[i++] : null; } : jobs;
    (function slice() {
      var t0 = Date.now(), job = null;
      while (Date.now() - t0 < 30 && (job = next())) {
        try { job(); } catch (e) { (window.EPerrors = window.EPerrors || []).push(String(e && e.stack || e)); }
      }
      if (list) step(i / jobs.length);
      if (job) setTimeout(slice, 0); else done();
    })();
  }
  function setPages(done) {
    // A page out of view has no size to measure: all are shown while the
    // text is set (those not in view kept out of sight), then the view is
    // drawn again. Each page's own boxes first, the page in view before
    // the others, and a page turned to meanwhile before the rest; then the
    // gaps; then the continuation pages (marked "being set" till then).
    pages.forEach(function (p) { p.parentNode.style.display = 'block'; });
    var t0 = Date.now(), times = EP.times = {}, jobs = [];
    var mark = function (name) { jobs.push(function () { times[name] = Date.now() - t0; }); };
    var own = pages.map(function (p) {
      var list = [function () {
        if (EP.ds) $$('.np-box.np-k-quote', p).forEach(fitQuote);
        // A smaller box set over a bigger one shows above it.
        $$('.np-box', p).forEach(function (b) { b.style.zIndex = Math.max(1, 2000 - Math.round(b.offsetWidth * b.offsetHeight / 500)); });
        rules(p);
      }];
      $$('.np-box:not(.np-k-jump):not(.np-k-flow)', p).forEach(function (b) { list.push(function () { safeLay(b); }); });
      list.push(function () { thumbOne(p); }); // its picture in the page list, set
      if (p.querySelector('.np-k-flow')) p.classList.add('np-waiting');
      return list;
    });
    var at = 0;
    var next = function () {
      var cur = own[state.page - 1];
      if (cur && cur.length) return cur.shift();
      for (; at < own.length; at++) if (own[at].length) return own[at].shift();
      return jobs.shift() || null;
    };
    mark('boxes');
    jobs.push(function () {
      pages.forEach(function (p) { $$('.np-box.np-k-jump', p).forEach(safeLay); });
      $$('.np-box.np-k-jump', stage).forEach(function (b) {
        if (!b.querySelector('.np-col')) {
          try { useAlt(b); } catch (e) { b.classList.add('np-empty'); }
        }
      });
    });
    // A box an eighth empty still takes a spare of another page of its
    // edition, and then, so that no page keeps a gap, of any page.
    [true, 'all'].forEach(function (anyPage) {
      pages.forEach(function (p) {
        jobs.push(function () {
          $$('.np-box', p).forEach(function (b) {
            if (fits(b) && emptyShare(b) >= (EP.ds ? fillMin() : 0.12)) {
              try { fillBox(b, anyPage); } catch (e) { (window.EPerrors = window.EPerrors || []).push(String(e && e.stack || e)); }
            }
          });
        });
      });
    });
    if (EP.ds) {
      pages.forEach(function (p) {
        jobs.push(function () {
          $$('.np-box.np-k-story', p).forEach(function (b) {
            try { quoteShortLeg(b); } catch (e) { (window.EPerrors = window.EPerrors || []).push(String(e && e.stack || e)); }
          });
        });
      });
    }
    mark('gaps');
    if (EP.ds) jobs.push(layFlows, featherAll);
    jobs.push(function () { $$('.np-waiting', stage).forEach(function (p) { p.classList.remove('np-waiting'); }); });
    mark('continued');
    sliced(next, function () {}, done);
  }

  // The continuation pages (the Daily Star edition): the rest of every story
  // a box could not hold, in the order of their pages, each under its
  // headline and "FROM PAGE 3", then the whole stories no page took, poured
  // through the group's continuation boxes; the type is set smaller should
  // they not hold it all. Each story's "SEE PAGE" names where it goes on.
  function layFlows() {
    var chains = {}, order = [], groups = [];
    $$('.np-box.np-k-flow', stage).forEach(function (b) {
      var g = b.closest('.np-page').dataset.group || '';
      if (!chains[g]) { chains[g] = []; order.push(g); }
      chains[g].push(b);
    });
    pages.forEach(function (p) { var g = p.dataset.group || ''; if (groups.indexOf(g) < 0) groups.push(g); });
    // The Dhaka Edition's run (its continuation pages, or More News', as the
    // server sets them: dsContinue) also takes the spares of a supplement or
    // section that has no continuation page; Business's go on in More
    // Business's, should that section have any.
    var main = chains[''] ? '' : chains['More News'] ? 'More News' : order[0];
    var into = function (x) { return chains[x] ? x : x === 'Business' && chains['More Business'] ? 'More Business' : main; };
    order.forEach(function (g) {
      var from = [g];
      groups.forEach(function (x) { if (x !== g && !chains[x] && into(x) === g) from.push(x); });
      pourChain(chains[g], from);
    });
  }
  // The desks as the paper names their pages: a story no page of its own
  // desk had room for, set whole in another's continuation pages, is headed
  // by its desk's name ("INTERNATIONAL"), once for those that follow it.
  var DESK_NAMES = { national: 'NEWS', city: 'DHAKA', district: 'NEWS', world: 'INTERNATIONAL', editorial: 'EDITORIAL',
    opinion: 'OPINION', arts: 'ARTS & ENTERTAINMENT', sports: 'SPORT', business: 'BUSINESS', lifestyle: 'LIFESTYLE',
    youth: 'RISING STAR', law: 'LAW & OUR RIGHTS', health: 'HEALTH', 'slow-reads': 'SLOW READS', books: 'LITERATURE',
    ds: 'STAR FEATURES', weekend: 'WEEKEND READ', tech: 'TECH & STARTUP', photo: 'IN PICTURES' };
  // A run's own desks: the Dhaka Edition's news desks, or a supplement's.
  function runDesks(group) {
    if (!group || group === 'More News') return { national: 1, city: 1, district: 1, front: 1, back: 1 };
    var own = {};
    pages.forEach(function (p) { if ((p.dataset.group || '') === group && p.dataset.desk) own[p.dataset.desk] = 1; });
    return own;
  }
  // What a run of continuation boxes sets: the rest of every box of its
  // group's pages that goes on, in the pages' order, each under its headline
  // and "FROM PAGE 3"; the stories no page took, whole (another desk's under
  // its desk's name); and apart, the older stories it may end on (fillers).
  // Each node is marked with whose it is.
  function flowItems(boxes, groups) {
    var items = [], fillers = [], own = runDesks(groups[0]), lastDesk = '';
    $$('template.np-flowitem', boxes[0]).forEach(function (t) {
      var rest = jumps[t.dataset.key];
      if (!rest || !rest.length) return;
      var src = stage.querySelector('.np-box[data-jump="' + t.dataset.key + '"]');
      var h = document.createElement('div');
      h.className = 'np-stackhead np-flowhead';
      h.dataset.key = h.dataset.fk = t.dataset.key;
      if (src && src.dataset.story) h.dataset.story = src.dataset.story;
      // (The rest of a story set under the box's own is headed by its own
      // headline.)
      var of = rest[0].dataset && rest[0].dataset.of;
      if (of) h.dataset.story = of;
      var h4 = document.createElement('h4');
      h4.textContent = of ? rest[0].dataset.ofTitle : t.dataset.title;
      var from = document.createElement('p');
      from.className = 'np-from';
      from.textContent = 'FROM ' + (t.dataset.fromGroup ? t.dataset.fromGroup.toUpperCase() + ' ' : '') + 'PAGE ' + t.dataset.from;
      h.appendChild(h4);
      h.appendChild(from);
      items.push(h);
      rest.forEach(function (n) { var c = n.cloneNode(true); c.classList.remove('np-first'); c.dataset.fk = t.dataset.key; items.push(c); });
    });
    pages.filter(function (p) { return groups.indexOf(p.dataset.group || '') >= 0; }).forEach(function (p) {
      $$('template.np-spare', p).forEach(function (t) {
        if (t.dataset.used && !t.dataset.flowed) return;
        if (t.dataset.older && !t.dataset.used) return; // (an older story no box took is not printed)
        var fk = 's' + t.dataset.story, part = [];
        var head = t.content.querySelector('.np-stackhead');
        if (head) {
          head = head.cloneNode(true);
          var desk = t.dataset.filler ? '' : (t.dataset.desk || '');
          if (desk && !own[desk] && desk !== lastDesk && DESK_NAMES[desk]) {
            var name = document.createElement('p');
            name.className = 'np-flowdesk';
            name.textContent = DESK_NAMES[desk];
            head.insertBefore(name, head.firstChild);
          }
          if (!t.dataset.filler) lastDesk = own[desk] ? '' : desk;
          part.push(head);
        }
        textItems(t.content.querySelector('.np-src')).forEach(function (n) { part.push(n); });
        part.forEach(function (n) { n.dataset.fk = fk; });
        if (t.dataset.filler) fillers.push({ t: t, fk: fk, nodes: part }); else items = items.concat(part);
      });
    });
    return { items: items, fillers: fillers };
  }
  // Sets a run's text through its boxes in type ts (the last box in lastTs,
  // when given); what is left over.
  function pourRun(boxes, list, ts, lastTs) {
    boxes.forEach(function (b, i) {
      var t = i === boxes.length - 1 && lastTs ? lastTs : ts;
      $$(':scope > .np-col', b).forEach(function (c) { c.remove(); });
      b.dataset.ts = t.toFixed(3);
      b.style.setProperty('--ts', b.dataset.ts);
      if (!list.length) return;
      var segs = segments(b.offsetWidth, b.offsetHeight, +b.dataset.cols || 6, [], LH * t);
      list = pour(b, list, segs).rest;
    });
    return list;
  }
  // How full a run's last box is.
  function runFull(boxes) {
    var b = boxes[boxes.length - 1], cols = +b.dataset.cols || 6, used = 0;
    $$(':scope > .np-col', b).forEach(function (c) {
      var last = c.lastElementChild;
      used += last ? Math.min(c.offsetHeight, last.offsetTop + last.offsetHeight) : 0;
    });
    return used / (cols * b.offsetHeight);
  }
  // The continuation pages hold every story's rest whole: in the plain type
  // with the fillers that fit after them (one cut short is taken out, and
  // those after it); in type a little smaller should even the day's stories
  // not fit; the type a little larger, should the last page still have room.
  function pourChain(boxes, groups) {
    var f = flowItems(boxes, groups), keep = {};
    var all = function (fs) {
      var g = flowItems(boxes, groups), list = g.items;
      g.fillers.forEach(function (x) { if (fs[x.fk]) list = list.concat(x.nodes); });
      return list;
    };
    f.fillers.forEach(function (x) { keep[x.fk] = true; });
    var left = pourRun(boxes, all(keep), 1);
    var filler = function (n) { return !!(n.dataset && keep[n.dataset.fk]); };
    // An older story cut short is taken out, and those after it are tried
    // in its place (a shorter one may fit whole).
    for (var tries = 0; tries < 8 && left.length && left.every(filler); tries++) {
      delete keep[left[0].dataset.fk];
      left = pourRun(boxes, all(keep), 1);
    }
    if (left.length && left.every(filler)) {
      var cut = false;
      f.fillers.forEach(function (x) { if (x.fk === left[0].dataset.fk) cut = true; if (cut) delete keep[x.fk]; });
      left = pourRun(boxes, all(keep), 1);
    }
    var base = 1;
    if (left.length) {
      // Even the day's stories do not fit: no filler, the type smaller.
      keep = {};
      var lo = 0.75, hi = 1;
      for (var k = 0; k < 5; k++) {
        var mid = (lo + hi) / 2;
        if (pourRun(boxes, all(keep), mid).length) hi = mid; else lo = mid;
      }
      left = pourRun(boxes, all(keep), lo);
      base = lo;
      if (left.length) (window.EPerrors = window.EPerrors || []).push('the continuation pages hold not all: ' + left.length + ' paragraphs left');
    } else if (runFull(boxes) < 0.97) {
      // Room left on the last page: the largest type that still holds it all.
      var lo2 = 1, hi2 = 1.3;
      for (var j = 0; j < 4; j++) {
        var m = (lo2 + hi2) / 2;
        if (pourRun(boxes, all(keep), m).length) hi2 = m; else lo2 = m;
      }
      pourRun(boxes, all(keep), lo2);
      base = lo2;
    }
    if (!left.length && boxes.length > 1 && runFull(boxes) < 0.97) {
      // Still room on the last page (what one size more would not hold on
      // the pages before): its own type a little larger, to its foot.
      var lastBox = boxes[boxes.length - 1];
      var restAt = pourRun(boxes.slice(0, -1), all(keep), base);
      var tryLast = function (t) { return pourRun([lastBox], restAt.map(function (n) { return n.cloneNode(true); }), t); };
      var lo3 = base, hi3 = 1.3;
      for (var q = 0; q < 5; q++) {
        var m3 = (lo3 + hi3) / 2;
        if (tryLast(m3).length) hi3 = m3; else lo3 = m3;
      }
      tryLast(lo3);
    }
    f.fillers.forEach(function (x) { if (keep[x.fk]) { x.t.dataset.used = '1'; x.t.dataset.flowed = '1'; } });
    boxes.forEach(function (b) {
      var gno = b.closest('.np-page').dataset.gno, cols = +b.dataset.cols || 6;
      $$('.np-flowhead', b).forEach(function (h) {
        var see = stage.querySelector('.np-box[data-jump="' + h.dataset.key + '"] .np-see');
        if (!see) return;
        var col = Math.round(h.parentNode.offsetLeft / ((b.offsetWidth + GUT) / cols)) + 1;
        see.textContent = 'SEE PAGE ' + gno + ' COL ' + Math.min(cols, Math.max(1, col));
      });
    });
  }

  // The page list, by supplement: "1 FRONT", "2 NEWS" …, "1 BIZFRONT" …,
  // each with its page's picture: the page itself, small, with its text,
  // headlines and photos (the small copies), as the Star's e-paper shows
  // each page. Made at once (a click goes to the page), from the page as it
  // comes, then again from the page as set. (The browser draws only the
  // pictures in view of the list: see epaper.css.)
  var side = $('[data-side]');
  function thumbOf(p) {
    var d = dims(p), copy = p.cloneNode(true);
    $$('.np-src, template', copy).forEach(function (n) { n.remove(); });
    copy.removeAttribute('data-page');
    copy.style.transform = 'scale(' + Math.min(86 / d.w, 130 / d.h) + ')';
    $$('[data-story]', copy).forEach(function (s) { s.removeAttribute('data-story'); s.removeAttribute('tabindex'); });
    $$('[data-sid]', copy).forEach(function (s) { s.removeAttribute('data-sid'); });
    $$('.sel, .np-sel, .np-hov', copy).forEach(function (s) { s.classList.remove('sel', 'np-sel', 'np-hov'); });
    $$('img', copy).forEach(function (i) {
      i.loading = 'lazy';
      var s = i.getAttribute('src') || '';
      if (s.indexOf('/epaper/img?w=1000') === 0) i.src = s.replace('w=1000', 'w=300');
    });
    return copy;
  }
  function thumbList() {
    pages.forEach(function (p) {
      var list = side.querySelector('[data-thumbs="' + (p.dataset.group || '') + '"]');
      if (!list) return;
      var d = dims(p), k = Math.min(86 / d.w, 130 / d.h);
      var b = document.createElement('button');
      b.type = 'button';
      b.className = 'ep-thumb' + (+p.dataset.page === state.page ? ' on' : '');
      b.dataset.page = p.dataset.page;
      b.title = p.dataset.gno + ': ' + p.dataset.name;
      var box = document.createElement('div');
      box.className = 'ep-thumb-box';
      box.style.width = Math.round(d.w * k) + 'px';
      box.style.height = Math.round(d.h * k) + 'px';
      // (its picture: thumbs)
      var label = document.createElement('span');
      label.textContent = p.dataset.gno + ' ' + p.dataset.name;
      b.appendChild(box);
      b.appendChild(label);
      b.addEventListener('click', function () { go(+b.dataset.page); });
      list.appendChild(b);
    });
  }
  function thumbs() {
    var t = Date.now();
    pages.forEach(thumbOne);
    EP.thumbMs = Date.now() - t;
  }
  // One page's picture in the page list, from the page as it is now (while
  // the pages are set, each as soon as its own boxes are).
  function thumbOne(p) {
    var b = side.querySelector('.ep-thumb[data-page="' + p.dataset.page + '"]');
    var box = b && b.querySelector('.ep-thumb-box');
    if (!box) return;
    box.textContent = '';
    box.appendChild(thumbOf(p));
  }
  // A group opens and closes by a click anywhere on its head (its name or
  // its + / −), as on the Star's e-paper; the + / − button takes the keys.
  $$('.ep-side-head').forEach(function (h) {
    var g = h.closest('.ep-group'), b = h.querySelector('[data-fold]');
    var mark = function () { if (b) b.setAttribute('aria-expanded', g.classList.contains('open') ? 'true' : 'false'); };
    h.addEventListener('click', function () { g.classList.toggle('open'); mark(); });
    mark();
  });

  function storiesOn(n) {
    var seen = {}, out = [];
    $$('[data-story]', pages[n - 1]).forEach(function (s) {
      if (s.tagName === 'TEMPLATE' && s.dataset.filler) return; // listed where it is printed, if it is
      if (s.tagName === 'TEMPLATE' && s.dataset.older && !s.dataset.used) return; // an older story no box held whole: not printed
      var bx = s.closest && s.closest('.np-box[data-dropped]');
      if (bx && bx.dataset.dropped.split(',').indexOf(s.dataset.story) >= 0) return; // (an older brief IN BRIEF had no room for)
      var id = s.dataset.story;
      if (id && !seen[id]) { seen[id] = true; out.push(id); }
    });
    return out;
  }
  function tpl(id) { return document.getElementById('st-' + id); }
  function pageEl(n) { return pages[n - 1]; }

  // The page larger than fitted (− and + by the page, or the keys + - 0):
  // steps of its fitted size, to the paper's text (9.2) at some 24 pixels at
  // most. Larger than its column, it is moved by dragging or scrolling.
  var ZOOMS = [1, 1.5, 2, 3, 4, 6], ZOOM_MAX = 2.6;
  state.zoom = 1;
  state.fit = 1;
  var zoomBox = $('[data-zoom-box]');
  var epBody = $('.ep-body'), drawnW = -1; // (the room across the page was last drawn for)
  function zoomSteps() {
    var fit = state.fit || 1, cap = Math.max(1, ZOOM_MAX / fit);
    var s = ZOOMS.filter(function (z) { return z <= cap + 1e-6; });
    if (cap > s[s.length - 1] * 1.15) s.push(cap); // (the largest, at the cap)
    return s;
  }
  function zoomBy(d) {
    if (state.all) return;
    var s = zoomSteps(), i = 0;
    s.forEach(function (z, j) { if (z <= state.zoom + 1e-6) i = j; });
    var to = d === 0 ? 1 : d > 0 ? s[Math.min(s.length - 1, i + 1)] : (s[i] < state.zoom - 1e-6 ? s[i] : s[Math.max(0, i - 1)]);
    if (Math.abs(to - state.zoom) > 1e-6) zoomTo(to);
  }
  // The point of the page in the middle of what the window shows of it stays
  // there.
  function zoomTo(z) {
    var p = pageEl(state.page), w = dims(p).w;
    var pr = p.getBoundingClientRect(), sr = stage.getBoundingClientRect();
    var bars = $('.ep-ticker'), top = Math.max(0, bars ? bars.getBoundingClientRect().bottom : 0);
    var k0 = pr.width / w;
    var x0 = Math.max(pr.left, sr.left, 0), x1 = Math.min(pr.right, sr.right, window.innerWidth);
    var y0 = Math.max(pr.top, top), y1 = Math.min(pr.bottom, window.innerHeight);
    var cx = x1 > x0 ? (x0 + x1) / 2 : pr.left, cy = y1 > y0 ? (y0 + y1) / 2 : Math.max(pr.top, top);
    var px = (cx - pr.left) / k0, py = (cy - pr.top) / k0;
    state.zoom = z;
    draw();
    var r = p.getBoundingClientRect(), k1 = r.width / w;
    stage.scrollLeft += r.left + px * k1 - cx;
    window.scrollTo(0, Math.max(0, window.pageYOffset + r.top + py * k1 - cy));
  }
  $$('[data-zoom]').forEach(function (b) {
    b.addEventListener('click', function () { zoomBy(+b.dataset.zoom); });
  });

  // Fit the page to the screen: the whole page in view, the story beside it.
  function draw() {
    var shown = state.all ? pages.map(function (p) { return +p.dataset.page; }) : [state.page];
    if (epBody) drawnW = epBody.clientWidth;
    var availH = stage.clientHeight - 28;
    var cur = dims(pageEl(state.page)), W = cur.w;
    var scale;
    stage.style.width = '';
    // The page fits the width of its column and the window scrolls down it,
    // as on the Star's e-paper: beside the story the column is 500 wide.
    if (state.all) {
      scale = 0.24;
    } else if (!wide()) {
      scale = (stage.clientWidth - 64) / W;
    } else if (state.view === 2) {
      var col = Math.round(Math.max(320, Math.min(500, (body.clientWidth - side.offsetWidth) * 0.4)));
      scale = col / W;
      stage.style.width = col + 'px';
    } else {
      scale = Math.min(1, (stage.clientWidth - 80) / W);
    }
    // Zoomed: larger than fitted.
    if (!state.all) {
      state.fit = scale;
      var steps = zoomSteps();
      state.zoom = Math.min(state.zoom, steps[steps.length - 1]);
      scale *= state.zoom;
    }
    var zoomed = !state.all && state.zoom > 1;
    body.classList.toggle('ep-zoomed', zoomed);
    if (zoomBox) {
      zoomBox.hidden = state.all;
      zoomBox.querySelector('[data-zoom-at]').textContent = Math.round(state.zoom * 100) + '%';
      zoomBox.querySelector('[data-zoom="-1"]').disabled = !zoomed;
      zoomBox.querySelector('[data-zoom="0"]').disabled = !zoomed;
      zoomBox.querySelector('[data-zoom="1"]').disabled = state.zoom >= zoomSteps().slice(-1)[0] - 1e-6;
    }
    pages.forEach(function (p) {
      var show = shown.indexOf(+p.dataset.page) >= 0, d = dims(p);
      // Among all pages a tabloid supplement shows at its own smaller size.
      var k = scale;
      // (While the pages are set, all are laid out, those not shown out of
      // sight.)
      p.parentNode.style.display = show || setting ? 'block' : 'none';
      p.parentNode.classList.toggle('ep-cur', show);
      p.style.transform = 'scale(' + k + ')';
      p.parentNode.style.width = (d.w * k) + 'px';
      p.parentNode.style.height = (d.h * k) + 'px';
    });
    $$('.ep-thumb', side).forEach(function (t) { t.classList.toggle('on', +t.dataset.page === state.page); });
    var sel = $('[data-page-select]');
    if (sel) sel.value = String(state.page);
    $('[data-prev]').hidden = state.all || state.page <= 1;
    $('[data-next]').hidden = state.all || state.page >= pages.length;
    // The arrows hold their height in the window; across, they sit at the
    // edges of the page's column and of the story beside it.
    var sr = stage.getBoundingClientRect(), cr = $('[data-clip]').getBoundingClientRect();
    $('[data-prev]').style.left = sr.left + 'px';
    $('[data-next]').style.left = (sr.right - 22) + 'px';
    $('[data-clip-prev]').style.left = (cr.left + 4) + 'px';
    $('[data-clip-next]').style.left = (cr.right - 40) + 'px';
    if (zoomBox) zoomBox.style.left = (Math.max(0, sr.left) + 12) + 'px'; // (at the foot of the page's column)
  }
  // A page list keeps its page in view by scrolling itself, not the window.
  function showThumb(t) {
    var list = t && t.parentNode;
    if (!list) return;
    if (list.scrollWidth > list.clientWidth + 2) {
      if (t.offsetLeft < list.scrollLeft || t.offsetLeft + t.offsetWidth > list.scrollLeft + list.clientWidth) list.scrollLeft = t.offsetLeft - 8;
    } else if (t.offsetTop < list.scrollTop || t.offsetTop + t.offsetHeight > list.scrollTop + list.clientHeight) {
      list.scrollTop = t.offsetTop - 10;
    }
  }
  // The window comes up to the top of the page (or the story) when it has
  // scrolled past it.
  function bringUp(el) {
    var top = el.getBoundingClientRect().top + window.pageYOffset - 70;
    if (window.pageYOffset > top) window.scrollTo(0, Math.max(0, top));
  }

  function remember() {
    var u = new URL(window.location.href);
    u.searchParams.set('pgid', state.page);
    u.searchParams.set('view', state.view);
    if (state.story && state.view === 2) u.searchParams.set('aid', state.story);
    else u.searchParams.delete('aid');
    history.replaceState(null, '', u);
  }

  function go(n, story, opened) {
    var from = state.page;
    state.page = Math.max(1, Math.min(pages.length, n));
    if (state.page !== from) stage.scrollLeft = 0; // (a page larger than its column: from its left)
    if (state.all) setAll(false);
    // The page list opens the Dhaka Edition or the supplement this page is in.
    var g = pageEl(state.page).dataset.group || '';
    $$('.ep-group', side).forEach(function (x) {
      x.classList.toggle('open', x.dataset.group === g);
      var b = x.querySelector('[data-fold]');
      if (b) b.setAttribute('aria-expanded', x.dataset.group === g ? 'true' : 'false');
    });
    draw();
    bringUp(stage);
    showThumb(side.querySelector('.ep-thumb.on'));
    select(story || storiesOn(state.page)[0]);
    if (story && opened) {
      read(story);
      if (!(state.view === 2 && wide())) open(story);
    }
    remember();
  }
  window.EPgo = go;

  // A story opened by the reader counts once per visit for Most Popular.
  var counted = {};
  function read(id) {
    if (!id || counted[id] || !EP.date) return;
    counted[id] = true;
    fetch('/epaper/read/' + id + '?date=' + EP.date, { method: 'POST', keepalive: true }).catch(function () {});
  }

  // The story beside the page.
  var clipBody = $('[data-clip-body]');
  function select(id) {
    state.story = id || null;
    stopListening();
    favShow();
    dloadShow();
    showSel(id);
    if (!id) { clipBody.innerHTML = ''; return; }
    drawClip();
  }
  function storyBox(id) {
    var t = tpl(id);
    var box = document.createElement('div');
    box.className = 'ep-read';
    box.style.setProperty('--fs', state.fs + 'px');
    if (t) box.appendChild(t.content.cloneNode(true));
    return box;
  }
  function drawClip() {
    clipBody.innerHTML = '';
    if (!state.story) return;
    clipBody.appendChild(storyBox(state.story));
    var list = storiesOn(state.page), i = list.indexOf(state.story);
    $('[data-clip-prev]').hidden = i <= 0 && state.page <= 1;
  }
  on($('[data-fontinc]'), 'click', function () {
    state.fs = state.fs >= 22 ? 16 : state.fs + 2;
    $$('.ep-read').forEach(function (b) { b.style.setProperty('--fs', state.fs + 'px'); });
  });
  on($('[data-fullview]'), 'click', function () { if (state.story) open(state.story); });
  // Dload Image: the story's photo saved, as the site has it, named by the
  // day and the story ("DailyStar_2026-12-04_hats-off-to-business-
  // champions.jpg"). The site's photos come through this server (/epaper/
  // photo), so the browser saves them, not opens them; another's opens.
  // A story with no photo has the button greyed.
  var dlBtn = $('[data-download]');
  var SITE_PHOTO = /^https?:\/\/((www|images|tds-images)\.)?thedailystar\.net\//i;
  function dloadShow() {
    if (!dlBtn) return;
    var t = state.story && tpl(state.story);
    var has = !!(t && t.dataset.img);
    dlBtn.disabled = !has;
    dlBtn.title = has ? 'Dload Image: the story\'s photo' : 'This story has no photo';
  }
  function slug(s) { return (s || '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 60).replace(/-+$/, ''); }
  on(dlBtn, 'click', function () {
    var t = state.story && tpl(state.story);
    var src = t && t.dataset.img;
    if (!src) { toast('This story has no photo'); return; }
    var a = document.createElement('a');
    if (SITE_PHOTO.test(src)) {
      a.href = '/epaper/photo?u=' + encodeURIComponent(src) + '&name=' + encodeURIComponent('DailyStar_' + (EP.date || '') + '_' + slug(t.dataset.title));
      a.download = '';
    } else {
      a.href = src;
      a.target = '_blank';
      a.rel = 'noopener';
    }
    document.body.appendChild(a);
    a.click();
    a.remove();
  });
  on($('[data-listen]'), 'click', function () {
    if (!window.speechSynthesis || !window.SpeechSynthesisUtterance) { toast('Your browser cannot read aloud'); return; }
    if (speaking) { stopListening(); return; }
    var t = state.story && tpl(state.story);
    if (!t) return;
    var c = t.content;
    var text = [c.querySelector('h2'), c.querySelector('.ep-intro'), c.querySelector('.ep-text')]
      .filter(Boolean).map(function (n) { return n.textContent.trim(); }).join('. ');
    var u = new SpeechSynthesisUtterance(text);
    u.lang = 'en-GB';
    u.onend = stopListening;
    window.speechSynthesis.cancel();
    window.speechSynthesis.speak(u);
    speaking = true;
    $('[data-listen-label]').textContent = 'Pause';
  });

  // Save as favourite (♡): the story kept in the reader's list (My
  // Favourite Articles, in their panel); pressed again, taken off it.
  var favBtn = $('[data-fav]'), favs = {};
  (EP.favs || []).forEach(function (id) { favs[id] = true; });
  function favShow() {
    if (!favBtn) return;
    var saved = !!(state.story && favs[state.story]);
    favBtn.classList.toggle('saved', saved);
    favBtn.setAttribute('aria-pressed', saved ? 'true' : 'false');
    favBtn.title = saved ? 'Saved as favourite: press to remove' : 'Save as favourite';
    $('[data-fav-label]').textContent = saved ? 'Saved' : 'Save as favourite';
  }
  on(favBtn, 'click', function () {
    var id = state.story;
    if (!id || favBtn.disabled) return;
    var want = !favs[id];
    favBtn.disabled = true;
    fetch('/epaper/fav/' + id, {
      method: 'POST', credentials: 'same-origin', headers: { 'Accept': 'application/json' },
      body: new URLSearchParams({ _token: EP.token || '', date: EP.date || '', on: want ? '1' : '0' })
    }).then(function (r) {
      if (r.status === 401) { window.location = '/epaper/login?next=' + encodeURIComponent(location.pathname + location.search); return null; }
      return r.json().then(function (d) { if (!r.ok) throw d.error || r.status; return d; });
    }).then(function (d) {
      if (!d) return;
      if (d.saved) favs[id] = true; else delete favs[id];
      if (state.story === id) favShow();
      toast(d.saved ? 'Saved to My Favourite Articles' : 'Taken off My Favourite Articles');
    }).catch(function (e) {
      toast(e === 'full' ? 'Your favourites are full: take some off first' : e === 'expired' ? 'Please reload the page and try again' : 'Could not save. Please try again');
    }).then(function () { favBtn.disabled = false; });
  });
  function stepStory(d) {
    var list = storiesOn(state.page), i = list.indexOf(state.story);
    if (d > 0) {
      if (i >= 0 && i < list.length - 1) { select(list[i + 1]); remember(); }
      else if (state.page < pages.length) go(state.page + 1);
    } else {
      if (i > 0) { select(list[i - 1]); remember(); }
      else if (state.page > 1) { var prev = storiesOn(state.page - 1); go(state.page - 1, prev[prev.length - 1]); }
    }
  }
  on($('[data-clip-next]'), 'click', function () { stepStory(1); });
  on($('[data-clip-prev]'), 'click', function () { stepStory(-1); });

  // Full view: the story over the page (its own share button by the ×).
  var popStory = null;
  function open(id) {
    if (!tpl(id)) return;
    popBody.innerHTML = '';
    popBody.appendChild(storyBox(id));
    popStory = id;
    popShare(true);
    pop.hidden = false;
    pop.querySelector('.ep-pop-box').scrollTop = 0;
  }

  // A place on a page shown: brought into the window (across too, the page
  // being larger than it) and lit for a moment.
  function showPlace(el) {
    var r = el.getBoundingClientRect(), sr = stage.getBoundingClientRect();
    var bars = $('.ep-ticker');
    var top = Math.max(bars ? bars.getBoundingClientRect().bottom : 0, 0) + 24;
    if (r.top < top || r.bottom > window.innerHeight - 20) window.scrollTo(0, Math.max(0, window.pageYOffset + r.top - Math.max(top, window.innerHeight * 0.22)));
    if (r.left < sr.left || r.right > sr.right) stage.scrollLeft += r.left - sr.left - 24;
    el.classList.remove('np-flash');
    void el.offsetWidth; // (the light again, on a second click)
    el.classList.add('np-flash');
    clearTimeout(el._flash);
    el._flash = setTimeout(function () { el.classList.remove('np-flash'); }, 1800);
  }
  // "SEE PAGE 23 COL 4" turns to the page the story goes on in, at its rest;
  // "FROM PAGE 5" over the rest, back to where the story began. Answers
  // whether it was such a line.
  function jump(el) {
    var see = el.closest('.np-see'), from = !see && el.closest('.np-from');
    if (!see && !from) return false;
    var key = '', target = null, id = '';
    if (see) {
      var b = see.closest('.np-box');
      key = b ? b.dataset.jump || '' : '';
      if (key) target = stage.querySelector('.np-flowhead[data-key="' + key + '"]') || stage.querySelector('.np-box.np-k-jump[data-jump="' + key + '"]');
      id = see.dataset.sid || (target && target.dataset.story) || (b && b.dataset.story) || '';
    } else {
      var h = from.closest('.np-flowhead, .np-box.np-k-jump');
      key = h ? h.dataset.key || h.dataset.jump || '' : '';
      var src = key ? $$('.np-box[data-jump="' + key + '"]', stage).filter(function (x) { return !x.classList.contains('np-k-jump'); })[0] : null;
      if (src) {
        var s2 = src.querySelector('.np-see:not([hidden])');
        target = src;
        id = (s2 && s2.dataset.sid) || src.dataset.story || '';
      }
    }
    if (!key) return false;
    if (!target) {
      if (!setting) return false; // (no rest: the story opens)
      toast('The pages are still being set: a moment, please.');
      return true;
    }
    go(+target.closest('.np-page').dataset.page, id || undefined);
    showPlace(target);
    return true;
  }

  // Clicking a story: beside the page in Page and Article View, else over it.
  stage.addEventListener('click', function (e) {
    if (state.all) {
      var p = e.target.closest('.np-page');
      if (p) go(+p.dataset.page);
      return;
    }
    // A teaser turns to its page, its story chosen.
    var t = e.target.closest('[data-goto-page]');
    if (t) {
      e.preventDefault();
      var tid = t.dataset.gotoStory || '';
      go(+t.dataset.gotoPage, tid || undefined);
      var tb = tid && pageEl(state.page).querySelector('.np-box[data-story="' + tid + '"]');
      if (tb) showPlace(tb);
      return;
    }
    if (jump(e.target)) { e.preventDefault(); return; }
    // (The story of the line clicked: in a box of several stories, its own.)
    var s = e.target.closest('[data-sid], [data-story]');
    if (!s) return;
    var id = s.dataset.sid || s.dataset.story;
    read(id);
    if (state.view === 2 && wide()) { select(id); remember(); bringUp($('[data-clip]')); }
    else open(id);
  });
  stage.addEventListener('keydown', function (e) {
    var s = e.target.closest('[data-story]');
    if (s && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); s.click(); }
  });

  // Tool bar
  on($('[data-prev]'), 'click', function () { go(state.page - 1); });
  on($('[data-next]'), 'click', function () { go(state.page + 1); });
  on($('[data-page-select]'), 'change', function (e) { go(+e.target.value); });
  $$('[data-view]').forEach(function (b) {
    b.addEventListener('click', function () {
      state.view = +b.dataset.view;
      if (state.all) setAll(false);
      body.classList.toggle('ep-clipview', state.view === 2);
      $$('[data-view]').forEach(function (x) { x.classList.toggle('on', x === b); });
      draw();
      remember();
    });
  });
  function setAll(v) {
    state.all = v;
    body.classList.toggle('ep-allpages', v);
    body.classList.toggle('ep-clipview', !v && state.view === 2);
    $('[data-allpages]').classList.toggle('on', v);
  }
  on($('[data-allpages]'), 'click', function () { setAll(!state.all); draw(); stage.scrollTop = 0; });
  // (The tool bar's buttons, and on a phone the menu's: it closes.)
  $$('[data-fullscreen]').forEach(function (b) {
    b.addEventListener('click', function (e) {
      e.preventDefault();
      openNav(false);
      if (document.fullscreenElement) document.exitFullscreen();
      else if (document.documentElement.requestFullscreen) document.documentElement.requestFullscreen().catch(function () { toast('Full screen is not available here'); });
      else toast('Full screen is not available here');
    });
  });
  document.addEventListener('fullscreenchange', function () { setTimeout(draw, 100); });

  // Date: the calendar opens that day's edition.
  var dateInput = $('[data-date]');
  on(dateInput, 'click', function () { try { dateInput.showPicker(); } catch (e) {} });
  on(dateInput, 'change', function () {
    var d = dateInput.value.split('-');
    if (d.length !== 3) return;
    window.location = '/epaper/DhakaEdition?eid=1&edate=' + encodeURIComponent(d[2] + '/' + d[1] + '/' + d[0]) + '&pgid=1&view=' + state.view;
  });

  // Edition: the Dhaka Edition or a supplement.
  var edMenu = $('[data-edition-menu]');
  on($('[data-edition-btn]'), 'click', function (e) { e.stopPropagation(); edMenu.hidden = !edMenu.hidden; });
  $$('[data-goto-group]').forEach(function (a) {
    a.addEventListener('click', function (e) { e.preventDefault(); edMenu.hidden = true; openNav(false); go(+a.dataset.gotoGroup); });
  });

  // PDF: the edition's PDF made at night of the pages as set then (this
  // edition as laid out now), saved at once ("DailyStar_2026-12-04.pdf");
  // else every page through the browser's print dialog ("Save as PDF").
  $$('[data-print]').forEach(function (b) { b.addEventListener('click', printAll); });
  function printAll(e) {
    e.preventDefault();
    openNav(false);
    var url = '/epaper/pdf?key=' + encodeURIComponent(laidKey);
    var made = window.fetch ? fetch(url, { method: 'HEAD', credentials: 'same-origin' }).then(function (r) { return r.status === 200; }, function () { return false; }) : Promise.resolve(false);
    made.then(function (ok) {
      if (!ok) { printDialog(); return; }
      var a = document.createElement('a');
      a.href = url;
      a.download = '';
      document.body.appendChild(a);
      a.click();
      a.remove();
      toast('Downloading the edition (PDF) …');
    });
  }
  function printDialog() {
    if (setting) { toast('The pages are still being set: a moment, please.'); return; }
    var imgs = $$('.ep-pages img');
    imgs.forEach(function (i) { i.loading = 'eager'; });
    var wait = imgs.filter(function (i) { return !i.complete; }).map(function (i) {
      return new Promise(function (r) { i.addEventListener('load', r); i.addEventListener('error', r); });
    });
    toast('Preparing the edition …');
    Promise.race([Promise.all(wait), new Promise(function (r) { setTimeout(r, 4000); })]).then(function () { window.print(); });
  }

  // InDesign: the page as drawn here (every frame's place and size, its text
  // and type, the photos and rules, in page pixels) goes to the InDesign
  // bridge on this computer (cmd/indd-bridge, 127.0.0.1:8095), which has
  // Adobe InDesign build the page and sends the .indd back.
  var BRIDGE = 'http://127.0.0.1:8095';
  function hexOf(c) {
    var m = /rgba?\(([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)/.exec(c || '');
    if (!m || (m[4] !== undefined && +m[4] < 0.05)) return '';
    return '#' + [m[1], m[2], m[3]].map(function (v) { return ('0' + Math.round(+v).toString(16)).slice(-2); }).join('');
  }
  function paraOf(cs, t) {
    var size = parseFloat(cs.fontSize);
    var lead = cs.lineHeight === 'normal' ? size * 1.2 : parseFloat(cs.lineHeight);
    var al = cs.textAlign;
    // A paragraph going on in the next column has its last line justified too.
    al = al === 'justify' ? (cs.textAlignLast === 'justify' ? 'justifyall' : 'justify') : /center/.test(al) ? 'center' : (al === 'right' || al === 'end') ? 'right' : 'left';
    var ls = parseFloat(cs.letterSpacing);
    return {
      t: t, font: cs.fontFamily.split(',')[0].replace(/["']/g, '').trim(), weight: parseInt(cs.fontWeight, 10) || 400,
      italic: cs.fontStyle === 'italic', size: size, lead: lead, align: al, color: hexOf(cs.color) || '#111111',
      indent: parseFloat(cs.textIndent) || 0, track: isNaN(ls) ? 0 : Math.round(ls / size * 1000), fixed: true
    };
  }
  // An element's words as this page sets them, line by line, joined by line
  // breaks (InDesign keeps a forced line break where it is, so its lines are
  // these): a word the browser broke at a line's end keeps its hyphen; the
  // lines a box's edge hides are left out, and a text cut short there (a
  // clamped teaser) ends in "…" as here.
  function linesOf(el, clip) {
    var tw = document.createTreeWalker(el, NodeFilter.SHOW_TEXT, null), n, rg = document.createRange();
    var lines = [], cur = null;
    var shownAt = function (r) { var m = (r.top + r.bottom) / 2; return !clip || (m >= clip.top - 1 && m <= clip.bottom + 1); };
    while ((n = tw.nextNode())) {
      var s = n.nodeValue, tt = getComputedStyle(n.parentElement).textTransform;
      for (var i = 0; i < s.length; i++) {
        var ch = s.charAt(i);
        if (/\s/.test(ch) && ch !== ' ') { if (cur && cur.cs.length && cur.cs[cur.cs.length - 1].c !== ' ') cur.cs.push({ c: ' ', right: cur.cs[cur.cs.length - 1].right }); continue; }
        var at = i, len = /[\ud800-\udbff]/.test(ch) && i + 1 < s.length ? 2 : 1, c = s.substr(i, len);
        rg.setStart(n, i); rg.setEnd(n, i + len);
        i += len - 1;
        var rs = rg.getClientRects(), r = rs.length ? rs[rs.length - 1] : null;
        if (!r || (!r.width && !r.height)) continue;
        if (tt === 'uppercase') c = c.toUpperCase(); else if (tt === 'lowercase') c = c.toLowerCase();
        if (!cur || r.top >= cur.mid) {
          // A word the browser broke at the line's end: the next letter
          // follows the last in the same text, with no space or <br> between.
          if (cur && cur.node === n && cur.end === at && /[A-Za-zÀ-ɏ]$/.test(cur.cs[cur.cs.length - 1].c) && /^[A-Za-zÀ-ɏ]/.test(c)) cur.cs.push({ c: '-', right: r.right });
          cur = { cs: [], mid: r.top + (r.bottom - r.top) * 0.6, shown: shownAt(r) };
          lines.push(cur);
        }
        cur.cs.push({ c: c, right: r.right });
        cur.node = n; cur.end = at + len;
      }
    }
    var text = function (l) { return l.cs.map(function (x) { return x.c; }).join(''); };
    var out = [], cut = false;
    for (var k = 0; k < lines.length; k++) {
      if (lines[k].shown) out.push(lines[k]);
      else if (out.length) { cut = true; break; }
    }
    out = out.map(function (l, j) {
      var t = text(l);
      // The last line shown of a text cut short: what shows before the "…"
      // the browser puts at the edge.
      if (cut && j === out.length - 1 && clip) {
        var cs = getComputedStyle(el), cv = document.createElement('canvas').getContext('2d');
        cv.font = cs.fontStyle + ' ' + cs.fontWeight + ' ' + cs.fontSize + ' ' + cs.fontFamily;
        var scale = el.offsetWidth ? el.getBoundingClientRect().width / el.offsetWidth : 1;
        var edge = clip.right - cv.measureText('…').width * scale + 0.5;
        t = l.cs.filter(function (x) { return x.right <= edge; }).map(function (x) { return x.c; }).join('').replace(/\s+$/, '') + '…';
      }
      return t.replace(/­$/, '-').replace(/­/g, '').trim();
    });
    return out.filter(Boolean).join('\n');
  }
  // The part of an element's box left showing by the boxes around it that
  // hide what overflows them.
  function shown(el, pg, r) {
    r = { left: r.left, top: r.top, right: r.right, bottom: r.bottom };
    for (var a = el; a; a = a.parentElement) {
      if (a === pg || getComputedStyle(a).overflow !== 'visible') {
        var c = a.getBoundingClientRect();
        r.left = Math.max(r.left, c.left); r.top = Math.max(r.top, c.top);
        r.right = Math.min(r.right, c.right); r.bottom = Math.min(r.bottom, c.bottom);
      }
      if (a === pg) break;
    }
    return r.right - r.left > 0.5 && r.bottom - r.top > 0.5 ? r : null;
  }
  // Where an element's words are (not its pictures).
  function wordsBox(el) {
    var tw = document.createTreeWalker(el, NodeFilter.SHOW_TEXT, null), n, rg = document.createRange();
    var l = Infinity, t = Infinity, r = -Infinity, b = -Infinity;
    while ((n = tw.nextNode())) {
      if (!n.nodeValue.trim()) continue;
      rg.selectNodeContents(n);
      var rs = rg.getClientRects();
      for (var i = 0; i < rs.length; i++) {
        if (!rs[i].width) continue;
        l = Math.min(l, rs[i].left); t = Math.min(t, rs[i].top); r = Math.max(r, rs[i].right); b = Math.max(b, rs[i].bottom);
      }
    }
    return l < r ? { left: l, top: t, right: r, bottom: b } : null;
  }
  function drawing(im, r, filter) {
    var c = document.createElement('canvas');
    c.width = Math.max(1, Math.min(4000, Math.round(r.width * 4)));
    c.height = Math.max(1, Math.min(4000, Math.round(r.height * 4)));
    var ctx = c.getContext('2d');
    ctx.drawImage(im, 0, 0, c.width, c.height);
    if (/brightness\(0\)/.test(filter)) { // the nameplate prints black
      ctx.globalCompositeOperation = 'source-in';
      ctx.fillStyle = '#000';
      ctx.fillRect(0, 0, c.width, c.height);
    }
    return c.toDataURL('image/png');
  }
  var TEXT = '.np-topline, .np-rtk, .np-edition, .np-dateline > span, .np-teaser b, .np-teaser span, .np-biz-name, .np-biz-date, .np-biz-no, ' +
    '.np-bt-head, .np-bt-img b, .np-sport-date, .np-sport-name, .np-tab-no, .np-tab-name, .np-tab-date, .np-folio-name, .np-folio-date, ' +
    '.np-folio-no, .np-edmast span, .np-brief-head span, .np-kicker, .np-head h3, .np-deck, .np-byline, .np-dated, .np-nonews, .np-from, .np-see, ' +
    '.np-pic figcaption, .np-caption, .np-credit, .np-quote, .np-imprint > span';
  function pageLayout(pg) {
    var dm = dims(pg), pr = pg.getBoundingClientRect(), k = dm.w / pr.width;
    var box = function (r) { return { x: (r.left - pr.left) * k, y: (r.top - pr.top) * k, w: (r.right - r.left) * k, h: (r.bottom - r.top) * k }; };
    var fills = [], pics = [], rules = [], texts = [];
    var sel = $$('.np-box.sel, .np-bitem.sel', pg);
    sel.forEach(function (s) { s.classList.remove('sel'); });
    if (document.activeElement && pg.contains(document.activeElement)) document.activeElement.blur();
    // The boxes and where they stand in the page's stack.
    var zs = $$('.np-box', pg).map(function (bx) { return { el: bx, z: +bx.style.zIndex || 0, r: box(bx.getBoundingClientRect()) }; });
    // Where an element stands in the page's stack (its box's z-index): a box
    // set over another is drawn over it in InDesign too, its white ground
    // hiding what it hides here.
    var zOf = function (el) {
      for (var a = el; a && a !== pg; a = a.parentElement) {
        var zi = getComputedStyle(a).zIndex;
        if (zi !== 'auto') return +zi || 0;
      }
      return 0;
    };
    var over = function (bx, b) {
      var z = +bx.style.zIndex || 0;
      return zs.some(function (o) {
        return o.el !== bx && o.z < z && Math.min(o.r.x + o.r.w, b.x + b.w) - Math.max(o.r.x, b.x) > 2 && Math.min(o.r.y + o.r.h, b.y + b.h) - Math.max(o.r.y, b.y) > 2;
      });
    };
    var rule = function (x, y, x2, y2, w, colour, dbl, z) {
      rules.push({ k: 'line', x: x, y: y, x2: x2, y2: y2, sw: w, color: colour || '#111111', double: !!dbl, z: z || 0 });
    };
    $$('*', pg).forEach(function (el) {
      var cs = getComputedStyle(el);
      if (cs.display === 'none' || cs.visibility === 'hidden' || el.tagName === 'IMG') return;
      var r = shown(el, pg, el.getBoundingClientRect());
      if (!r) return;
      var b = box(r), z = zOf(el);
      var bg = hexOf(cs.backgroundColor);
      if (bg && bg !== '#ffffff' && !el.classList.contains('np-box')) fills.push({ k: 'rect', x: b.x, y: b.y, w: b.w, h: b.h, fill: bg, z: z });
      else if (bg && el.classList.contains('np-box') && over(el, b)) fills.push({ k: 'rect', x: b.x, y: b.y, w: b.w, h: b.h, fill: bg, z: z });
      [['Top', 0, 0, 1, 0], ['Bottom', 0, 1, 1, 1], ['Left', 0, 0, 0, 1], ['Right', 1, 0, 1, 1]].forEach(function (s) {
        var w = parseFloat(cs['border' + s[0] + 'Width']), st = cs['border' + s[0] + 'Style'];
        if (!(w > 0) || st === 'none' || st === 'hidden') return;
        var dx = s[0] === 'Left' ? w / 2 : s[0] === 'Right' ? -w / 2 : 0, dy = s[0] === 'Top' ? w / 2 : s[0] === 'Bottom' ? -w / 2 : 0;
        rule(b.x + s[1] * b.w + dx, b.y + s[2] * b.h + dy, b.x + s[3] * b.w + dx, b.y + s[4] * b.h + dy, w, hexOf(cs['border' + s[0] + 'Color']), st === 'double', z);
      });
      // Rules drawn by ::before and ::after (the IN BRIEF ribbon's line), and
      // the quote's blue square (a ::before set above its words).
      ['::before', '::after'].forEach(function (ps) {
        var p = getComputedStyle(el, ps);
        if (!p || p.content === 'none' || p.content === 'normal') return;
        if (p.position !== 'absolute') {
          var sq = hexOf(p.backgroundColor), sw = parseFloat(p.width), sh = parseFloat(p.height), wq = ps === '::before' && wordsBox(el);
          if (sq && sw > 2 && sh > 2 && wq && cs.display === 'flex' && cs.flexDirection === 'column') {
            var sc0 = el.offsetWidth ? el.getBoundingClientRect().width / el.offsetWidth : 1;
            var top0 = wq.top - (parseFloat(p.marginBottom) + sh) * sc0, mid = (r.left + r.right) / 2;
            var q0 = box({ left: mid - sw * sc0 / 2, top: top0, right: mid + sw * sc0 / 2, bottom: top0 + sh * sc0 });
            fills.push({ k: 'rect', x: q0.x, y: q0.y, w: q0.w, h: q0.h, fill: sq, z: z });
          }
          return;
        }
        var left = parseFloat(p.left), width = parseFloat(p.width), top = parseFloat(p.top), bottom = parseFloat(p.bottom);
        var bt = parseFloat(p.borderTopWidth) || 0, hgt = (parseFloat(p.height) || 0) + bt;
        var x = b.x + (isNaN(left) ? b.w - parseFloat(p.right) - width : left);
        var y = isNaN(top) ? b.y + b.h - (bottom || 0) - hgt : b.y + top;
        if (bt > 0) rule(x, y + bt / 2, x + width, y + bt / 2, bt, hexOf(p.borderTopColor), p.borderTopStyle === 'double', z);
        else if (hexOf(p.backgroundColor) && hgt <= 2) rule(x, y + hgt / 2, x + width, y + hgt / 2, Math.max(hgt, 1), hexOf(p.backgroundColor), false, z);
      });
    });
    $$('img', pg).forEach(function (im) {
      var r0 = im.getBoundingClientRect(), cs = getComputedStyle(im);
      if (!r0.width || !r0.height || cs.display === 'none') return;
      var r = shown(im, pg, r0);
      if (!r) return;
      var b = box(r), it = { k: 'img', x: b.x, y: b.y, w: b.w, h: b.h, z: zOf(im) };
      var src = im.dataset.full || im.currentSrc || im.src; // the site's own photo, not the smaller copy shown
      // (What a box set over it hides stays hidden: the boxes are stacked as
      // here, each over a white ground; so a headline half hidden by a photo
      // shows its ends, as here.)
      if (/\.svg([?#]|$)/i.test(src)) {
        try { it.data = drawing(im, { width: r0.width * k, height: r0.height * k }, cs.filter); } catch (e) { return; }
      } else {
        it.src = new URL(src, location.href).href;
      }
      pics.push(it);
    });
    $$(TEXT, pg).forEach(function (el) {
      if (el.closest('.np-col')) return; // set with its column's text (a headline set under another story)
      var t = el.innerText.replace(/\s+$/, '').replace(/^\s+/, '');
      var wb = t && wordsBox(el);
      var r = wb && shown(el, pg, wb);
      if (!r) return;
      t = linesOf(el, shown(el, pg, el.getBoundingClientRect()) || r);
      if (!t) return;
      var b = box(r), cs = getComputedStyle(el);
      // The frame keeps the words' edge on the side they are set against and
      // reaches the element's own edge (its content box) on the other, so a
      // line takes no less room in InDesign than here.
      var er = el.getBoundingClientRect(), sc = el.offsetWidth ? er.width / el.offsetWidth : 1;
      var cl = er.left + (parseFloat(cs.borderLeftWidth) + parseFloat(cs.paddingLeft)) * sc, cr = er.right - (parseFloat(cs.borderRightWidth) + parseFloat(cs.paddingRight)) * sc;
      var ta = cs.textAlign, wl = r.left, wr = r.right;
      if (/center/.test(ta)) { var room = Math.min(wl - cl, cr - wr); if (room > 0) { wl -= room; wr += room; } }
      else if (ta === 'right' || ta === 'end') wl = Math.min(wl, Math.max(cl, er.left));
      else wr = Math.max(wr, Math.min(cr, er.right));
      var vis = shown(el, pg, er) || r; // not past what the boxes around it show
      wl = Math.max(wl, Math.min(r.left, vis.left)); wr = Math.min(wr, Math.max(r.right, vis.right));
      var c0 = box({ left: wl, top: r.top, right: wr, bottom: r.bottom });
      b.x = c0.x; b.w = c0.w;
      var m = /matrix\(([-\d.]+)/.exec(cs.transform);
      var pa = paraOf(cs, t);
      // A frame grows to hold its text in another face, except where the
      // e-paper itself cuts the text short (a clamped intro or teaser);
      // text that never wraps here grows sideways too.
      var cut = el.matches('.np-intro') || (cs.webkitLineClamp && cs.webkitLineClamp !== 'none');
      var it = { k: 'text', x: b.x - 1, y: b.y, w: b.w + 3, h: b.h + 2, fit: !cut, paras: [pa], z: zOf(el) };
      it.one = !cut && Math.round(b.h / pa.lead) <= t.split('\n').length;
      if (m) it.hscale = +m[1] * 100;
      texts.push(it);
    });
    // The text, column by column as it is set here, its paragraphs (a brief's
    // headline and text) in their own type. A column holding more than one
    // story (a story set under another, with its headline and photo) gives
    // a frame to each run of text between them, where the browser set it,
    // so InDesign's lines keep clear of the photo and the rule.
    $$('.np-col', pg).forEach(function (el) {
      var r = shown(el, pg, el.getBoundingClientRect());
      if (!r) return;
      var cb = box(r), runs = [], cur = null;
      var flush = function () { if (cur && cur.paras.length) runs.push(cur); cur = null; };
      $$(':scope > *', el).forEach(function (n) {
        if (n.tagName === 'FIGURE') { flush(); return; } // a photo: its own frame (above)
        var head = n.classList.contains('np-stackhead');
        if (head) flush();
        var nr = n.getBoundingClientRect();
        if (!cur) cur = { top: nr.top, bottom: nr.bottom, paras: [] };
        cur.bottom = Math.max(cur.bottom, nr.bottom);
        var parts = n.classList.contains('np-bitem') || head ? $$(':scope > *', n) : [n];
        if (head && !parts.length) parts = [n];
        parts.forEach(function (q) {
          var t = linesOf(q, r);
          if (t) cur.paras.push(paraOf(getComputedStyle(q), t));
        });
        if (head) flush();
      });
      flush();
      var yOf = function (clientY) { return (clientY - pr.top) * k; };
      runs.forEach(function (run, i) {
        // Each run starts where the browser set it (under a photo at the
        // column's top too); the last ends at the column's foot.
        var top = Math.max(cb.y, yOf(run.top));
        var bottom = i === runs.length - 1 ? cb.y + cb.h : Math.min(cb.y + cb.h, yOf(run.bottom));
        var it = { k: 'text', x: cb.x, y: top, w: cb.w + 1, h: Math.max(4, bottom - top) + 1, cols: 1, paras: run.paras, z: zOf(el) };
        texts.push(it);
      });
    });
    sel.forEach(function (s) { s.classList.add('sel'); });
    return {
      name: 'DailyStar_' + (EP.date || '') + '_' + (pg.dataset.group ? pg.dataset.group + '_' : '') + 'P' + pg.dataset.gno + '_' + (pg.dataset.name || '').replace(/&/g, 'and'),
      width: dm.w, height: dm.h,
      margins: dm.w < 900 ? [24, 24, 24, 24] : [30, 36, 36, 36],
      // Stacked as here: what stands higher is made later, so it is on top
      // (each box's ground, photos, rules, then its text).
      items: fills.concat(pics, rules, texts).sort(function (a, b) { return (a.z || 0) - (b.z || 0); })
    };
  }
  function inddHelp() {
    var box = document.createElement('div');
    box.className = 'ep-help';
    box.innerHTML = '<h2>Download as an InDesign file (.indd)</h2>' +
      '<p>An InDesign file can only be made by Adobe InDesign itself. To download e-paper pages as <code>.indd</code> on this computer:</p>' +
      '<ol><li>Adobe InDesign must be installed here.</li>' +
      '<li>Start The Daily Star InDesign bridge, <code>indd-bridge.exe</code>, and keep it running.</li>' +
      '<li>Press the <b>Id</b> button again.</li></ol>' +
      '<p>Ask IT to set it up if it is not on your computer.</p>';
    popBody.innerHTML = '';
    popBody.appendChild(box);
    popShare(false);
    pop.hidden = false;
  }
  // InDesign takes about ten seconds to open: the bridge is asked to open it
  // as soon as the pointer comes to the Id button (and when the page opens,
  // on a computer where the button has been used), so it is ready by the
  // click. inddState is what the bridge last said: "ready" or "starting".
  // The Id button is only on the copy opened on the computer it runs on (the
  // hosted site leaves it out); without it the page never calls the bridge.
  var inddState = '', warmed = 0;
  function warmInDesign() {
    if (Date.now() - warmed < 20000) return;
    warmed = Date.now();
    fetch(BRIDGE + '/warm').then(function (r) { return r.json(); })
      .then(function (j) { inddState = j.indesign || ''; }).catch(function () {});
  }
  var inddBtn = $('[data-indd]');
  on(inddBtn, 'mouseenter', warmInDesign);
  on(inddBtn, 'focus', warmInDesign);
  if (inddBtn) {
    try { if (localStorage.getItem('ep-indd') === '1') warmInDesign(); } catch (e) {}
  }
  // While the page is made, the note says what is happening and for how long.
  function progress(msg) {
    var t = $('[data-toast]'), t0 = Date.now();
    if (!t) return function () {};
    clearTimeout(toast.t);
    var tick = function () { t.textContent = msg() + ' ' + Math.round((Date.now() - t0) / 1000) + ' s'; };
    tick();
    t.classList.add('show');
    var iv = setInterval(tick, 1000);
    return function () { clearInterval(iv); t.classList.remove('show'); };
  }
  on(inddBtn, 'click', function () {
    var btn = inddBtn;
    if (btn.classList.contains('busy')) return;
    if (setting) { toast('The pages are still being set: a moment, please.'); return; }
    var lay;
    try { lay = pageLayout(pages[state.page - 1]); } catch (e) { toast('This page could not be read'); return; }
    btn.classList.add('busy');
    var t0 = Date.now();
    var stop = progress(function () {
      // Opening InDesign is the long part; the bridge's answer to the warm-up
      // says whether it was open.
      return inddState === 'starting' && Date.now() - t0 < 40000 ? 'Opening InDesign, then making this page …' : 'InDesign is making this page …';
    });
    fetch(BRIDGE + '/indd', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(lay) })
      .then(function (r) {
        if (!r.ok) return r.text().then(function (t) { throw new Error(t || ('error ' + r.status)); });
        return r.blob();
      })
      .then(function (blob) {
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = lay.name + '.indd';
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(function () { URL.revokeObjectURL(a.href); }, 60000);
        inddState = 'ready';
        try { localStorage.setItem('ep-indd', '1'); } catch (e) {}
        stop();
        toast('Downloaded ' + lay.name + '.indd (' + Math.round((Date.now() - t0) / 1000) + ' s)');
      })
      .catch(function (e) {
        stop();
        if (e instanceof TypeError) inddHelp(); // the bridge is not running here
        else toast('InDesign: ' + e.message);
      })
      .then(function () { btn.classList.remove('busy'); });
  });
  window.EPlayout = function (n) { return pageLayout(pages[(n || state.page) - 1]); };

  // Search the edition's stories.
  var index = $$('template[id^="st-"]').map(function (t) {
    var text = t.content.querySelector('.ep-text');
    return {
      id: t.id.slice(3), page: +t.dataset.page, title: t.dataset.title,
      hay: (t.dataset.title + ' ' + (text ? text.textContent : '')).toLowerCase()
    };
  });
  var search = $('[data-search]'), results = $('[data-results]');
  function runSearch() {
    var q = search.value.trim().toLowerCase();
    results.innerHTML = '';
    if (q.length < 2) { results.hidden = true; return; }
    var hits = index.filter(function (s) { return s.hay.indexOf(q) >= 0 && tpl(s.id); }).slice(0, 20);
    if (!hits.length) {
      var p = document.createElement('p');
      p.textContent = 'Nothing found in this edition';
      results.appendChild(p);
    }
    hits.forEach(function (s) {
      var b = document.createElement('button');
      b.type = 'button';
      b.textContent = s.title;
      var small = document.createElement('small');
      var pe = pageEl(s.page);
      small.textContent = (pe.dataset.group ? pe.dataset.group + ' ' : '') + 'Page ' + pe.dataset.gno + ': ' + pe.dataset.name;
      b.appendChild(small);
      b.addEventListener('click', function () { results.hidden = true; searchOpen(false); go(s.page, s.id, true); });
      results.appendChild(b);
    });
    results.hidden = false;
  }
  on(search, 'input', runSearch);
  on(search, 'keydown', function (e) {
    if (e.key === 'Enter') { var b = results.querySelector('button'); if (b) b.click(); }
    if (e.key === 'Escape') { results.hidden = true; search.blur(); searchOpen(false); }
  });
  // The magnifier: on a screen to 1000 wide (a phone, a tablet), where the
  // tool bar shows no search box, it opens the search under the tool bar
  // (and shuts it); else it searches.
  var searchBox = $('[data-search-box]');
  function searchOpen(v) {
    if (!searchBox) return;
    searchBox.classList.toggle('open', v);
    if (!v) results.hidden = true;
  }
  on($('[data-search-btn]'), 'click', function () {
    var folded = window.innerWidth <= 1000;
    if (folded && !searchBox.classList.contains('open')) { searchOpen(true); search.focus(); return; }
    if (folded && !search.value.trim()) { searchOpen(false); return; }
    search.focus();
    runSearch();
  });

  // Share the page or a story: a story of the Daily Star's by its address on
  // the site, which anyone opens; the page (and another's story) by this
  // e-paper's address, which, the e-paper opened on this computer or its own
  // network, opens only there: the box says so. On a phone a story goes to
  // the phone's own sharing.
  var sharebox = $('[data-sharebox]'), shareLink = '', shareNote = $('[data-share-note]');
  function link(id) {
    var t = id && tpl(id);
    if (t && t.dataset.url) return t.dataset.url;
    var u = new URL(window.location.href);
    u.hash = '';
    u.searchParams.delete('asked');
    if (id) u.searchParams.set('aid', id);
    else u.searchParams.delete('aid');
    return u.toString();
  }
  function localOnly(href) {
    var h = new URL(href, window.location.href).hostname.replace(/^\[|\]$/g, '');
    return h === 'localhost' || h === '::1' || /\.local$/.test(h) || /^127\./.test(h) || /^10\./.test(h) || /^192\.168\./.test(h) || /^172\.(1[6-9]|2\d|3[01])\./.test(h);
  }
  $$('[data-share]').forEach(function (b) {
    b.addEventListener('click', function (e) {
      e.stopPropagation();
      var kind = b.dataset.share, id = kind === 'pop' ? popStory : kind === 'story' ? state.story : null;
      shareLink = link(id);
      var t = id && tpl(id);
      var title = t ? t.dataset.title : document.title;
      if (id && !wide() && navigator.share && !localOnly(shareLink)) {
        navigator.share({ title: title, url: shareLink }).catch(function () {});
        return;
      }
      if (shareNote) shareNote.hidden = !localOnly(shareLink);
      var u = encodeURIComponent(shareLink), tt = encodeURIComponent(title);
      var to = {
        facebook: 'https://www.facebook.com/sharer/sharer.php?u=' + u,
        x: 'https://x.com/intent/tweet?text=' + tt + '&url=' + u,
        whatsapp: 'https://wa.me/?text=' + tt + '%20' + u
      };
      $$('[data-share-to]', sharebox).forEach(function (a) { a.href = to[a.dataset.shareTo]; });
      var r = b.getBoundingClientRect();
      sharebox.hidden = false;
      sharebox.style.top = Math.min(window.innerHeight - sharebox.offsetHeight - 8, r.bottom + 6) + 'px';
      sharebox.style.left = Math.max(8, r.right - sharebox.offsetWidth) + 'px';
    });
  });
  on(sharebox.querySelector('[data-copy]'), 'click', function () {
    sharebox.hidden = true;
    (navigator.clipboard ? navigator.clipboard.writeText(shareLink) : Promise.reject())
      .then(function () { toast('Link copied'); })
      .catch(function () { window.prompt('Copy this link', shareLink); });
  });
  document.addEventListener('click', function (e) {
    if (!e.target.closest('[data-sharebox]')) sharebox.hidden = true;
    if (!e.target.closest('.ep-edition')) edMenu.hidden = true;
    if (!e.target.closest('.ep-search')) { results.hidden = true; if (!search.value.trim()) searchOpen(false); }
  });

  // Breaking news runs at a steady speed whatever its length.
  var run = $('.ep-ticker-run');
  if (run) run.style.animationDuration = Math.max(30, run.scrollWidth / 2 / 70) + 's';

  // Keyboard
  document.addEventListener('keydown', function (e) {
    if (e.target.tagName === 'SELECT' || e.target.tagName === 'INPUT') return;
    if (!pop.hidden) { if (e.key === 'Escape') closePop(); return; }
    if (!nav.hidden) { if (e.key === 'Escape') openNav(false); return; }
    if (acc && !acc.hidden) { if (e.key === 'Escape') openAcc(false); return; }
    if (e.key === 'Escape') { sharebox.hidden = true; if (state.all) { setAll(false); draw(); } }
    // The page larger, smaller, fitted (not the browser's own zoom, with Ctrl).
    if (!e.ctrlKey && !e.metaKey && !e.altKey) {
      if (e.key === '+' || e.key === '=') { e.preventDefault(); zoomBy(1); }
      if (e.key === '-' || e.key === '_') { e.preventDefault(); zoomBy(-1); }
      if (e.key === '0') { e.preventDefault(); zoomBy(0); }
    }
    if (e.key === 'ArrowRight' || e.key === 'PageDown') go(state.page + 1);
    if (e.key === 'ArrowLeft' || e.key === 'PageUp') go(state.page - 1);
    if (e.key === 'ArrowDown' && state.view === 2) { e.preventDefault(); stepStory(1); }
    if (e.key === 'ArrowUp' && state.view === 2) { e.preventDefault(); stepStory(-1); }
    if (e.key === 'Home') go(1);
    if (e.key === 'End') go(pages.length);
  });

  // Swipe on phones: across, to the next or the last page; not while the
  // page is larger than the screen (zoomed here, or by two fingers), where a
  // swipe moves it.
  var x0 = null, y0 = 0;
  function zoomedIn() { return body.classList.contains('ep-zoomed') || !!(window.visualViewport && window.visualViewport.scale > 1.01); }
  stage.addEventListener('touchstart', function (e) {
    x0 = e.touches.length === 1 && !zoomedIn() ? e.touches[0].clientX : null;
    if (x0 !== null) y0 = e.touches[0].clientY;
  }, { passive: true });
  stage.addEventListener('touchmove', function (e) { if (e.touches.length > 1) x0 = null; }, { passive: true });
  stage.addEventListener('touchend', function (e) {
    if (x0 === null) return;
    var dx = e.changedTouches[0].clientX - x0, dy = e.changedTouches[0].clientY - y0;
    if (Math.abs(dx) > 60 && Math.abs(dx) > 2 * Math.abs(dy)) go(state.page + (dx < 0 ? 1 : -1));
    x0 = null;
  });

  // Dragging the page larger than its column moves it (a mouse; a finger
  // scrolls it): a drag is not a click on a story.
  var drag = null, dragged = false;
  stage.addEventListener('mousedown', function (e) {
    dragged = false;
    if (e.button !== 0 || state.all || !body.classList.contains('ep-zoomed') || !e.target.closest('.np-page')) return;
    if (e.target.closest('a, button, input, select')) return;
    drag = { x: e.clientX, y: e.clientY, l: stage.scrollLeft, t: window.pageYOffset, moved: false };
    e.preventDefault(); // (no text chosen while dragging)
  });
  window.addEventListener('mousemove', function (e) {
    if (!drag) return;
    var dx = e.clientX - drag.x, dy = e.clientY - drag.y;
    if (!drag.moved && Math.abs(dx) + Math.abs(dy) < 6) return;
    if (!drag.moved) { drag.moved = true; body.classList.add('ep-dragging'); light(''); }
    stage.scrollLeft = drag.l - dx;
    window.scrollTo(0, drag.t - dy);
  });
  window.addEventListener('mouseup', function () {
    if (!drag) return;
    dragged = drag.moved;
    drag = null;
    body.classList.remove('ep-dragging');
  });
  stage.addEventListener('click', function (e) {
    if (dragged) { dragged = false; e.stopPropagation(); e.preventDefault(); }
  }, true);

  window.addEventListener('resize', draw);
  // Drawn again when the room across changes without the window's size: a
  // scroll bar come or gone, a phone's viewport settled after the first
  // drawing.
  if (window.ResizeObserver && epBody) {
    new ResizeObserver(function () {
      if (Math.abs(epBody.clientWidth - drawnW) > 1) draw();
    }).observe(epBody);
  }

  // Each story's own part of the pages: every line, headline and photo of
  // a box's columns marked with the story it is of (data-sid). A box that
  // holds more than one story (a continuation page's run, a story set under
  // another's, the IN BRIEF column) is lit, picked and read story by story,
  // not as a whole (np-multi).
  function markStories() {
    var runOf = {}; // a continuation run's key (data-fk): whose text it goes on with
    $$('.np-col > [data-fk][data-story]', stage).forEach(function (n) { runOf[n.dataset.fk] = n.dataset.story; });
    $$('.np-box', stage).forEach(function (b) {
      var flow = b.classList.contains('np-k-flow'), cur = flow ? '' : (b.dataset.story || ''), seen = {}, count = 0, last = '';
      $$(':scope > .np-col > *', b).forEach(function (n) {
        var d = n.dataset, fk = d.fk || '';
        if (d.story) cur = d.story; // a headline: what follows is its story's
        var id = d.story || d.of || runOf[fk] || (fk.charAt(0) === 's' ? fk.slice(1) : '') || cur;
        if (!id) return;
        d.sid = id;
        if (!seen[id]) { seen[id] = true; count++; }
        last = id;
      });
      var own = b.dataset.story || '';
      if (own) {
        // Its own headline, photos and the rest are its own story's; "SEE
        // PAGE" is the story its last column ends on.
        $$(':scope > :not(.np-col):not(.np-src):not(template)', b).forEach(function (n) {
          n.dataset.sid = n.classList.contains('np-see') && last ? last : own;
        });
      }
      b.classList.toggle('np-multi', flow || count > 1);
    });
  }
  // The story chosen, shown on the pages: its boxes, and in a box of
  // several stories its own parts.
  function showSel(id) {
    $$('.sel', stage).forEach(function (s) { s.classList.remove('sel'); });
    $$('.np-sel', stage).forEach(function (s) { s.classList.remove('np-sel'); });
    if (!id) return;
    $$('[data-story="' + id + '"]', stage).forEach(function (s) { s.classList.add('sel'); });
    $$('.np-multi [data-sid="' + id + '"]', stage).forEach(function (s) { s.classList.add('np-sel'); });
  }
  // The story under the pointer, lit in a box of several stories: all its
  // parts on the page.
  var lit = '';
  function light(id) {
    if (id === lit) return;
    $$('.np-hov', stage).forEach(function (n) { n.classList.remove('np-hov'); });
    lit = id || '';
    if (lit) $$('.np-multi [data-sid="' + lit + '"]', pageEl(state.page)).forEach(function (n) { n.classList.add('np-hov'); });
  }
  stage.addEventListener('mouseover', function (e) {
    var n = e.target.closest ? e.target.closest('.np-multi [data-sid]') : null;
    light(n ? n.dataset.sid : '');
  });
  stage.addEventListener('mouseleave', function () { light(''); });

  // The pages are set: the view drawn again, the pages' pictures in the
  // page list.
  var t0 = Date.now();
  function pagesSet() {
    EP.setMs = Date.now() - t0;
    setting = false;
    body.classList.remove('ep-setting');
    if (setNote) setNote.remove();
    setNote = null;
    markStories();
    // An older story (dated) no box took is not printed: nor is it found,
    // nor stepped to.
    $$('template.np-spare[data-older]:not([data-used])', stage).forEach(function (t) { t.remove(); });
    $$('template[id^="st-"]').forEach(function (t) {
      var id = t.id.slice(3);
      if (t.content.querySelector('.ep-dated') && !stage.querySelector('[data-story="' + id + '"]:not(template), [data-sid="' + id + '"]')) t.remove();
    });
    draw();
    showSel(state.story); // the story chosen, on the pages as set
    thumbs();
    showThumb(side.querySelector('.ep-thumb.on'));
    body.classList.add('ep-set');
    EP.readyAt = Math.round(performance.now()); // ms after the page was asked for
  }
  // The pages set, as kept: without the text the boxes were set from (set
  // already), nor what this reader has chosen or lit.
  function asKept() {
    return pages.map(function (p) {
      var c = p.cloneNode(true);
      $$('.np-src', c).forEach(function (n) { n.remove(); });
      $$('.sel, .np-sel, .np-hov, .np-flash', c).forEach(function (n) { n.classList.remove('sel', 'np-sel', 'np-hov', 'np-flash'); });
      c.style.transform = '';
      return c.outerHTML;
    });
  }
  // Pages kept set (in this browser, or at night on the e-paper's computer)
  // put in the place of the pages as they came; the pages they replaced.
  function putIn(list) {
    var t = document.createElement('template'), was = pages.slice();
    list.forEach(function (html, i) {
      t.innerHTML = html;
      var np = t.content.firstElementChild;
      if (!np) return;
      pages[i].parentNode.replaceChild(np, pages[i]);
      pages[i] = np;
    });
    return was;
  }
  // Each column's height as set (data-sh), kept with the pages: a browser
  // given them tells whether it sets their type the same (holdsAll).
  function markHeights() {
    pages.forEach(function (p) { p.parentNode.style.display = 'block'; });
    $$('.np-col', stage).forEach(function (c) { c.dataset.sh = c.scrollHeight; });
    draw();
  }
  // Every column holds its text here as it did where the pages were set (no
  // taller than it was there): a browser that sets type a little otherwise
  // (another system's faces or hyphens) would cut a line short, and sets the
  // pages itself instead.
  function holdsAll() {
    pages.forEach(function (p) { p.parentNode.style.display = 'block'; });
    var cols = $$('.np-col', stage), bad = cols.filter(function (c) {
      return c.scrollHeight > Math.max(c.dataset.sh ? +c.dataset.sh : 0, c.clientHeight) + 1;
    });
    EP.colsChecked = cols.length;
    EP.colsDiffer = bad.length;
    draw();
    return !bad.length;
  }
  // The pages as set at night on the e-paper's computer (the pre-setting,
  // tools/preset.ps1), for this edition as it is laid out, set by this
  // script's way: asked of the server when this browser has none kept.
  function fromServer() {
    if (!window.fetch) return Promise.resolve(null);
    return fetch('/epaper/laid?key=' + encodeURIComponent(laidKey), { credentials: 'same-origin' })
      .then(function (r) { return r.status === 200 ? r.json() : null; }) // (204: none)
      .catch(function () { return null; });
  }
  // The paper's faces the pages are set in, loaded (true), or not all.
  var FACES = ['9.2px Tinos', '700 9.2px Tinos', '400 16px "DS Denton"', '700 16px "DS Denton"', '300 16px "DS Denton"'];
  function facesIn() {
    if (!document.fonts || !document.fonts.load) return Promise.resolve(true);
    return Promise.all(FACES.map(function (f) { return document.fonts.load(f).catch(function () { return []; }); }))
      .then(function () { return FACES.every(function (f) { return document.fonts.check(f); }); });
  }
  // The night's pre-setting (EP.keep: the page was asked for with its token)
  // gives the server the pages as set here; EP.kept says how it went.
  function keepOnServer(list) {
    EP.kept = 'sending';
    fetch('/epaper/laid', {
      method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ key: laidKey, date: EP.date, ver: EP.ver, layout: layoutV, pages: list })
    }).then(function (r) { EP.kept = r.ok ? 'ok' : 'error ' + r.status; })
      .catch(function (e) { EP.kept = 'error ' + e; });
  }
  // Opened before in this browser, the pages are shown as set then, at
  // once; else as set at night, when they hold here too. Else the text is
  // set once the paper's faces have loaded, the page in view first, in
  // slices (the page answers clicks the while, and says how far it is); and
  // the pages as set are kept for the next time. (The night's pre-setting
  // always sets them itself.)
  var fontsIn = document.fonts && document.fonts.ready ? document.fonts.ready : Promise.resolve();
  laid.get().then(function (saved) {
    if (!EP.keep && saved && saved.pages && saved.pages.length === pages.length) {
      putIn(saved.pages);
      EP.fromStore = true;
      pagesSet();
      return;
    }
    return (EP.keep ? Promise.resolve(null) : fromServer()).then(function (got) {
      if (got && got.pages && got.pages.length === pages.length) {
        var was = putIn(got.pages);
        if (holdsAll()) {
          EP.fromServer = true;
          EP.pdf = !!got.pdf;
          pagesSet();
          laid.put({ at: Date.now(), pages: got.pages });
          return;
        }
        // (Not as here: the pages as they came, set here.)
        EP.serverDiffers = true;
        was.forEach(function (orig, i) {
          if (pages[i] !== orig) { pages[i].parentNode.replaceChild(orig, pages[i]); pages[i] = orig; }
        });
      }
      thumbs(); // the pages' pictures as they come, until they are set
      // (A reader's browser waits three seconds at most for the paper's
      // faces; the night's pre-setting waits for them whatever it takes, and
      // keeps nothing set without them: pages set in a stand-in face would
      // run over in every reader's browser.)
      var faces = EP.keep ? fontsIn.then(facesIn) : Promise.race([fontsIn, new Promise(function (r) { setTimeout(r, 3000); })]);
      return faces.then(function (ok) {
        setting = true;
        body.classList.add('ep-setting'); // (set quietly: no note of how far)
        setPages(function () {
          pagesSet();
          setTimeout(function () {
            try {
              markHeights();
              var list = asKept();
              laid.put({ at: Date.now(), pages: list });
              if (EP.keep) {
                if (ok === false) EP.kept = 'error: the paper\'s faces did not load';
                else keepOnServer(list);
              }
            } catch (e) { if (EP.keep) EP.kept = 'error ' + e; }
          }, 0);
        });
      });
    });
  });
  thumbList();
  // A shared story link opens on its page with that story.
  var start = EP.aid && tpl(EP.aid);
  if (start) go(+start.dataset.page, EP.aid, true);
  else go(state.page);
  if (window.location.hash === '#popular') {
    history.replaceState(null, '', window.location.pathname + window.location.search);
    $('[data-popular]').click();
  }
})();
