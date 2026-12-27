// The page measures the layout report and the layout browser test share. Each
// runs in the page (page.evaluate), so it uses nothing from outside itself.
// A change here changes both.
// Runs in the page. Returns the faults it sees as { tile, fault } rows.
export function measure() {
  const faults = [];
  const add = (tile, fault) => faults.push({ tile, fault });
  const box = (el) => el.getBoundingClientRect();
  const style = (el) => getComputedStyle(el);
  const shown = (el) => {
    const r = box(el);
    return r.width > 0 && r.height > 0 && style(el).visibility !== 'hidden';
  };
  const px = (n) => Math.round(n);

  const tiles = [...document.querySelectorAll('[class*="_tile_"]')].filter(
    (el) => el.querySelector(':scope > *') && shown(el),
  );
  const nameOf = (tile) => {
    const text =
      (tile.innerText || '')
        .split('\n')
        .map((line) => line.trim())
        .find((line) => line && !/^\d+$/.test(line)) ?? '';
    const index = tiles.indexOf(tile) + 1;
    return `#${index} ${text.slice(0, 40) || '(no text)'}`;
  };
  const describe = (el) => {
    const label = (el.getAttribute('aria-label') || el.innerText || el.textContent || '').trim();
    return `${el.tagName.toLowerCase()} "${label.replace(/\s+/g, ' ').slice(0, 40)}"`;
  };

  // 1. tiles that intersect
  for (let a = 0; a < tiles.length; a++) {
    for (let b = a + 1; b < tiles.length; b++) {
      if (tiles[a].contains(tiles[b]) || tiles[b].contains(tiles[a])) continue;
      const p = box(tiles[a]);
      const q = box(tiles[b]);
      const across = Math.min(p.right, q.right) - Math.max(p.left, q.left);
      const down = Math.min(p.bottom, q.bottom) - Math.max(p.top, q.top);
      if (across > 2 && down > 2) {
        add(nameOf(tiles[a]), `overlaps ${nameOf(tiles[b])} by ${px(across)}x${px(down)}px`);
      }
    }
  }

  // Does this part scroll along this axis ('x', 'y', or either)?
  const scrollsOn = (n, axis) => {
    const s = style(n);
    const x = /(auto|scroll)/.test(s.overflowX);
    const y = /(auto|scroll)/.test(s.overflowY);
    if (axis === 'x') return x;
    if (axis === 'y') return y;
    return x || y;
  };
  // Is this element (with isSelf) or something above it inside the tile meant
  // to scroll along the axis? A scroll box that is itself cut by the tile
  // hides what is in it, so it counts only when its own box is inside the tile.
  const scrolls = (el, tile, { axis = 'either', isSelf = false } = {}) => {
    const t = box(tile);
    const from = isSelf ? el : el.parentElement;
    for (let n = from; n && n !== tile.parentElement; n = n.parentElement) {
      if (!scrollsOn(n, axis)) continue;
      const r = box(n);
      return (
        r.top >= t.top - 2 &&
        r.bottom <= t.bottom + 2 &&
        r.left >= t.left - 2 &&
        r.right <= t.right + 2
      );
    }
    return false;
  };
  const outOfFlow = (el, tile) => {
    for (let n = el; n && n !== tile; n = n.parentElement) {
      const pos = style(n).position;
      if (pos === 'fixed' || pos === 'absolute') return true;
    }
    return false;
  };

  // A board that fits its window: what it promises is stricter (2f, and no fade excuses).
  const fitted = document.querySelector('[data-board]') !== null;
  for (const tile of tiles) {
    const name = nameOf(tile);
    const t = box(tile);
    // 3b. a picture drawn too small to read: under 24px either way
    for (const el of tile.querySelectorAll('img, [class*="_picture_"]')) {
      const r = box(el);
      if (r.width < 1 || r.height < 1 || style(el).visibility === 'hidden') continue;
      // A slot whose art is not drawn (nothing inside shows) is not a picture.
      const isEmpty =
        el.children.length > 0 && ![...el.children].some((child) => box(child).width > 0);
      if (isEmpty) continue;
      if (r.width < 24 || r.height < 24) {
        add(name, `image under 24px: ${Math.round(r.width)}x${Math.round(r.height)}`);
      }
    }
    // 2. content that ends outside the tile
    const spills = [];
    for (const el of tile.querySelectorAll('*')) {
      if (!shown(el) || outOfFlow(el, tile)) continue;
      if (/indicator/i.test(String(el.className)) || el.closest('[class*="ndicator"]')) continue;
      const r = box(el);
      if (r.width <= 1 || r.height <= 1) continue;
      // Past an edge along an axis a box inside the tile scrolls is reached
      // by scrolling; along the other axis it is cut.
      const isAcross = scrolls(el, tile, { axis: 'x' });
      const isDown = scrolls(el, tile, { axis: 'y' });
      const over = [];
      if (!isAcross && r.right > t.right + 2)
        over.push(`${px(r.right - t.right)}px past the right`);
      if (!isDown && r.bottom > t.bottom + 2)
        over.push(`${px(r.bottom - t.bottom)}px past the bottom`);
      if (!isAcross && r.left < t.left - 2) over.push(`${px(t.left - r.left)}px past the left`);
      if (!isDown && r.top < t.top - 2) over.push(`${px(t.top - r.top)}px past the top`);
      if (over.length === 0) continue;
      const worst = Math.max(
        r.right - t.right,
        r.bottom - t.bottom,
        t.left - r.left,
        t.top - r.top,
      );
      spills.push({ el, over, worst });
    }
    // One row a tile: the element that goes furthest, and how many go out.
    if (spills.length > 0) {
      spills.sort((x, y) => y.worst - x.worst);
      const top = spills[0];
      add(
        name,
        `spills: ${describe(top.el)} ${top.over.join(', ')} (${spills.length} elements out)`,
      );
    }
    // 2c. sliced: something you can see crosses the edge of the tile, or of a
    // clipping part inside it (overflow hidden, clip, auto or scroll), so a
    // line or a picture shows in part. A part that fades at its foot (a mask)
    // or ends with "+N more" (data-more) says there is more, and is left out.
    const clips = (n) => !/^(visible)+$/.test(style(n).overflowX + style(n).overflowY);
    // A "+N more" counts only when it shows whole inside the part.
    const isWholeIn = (el, n) => {
      const r = box(el);
      const c = box(n);
      return (
        r.top >= c.top - 1 &&
        r.bottom <= c.bottom + 1 &&
        r.left >= c.left - 1 &&
        r.right <= c.right + 1
      );
    };
    // On a board that fits its window (data-board) a fade excuses nothing: a
    // tile there ends on a whole row or "+N more".
    const isFaded = (n) =>
      !fitted &&
      (style(n).maskImage !== 'none' ||
        Boolean(style(n).webkitMaskImage && style(n).webkitMaskImage !== 'none'));
    // A control that names the part (aria-controls) and shows whole beside it counts too: the
    // part clips, the line is drawn outside it so it is never cut (Everyone's day: Earlier and
    // Later). Only a control that names THIS part: any other "+N more" says nothing about it.
    const isCountedBeside = (n) =>
      n.id !== '' &&
      n.parentElement !== null &&
      [...document.querySelectorAll(`[data-more][aria-controls="${CSS.escape(n.id)}"]`)].some(
        (more) => shown(more) && isWholeIn(more, n.parentElement),
      );
    const cued = (n) =>
      isFaded(n) ||
      [...n.querySelectorAll('[data-more]')].some((more) => shown(more) && isWholeIn(more, n)) ||
      isCountedBeside(n);
    // A fade on anything from the line up to the part says the part holds more.
    const isMasked = (el, n) => {
      if (fitted) return false;
      for (let m = el; m && m !== n.parentElement; m = m.parentElement) {
        const ms = style(m);
        if (ms.maskImage !== 'none' || (ms.webkitMaskImage && ms.webkitMaskImage !== 'none')) {
          return true;
        }
      }
      return false;
    };
    // Scrolls along the axis, with more to scroll to.
    const isScrolling = (n, axis) =>
      axis === 'y'
        ? scrollsOn(n, 'y') && n.scrollHeight > n.clientHeight + 1
        : scrollsOn(n, 'x') && n.scrollWidth > n.clientWidth + 1;
    const sliced = [];
    const gone = [];
    for (const el of tile.querySelectorAll('*')) {
      if (!shown(el) || outOfFlow(el, tile)) continue;
      if (el.closest('[class*="ndicator-indicator"]')) continue;
      const isLeaf =
        /^(IMG|SVG|CANVAS)$/i.test(el.tagName) ||
        [...el.childNodes].some((c) => c.nodeType === 3 && c.textContent.trim());
      if (!isLeaf) continue;
      const r = box(el);
      if (r.width <= 1 || r.height <= 1) continue;
      // Its own ellipsis or clamp is told as "truncated", not here.
      let edge = null;
      let isCued = false;
      for (let n = el.parentElement; n && n !== tile.parentElement; n = n.parentElement) {
        if (n !== tile && !clips(n)) continue;
        const c = box(n);
        const isInside =
          r.bottom > c.top + 1 &&
          r.top < c.bottom - 1 &&
          r.right > c.left + 1 &&
          r.left < c.right - 1;
        if (!isInside) {
          // Wholly outside a clipping part that shows: hidden, unless a fade,
          // a "+N more" or a scroll says there is more.
          if (
            c.height > 1 &&
            /hidden|clip/.test(style(n).overflowX + style(n).overflowY) &&
            !cued(n) &&
            !isMasked(el, n)
          ) {
            gone.push(el);
          }
          break;
        }
        const crossesDown =
          (r.top < c.top - 1 && r.bottom > c.top + 1) ||
          (r.bottom > c.bottom + 1 && r.top < c.bottom - 1);
        const crossesAcross =
          (r.left < c.left - 1 && r.right > c.left + 1) ||
          (r.right > c.right + 1 && r.left < c.right - 1);
        if (crossesDown || crossesAcross) {
          // Reached by scrolling: an edge of a part with more to scroll to,
          // along the axis the line crosses.
          isCued = (!crossesDown || isScrolling(n, 'y')) && (!crossesAcross || isScrolling(n, 'x'));
          edge = n;
          break;
        }
      }
      if (edge && !isCued) sliced.push(el);
    }
    if (sliced.length > 0) {
      add(name, `sliced: ${describe(sliced[0])} (${sliced.length} cut at an edge)`);
    }
    // 2d. hidden: the tile holds more than shows and says nothing about it:
    // lines sit wholly outside a clipping part, or its body runs past its foot.
    if (gone.length > 0) {
      add(
        name,
        `hidden: ${describe(gone[0])} and ${gone.length - 1} more out of a clipped part, no "+N more" or fade`,
      );
    }
    // 2e. empty: a list that fits its rows to the room (FitList) shows no row
    // while it has some, only its line ("6 jobs"): a tile at zero by
    // showing nothing.
    for (const list of tile.querySelectorAll('[role="list"]')) {
      const line = list.nextElementSibling;
      if (
        list.children.length === 0 &&
        line instanceof HTMLElement &&
        line.dataset.more !== undefined &&
        shown(line)
      ) {
        add(
          name,
          `empty: ${list.getAttribute('aria-label') ?? 'a list'} shows no row, only "${line.textContent.trim()}"`,
        );
      }
    }
    const inner = tile.firstElementChild;
    const body = inner?.querySelector(':scope > *') ?? inner;
    if (
      inner &&
      inner.scrollHeight > inner.clientHeight + 2 &&
      !cued(inner) &&
      !(body && cued(body))
    ) {
      add(
        name,
        `hidden: ${inner.scrollHeight - inner.clientHeight}px below the tile's foot, no "+N more" or fade`,
      );
    } else if (fitted) {
      // 2f. over: on a board that fits its window, the tile's body runs past
      // its foot (data-over, which the tile sets itself), so its last row is
      // cut there, whatever is drawn over it.
      const over = tile.querySelector('[data-over]');
      if (over && shown(over)) {
        add(
          name,
          `over: ${over.scrollHeight - over.clientHeight}px past the tile's foot on a fitted board`,
        );
      }
    }
    for (const el of [tile, tile.firstElementChild]) {
      if (!el) continue;
      // The count dot sits on the tile's corner by design, past its box.
      const dot = el === tile && tile.querySelector(':scope > [class*="ndicator-indicator"]');
      const wideBy = el.scrollWidth - el.clientWidth;
      const justTheDot = dot && wideBy <= dot.getBoundingClientRect().width;
      const isTall =
        el.scrollHeight > el.clientHeight + 2 && !scrolls(el, tile, { axis: 'y', isSelf: true });
      const isWide = wideBy > 2 && !justTheDot && !scrolls(el, tile, { axis: 'x', isSelf: true });
      if (isTall || isWide) {
        add(
          name,
          `cut: ${el === tile ? 'tile' : 'tile body'} scroll ${el.scrollWidth}x${el.scrollHeight} > client ${el.clientWidth}x${el.clientHeight}`,
        );
        break;
      }
    }
    // 3. titles and buttons that lose their words
    const title = tile.querySelector('p, h1, h2, h3, h4, h5, h6, [class*="label"]');
    for (const el of tile.querySelectorAll(
      'button, a, [role="button"], p, h1, h2, h3, h4, h5, h6, span, div',
    )) {
      if (el.closest('[class*="ndicator"]') && !tile.firstElementChild?.contains(el)) continue;
      if (
        !shown(el) ||
        (scrolls(el, tile, { isSelf: true }) &&
          !/hidden|clip/.test(style(el).overflowX + style(el).overflowY))
      )
        continue;
      if (!el.textContent || !el.textContent.trim()) continue;
      // Text for a screen reader is a box one pixel across on purpose.
      if (el.clientWidth <= 1 && el.clientHeight <= 1) continue;
      // Hidden on purpose: clipped away to nothing (a screen reader still reads it).
      if (getComputedStyle(el).clipPath === 'inset(50%)') continue;
      if (el.children.length > 0 && !el.matches('button, a, [role="button"]')) continue;
      const s = style(el);
      const clips = /(hidden|clip)/.test(s.overflowX + s.overflowY);
      const ellipsis = s.textOverflow === 'ellipsis';
      const clamp = s.webkitLineClamp && s.webkitLineClamp !== 'none';
      if (!clips && !ellipsis && !clamp) continue;
      const wide = el.scrollWidth > el.clientWidth + 1;
      const tall = el.scrollHeight > el.clientHeight + 1;
      if (!wide && !tall) continue;
      const isButton = !!el.closest('button, a, [role="button"]');
      // A clamp marked whole-on-tap (Text or Title isWholeOnTap) inside something
      // pressable is not cut: one press opens the thing, where the words are whole.
      const isPressable = isButton || !!el.closest('[class*="_pressable_"]');
      // Only whole lines held back (tall, not wide): a word cut mid-line still counts.
      if (tall && !wide && clamp && isPressable && el.closest('[data-whole-on-tap]')) continue;
      const isTitle = el === title || title?.contains(el);
      const kind = isButton ? 'button label' : isTitle ? 'title' : 'text';
      add(
        name,
        `truncated ${kind}: ${describe(el)} (${wide ? 'wide' : 'tall'} ${el.scrollWidth}x${el.scrollHeight} in ${el.clientWidth}x${el.clientHeight})`,
      );
    }
  }

  // 4. sideways scrolling
  const doc = document.documentElement;
  if (doc.scrollWidth > innerWidth + 1) {
    let widest = null;
    for (const el of document.body.querySelectorAll('*')) {
      if (!shown(el)) continue;
      const r = box(el);
      if (r.right > innerWidth + 1 && (!widest || r.right > box(widest).right)) widest = el;
    }
    add(
      '(page)',
      `scrolls sideways: ${doc.scrollWidth}px in ${innerWidth}px${widest ? `; widest ${describe(widest)}` : ''}`,
    );
  }

  // 5. the dock over the last tile
  const dock = document.querySelector('nav[aria-label="Screens"]');
  if (dock && tiles.length > 0) {
    // On the wall the screen scrolls inside the window; anywhere else the page does.
    let scroller = null;
    for (let n = dock.parentElement; n; n = n.parentElement) {
      if (/(auto|scroll)/.test(style(n).overflowY) && n.scrollHeight > n.clientHeight + 2) {
        scroller = n;
        break;
      }
    }
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
    else window.scrollTo(0, document.documentElement.scrollHeight);
    // A board that fits its window scrolls inside its own room, and a tile's list inside its
    // panel: every one of those to its end too.
    const holders = new Set();
    for (const tile of tiles) {
      for (let n = tile.parentElement; n && n !== scroller; n = n.parentElement) {
        if (/(auto|scroll)/.test(style(n).overflowY)) holders.add(n);
      }
    }
    for (const el of holders) el.scrollTop = el.scrollHeight;
    // What a tile shows ends where the boxes it scrolls inside end: a row hidden past the end
    // of a list is not under the dock.
    const seen = (el) => {
      const r = box(el);
      let top = r.top;
      let bottom = r.bottom;
      for (let n = el.parentElement; n && n !== scroller; n = n.parentElement) {
        if (!holders.has(n)) continue;
        const h = box(n);
        top = Math.max(top, h.top);
        bottom = Math.min(bottom, h.bottom);
      }
      return { left: r.left, right: r.right, top, bottom };
    };
    const d = box(dock);
    const last = tiles.reduce((best, el) => (seen(el).bottom > seen(best).bottom ? el : best));
    const l = seen(last);
    const across = Math.min(d.right, l.right) - Math.max(d.left, l.left);
    const down = Math.min(d.bottom, l.bottom) - Math.max(d.top, l.top);
    if (across > 2 && down > 2) {
      add(nameOf(last), `covered by the dock by ${px(down)}px at the end of the page`);
    }
    for (const el of holders) el.scrollTop = 0;
    if (scroller) scroller.scrollTop = 0;
    window.scrollTo(0, 0);
  }
  // What is pressed under a column's names (the "2 more") stays inside the names: never over the
  // hours below, never sideways over the next person's column.
  for (const column of document.querySelectorAll('[data-person]')) {
    const names = column.firstElementChild;
    const day = column.lastElementChild;
    if (!names || !day || names === day) continue;
    const place = names.getBoundingClientRect();
    for (const press of names.querySelectorAll('button')) {
      const b = press.getBoundingClientRect();
      const over = b.bottom - place.bottom;
      // The words too: a nowrap label can spill past a box that stays inside.
      const words = document.createRange();
      words.selectNodeContents(press);
      const w = words.getBoundingClientRect();
      const aside = Math.max(
        place.left - Math.min(b.left, w.left),
        Math.max(b.right, w.right) - place.right,
      );
      const tile = column.closest('[class*="_tile_"]');
      const where = tile ? nameOf(tile) : 'a day';
      if (over > 1) add(where, `a button is over the hours by ${px(over)}px`);
      if (aside > 1) add(where, `a button is over the next column by ${px(aside)}px`);
    }
  }
  return { faults, tiles: tiles.length };
}

// Runs in the page. The dock's box must be fully inside the window wherever the page is scrolled.
export function measureDock() {
  const faults = [];
  const dock = document.querySelector('nav[aria-label="Screens"]');
  if (!dock) return faults;
  let scroller = null;
  for (let n = dock.parentElement; n; n = n.parentElement) {
    const s = getComputedStyle(n);
    if (/(auto|scroll)/.test(s.overflowY) && n.scrollHeight > n.clientHeight + 2) {
      scroller = n;
      break;
    }
  }
  const root = document.documentElement;
  const target = scroller ?? root;
  const range = target.scrollHeight - target.clientHeight;
  for (const [where, y] of [
    ['top', 0],
    ['middle', range / 2],
    ['end', range],
  ]) {
    if (scroller) scroller.scrollTop = y;
    else window.scrollTo(0, y);
    const d = dock.getBoundingClientRect();
    if (d.top < -1 || d.bottom > innerHeight + 1 || d.left < -1 || d.right > innerWidth + 1) {
      faults.push({
        tile: '(dock)',
        fault: `dock outside the window at the ${where}: top ${Math.round(d.top)}, bottom ${Math.round(d.bottom)} in a window ${innerHeight} tall`,
      });
    }
  }
  if (scroller) scroller.scrollTop = 0;
  window.scrollTo(0, 0);
  return faults;
}

// Runs in the page on a wide window. Returns the fold faults as { tile, fault } rows.

// Runs in the page. On a fitted board of pages: a run of empty cells on a page
// before the last that a tile on a later page fits whole into, at the size it
// is drawn at. Read off the drawn grid: its columns, its row pitch, its rest
// lines (one a page) and each tile's box. Returns { tile, fault } rows.
export function measureEmptyPages() {
  const grid = document.querySelector('[data-fitted][data-fill]');
  const room = grid?.parentElement;
  const lines = grid ? [...grid.querySelectorAll(':scope > [data-rest]')] : [];
  const starts = lines.map((line) => Number(line.style.getPropertyValue('--line')) - 1);
  if (!grid || !room || starts.length < 2) return [];
  const style = getComputedStyle(grid);
  const gap = Number.parseFloat(style.rowGap) || 0;
  const pitch = (Number.parseFloat(style.getPropertyValue('--row-fit')) || 1) + gap;
  const columns = style.gridTemplateColumns.split(' ').length;
  const cell = (grid.clientWidth + gap) / columns;
  // The room's height less its padding, as the board measures it (useRoom).
  const frame = getComputedStyle(room);
  const space =
    room.clientHeight -
    (Number.parseFloat(frame.paddingTop) || 0) -
    (Number.parseFloat(frame.paddingBottom) || 0);
  const shown = Math.max(1, Math.floor((space + gap) / pitch));
  // The first row and column are where the highest and leftmost tiles start,
  // wherever the board has scrolled to.
  const boxes = [...grid.querySelectorAll(':scope > [data-sized]')].map((tile) => ({
    name: tile.querySelector('h2')?.textContent ?? 'a tile',
    box: tile.getBoundingClientRect(),
  }));
  const top = Math.min(...boxes.map(({ box }) => box.top));
  const left = Math.min(...boxes.map(({ box }) => box.left));
  const tiles = boxes.map(({ name, box }) => ({
    name,
    row: Math.round((box.top - top) / pitch),
    rows: Math.max(1, Math.round((box.height + gap) / pitch)),
    col: Math.round((box.left - left) / cell),
    cols: Math.max(1, Math.round((box.width + gap) / cell)),
  }));
  const cellsOf = (row, col, rows, cols) =>
    Array.from(
      { length: rows * cols },
      (_, at) => `${row + Math.floor(at / cols)} ${col + (at % cols)}`,
    );
  const taken = new Set(tiles.flatMap((t) => cellsOf(t.row, t.col, t.rows, t.cols)));
  const pageOf = (t) =>
    starts.findIndex((start) => start <= t.row && t.row + t.rows <= start + shown);
  const faults = [];
  for (const [page, start] of starts.slice(0, -1).entries()) {
    for (const t of tiles) {
      if (pageOf(t) <= page || faults.some((f) => f.tile === t.name)) continue;
      for (let row = start; row + t.rows <= start + shown; row++) {
        for (let col = 0; col + t.cols <= columns; col++) {
          if (cellsOf(row, col, t.rows, t.cols).every((c) => !taken.has(c))) {
            faults.push({
              tile: t.name,
              fault: `empty before the last page: fits page ${page + 1}`,
            });
          }
        }
      }
    }
  }
  return faults.filter((f, at) => faults.findIndex((each) => each.tile === f.tile) === at);
}

// True once no animation or transition on the page is still running.
export function isAtRest() {
  return document.getAnimations().every((each) => each.playState !== 'running');
}
