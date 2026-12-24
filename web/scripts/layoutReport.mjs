// A report of overlapping and cut tiles: every page a parent can open, at
// every width, measured in a real browser. It is a report first. It exits 0
// however many faults it finds; pass --strict to exit 1 when there are any.
// It always exits 1 when a page shows its error screen or does not load.
//
//   node scripts/layoutReport.mjs --url http://localhost:5407 --code hde_xxx
//
// `make ui-layout-report` runs it against the dev server of the checkout's
// WORKER (seeding it first, which is where the enroll code comes from).
//
// Options (or the environment variable beside each):
//   --url   LAYOUT_URL     the running app (the dev server's address)
//   --code  ENROLL_CODE    the seed's one-use enroll code
//   --pin   LAYOUT_PIN     a parent's PIN, default 1234 (the seed's Alex)
//   --out   LAYOUT_OUT     the folder for report.json and report.txt
//   --widths 2560,1920      override the widths
//   --heights 600,1080      override the heights of the 16:9 windows
//   --sizes 1440x900,390x844  override the other whole windows
//   --pages /today,/money   override the pages (skips the GET /modules walk)
//   --strict               exit 1 if any fault is found
//
// How each fault is told:
//  1. overlap: two tiles' boxes intersect by more than 2px each way, and
//     neither holds the other (a group tile holding tiles is not a fault).
//  2. cut / spill: an element inside a tile whose box ends more than 2px
//     outside the tile's box, or a tile whose scrollHeight or scrollWidth is
//     beyond its client size. What is past an edge along an axis a part
//     scrolls (overflow-x or overflow-y auto or scroll) is left out, when
//     that part's own box is inside the tile: a scroll box that is itself
//     cut hides what is in it, and a part that scrolls sideways does not
//     reach what is below its foot. Fixed and
//     absolute things (popovers, the count dot) are left out, and so are
//     visually hidden ones (a box 1px across).
//  3. truncated: a button, link or title with text-overflow ellipsis, a line
//     clamp, or hidden overflow whose scrollWidth or scrollHeight is beyond
//     its client size. A line clamp marked whole-on-tap (data-whole-on-tap,
//     from Text or Title isWholeOnTap) inside a button, link or pressable
//     tile is left out when only whole lines are held back (tall, not
//     wide): one press shows the words whole. The report checks this rule on
//     a fixture of its own before it measures anything, and stops if it fails.
//  2c. sliced in a tile: a line of text or a picture you can see crosses the
//     edge of its tile or of a clipping part inside it (overflow hidden,
//     clip, auto or scroll), so it shows in part. A fade (a mask) or a "+N
//     more" (data-more) does not excuse it: they say rows wholly past the
//     edge are there, not that a line may be cut. Only an edge of a part that
//     really scrolls along the axis the line crosses (overflow auto or
//     scroll on that axis, with more to scroll to) is left out, since what
//     crosses it is reached by scrolling.
//  2d. hidden in a tile: lines sit wholly outside a clipping part, or the
//     tile's content is taller than its box, and there is no fade, "+N more"
//     or scroll to say so.
//  2e. empty: a list that fits its rows to the room (FitList) shows no row
//     while it has some: only its "+N more" line ("6 jobs") is drawn.
//  2f. over: on a board that fits its window (data-board), a tile's body runs
//     past its foot. There no fade excuses 2c, 2d or 2f: a tile ends on a
//     whole row or "+N more", and a sentence fits or is left out whole.
//  3b. small image: a picture or meal art drawn under 24px either way.
//  4. sideways: the document is wider than the window.
//  5. dock: scrolled to the end, the dock's box intersects the lowest tile.
//  6. dock out of the window: at the top, the middle and the end of the page
//     (or of the screen's own scroll area on the wall), the dock's box is not
//     fully inside the window. Checked at every width and again at two short
//     heights, 600 and 700.
//
// Then every check above (but the two short heights) runs again on whole
// windows: 16:9 at each of --heights and each of --sizes (width x height).
// On those wider than tall, where a board fits between the header and the dock:
//  7. sliced: at the top and at every place the board comes to rest as it
//     scrolls, a tile is partly under the dock, the window's bottom or the
//     edge of the board's room, cut inside one of its rows. A tile of two or
//     three rows cut on a row line (whole rows show) is listed apart, as
//     "runs past the fold". A tile taller than the room is left out.
//  8. unreachable: scrolled toward it as far as everything holding it goes,
//     a tile still starts below what shows.
//  7b. wall hides: on a window 1680 wide and 1000 high or more, a tile is
//     wholly below what shows. Rows below: on a smaller window, tiles are
//     wholly below what shows and none is cut at the fold, so nothing says
//     there is more.
//     On a board that fits its window (data-board) with its "+N more" control
//     drawn under it (data-more-rows), it is listed as a note, not a fault:
//     the board rests on whole rows and the control brings up the rest.
//  7c. foot under the dock: scrolled as far as the board goes, a tile's foot
//     is still under the dock, so it never shows whole.
//  9. header: the screen's header is taller than a fifth of the window.
// 10. a note, not a fault: a growing tile (isGrowing) takes more rows than
//     its size and pushes the board past its window.
//
// Not measured, so a clean report does not mean a page reads well:
//  - a part meant to scroll that ends on a whole line (Sunday reset's
//    columns): it is told only when a line crosses its edge;
//  - text overlapping other text inside one tile;
//  - a tile that is mostly empty, or a board that leaves the room half empty;
//  - contrast, and whether a word is cut short by a wrap rather than an ellipsis.
//  Look at the contact sheets for those.
import { mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { chromium } from '@playwright/test';

const flags = new Map();
const argv = process.argv.slice(2);
for (let i = 0; i < argv.length; i++) {
  const arg = argv[i];
  if (!arg.startsWith('--')) continue;
  const next = argv[i + 1];
  if (next === undefined || next.startsWith('--')) flags.set(arg.slice(2), 'true');
  else {
    flags.set(arg.slice(2), next);
    i++;
  }
}
const opt = (name, env, fallback) => flags.get(name) ?? process.env[env] ?? fallback;

const base = opt('url', 'LAYOUT_URL', '').replace(/\/$/, '');
const code = opt('code', 'ENROLL_CODE', '');
const pin = opt('pin', 'LAYOUT_PIN', '1234');
const outDir = opt('out', 'LAYOUT_OUT', 'layout-report');
const strict = flags.get('strict') === 'true';

/**
Throws when the page shows the app's error screen (ErrorBoundary) instead of
itself, so the page is listed as not drawn rather than counted as clean.
*/
async function mustRender(page) {
  if ((await page.locator('[role="alert"] h1', { hasText: 'This did not load' }).count()) > 0) {
    throw new Error('the page shows its error screen: This did not load');
  }
}
const widths = opt(
  'widths',
  'LAYOUT_WIDTHS',
  '2560,1920,1600,1440,1280,1100,1024,900,768,600,480,390',
)
  .split(',')
  .filter(Boolean)
  .map(Number);
const heights = opt('heights', 'LAYOUT_HEIGHTS', '600,700,800,900,1080,1440')
  .split(',')
  .filter(Boolean)
  .map(Number);
// Whole windows, width by height: the laptops, tablets and phones a board is looked at on.
const sizes = opt(
  'sizes',
  'LAYOUT_SIZES',
  '2560x1440,1920x1080,1680x1050,1440x900,1280x800,1200x900,1138x900,1024x768,1024x600,900x900,768x1024,600x900,480x900,390x844,320x700',
)
  .split(',')
  .filter(Boolean)
  .map((size) => size.split('x').map(Number));
const windows = [...heights.map((height) => [Math.round((height * 16) / 9), height]), ...sizes];
const fitsWindow = (width, height) => width > height && width >= 900 && height >= 560;
const heightFor = (width) => (width >= 1920 ? 1080 : width >= 1024 ? 800 : 844);
if (!base || !code) {
  console.error('usage: layoutReport.mjs --url <app url> --code <enroll code> [--strict]');
  process.exit(2);
}

// Runs in the page. Returns the faults it sees as { tile, fault } rows.
function measure() {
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
    const cued = (n) =>
      isFaded(n) ||
      [...n.querySelectorAll('[data-more]')].some((more) => shown(more) && isWholeIn(more, n));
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
    // A board that fits its window scrolls inside its own room: that to its end too.
    const holders = [];
    for (let n = tiles[0].parentElement; n && n !== scroller; n = n.parentElement) {
      if (/(auto|scroll)/.test(style(n).overflowY)) holders.push(n);
    }
    for (const el of holders) el.scrollTop = el.scrollHeight;
    const d = box(dock);
    const last = tiles.reduce((best, el) => (box(el).bottom > box(best).bottom ? el : best));
    const l = box(last);
    const across = Math.min(d.right, l.right) - Math.max(d.left, l.left);
    const down = Math.min(d.bottom, l.bottom) - Math.max(d.top, l.top);
    if (across > 2 && down > 2) {
      add(nameOf(last), `covered by the dock by ${px(down)}px at the end of the page`);
    }
    for (const el of holders) el.scrollTop = 0;
    if (scroller) scroller.scrollTop = 0;
    window.scrollTo(0, 0);
  }
  return { faults, tiles: tiles.length };
}

// Runs in the page. The dock's box must be fully inside the window wherever the page is scrolled.
function measureDock() {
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
async function measureFold() {
  const faults = [];
  const add = (tile, fault) => faults.push({ tile, fault });
  const box = (el) => el.getBoundingClientRect();
  const px = (n) => Math.round(n);
  const settle = () => new Promise((done) => setTimeout(done, 200));
  const tiles = [...document.querySelectorAll('[class*="_tile_"]')].filter(
    (el) => el.querySelector(':scope > *') && box(el).height > 0,
  );
  const nameOf = (tile) => {
    const text =
      (tile.innerText || '')
        .split('\n')
        .map((line) => line.trim())
        .find((line) => line && !/^\d+$/.test(line)) ?? '';
    return `#${tiles.indexOf(tile) + 1} ${text.slice(0, 40) || '(no text)'}`;
  };

  // 9. the header against the window
  const header = document.querySelector('[data-screen-header]');
  if (header) {
    const tall = box(header).height;
    if (tall > innerHeight / 5) {
      add('(header)', `header ${px(tall)}px is over a fifth of the ${innerHeight}px window`);
    }
  }
  if (tiles.length === 0) return { faults, notes: [], tiles: 0 };
  // Every board is measured, fitted to its window or not, so a page that
  // scrolls and a board that rests on whole rows are judged alike. A page of
  // tiles that is not a board (a gallery) scrolls freely and is left out.
  const board = document.querySelector('[data-board]');
  const boardGrid = document.querySelector('[data-fill]');
  if (!board && !boardGrid) return { faults, notes: [], tiles: tiles.length };

  // What scrolls the tiles: the board's room, a screen that scrolls, or the page.
  const scrolls = (el) => /(auto|scroll)/.test(getComputedStyle(el).overflowY);
  let scroller = document.scrollingElement;
  for (let n = tiles[0].parentElement; n && n !== document.body; n = n.parentElement) {
    if (scrolls(n) && n.scrollHeight > n.clientHeight + 1) {
      scroller = n;
      break;
    }
  }
  const room = board ?? boardGrid?.parentElement ?? null;
  const dock = document.querySelector('nav[aria-label="Screens"]');
  const edge = (el) => {
    const s = getComputedStyle(el);
    return {
      top: Number.parseFloat(s.paddingTop) || 0,
      bottom: Number.parseFloat(s.paddingBottom) || 0,
    };
  };
  const shows = () => {
    let top = 0;
    let bottom = innerHeight;
    if (dock) bottom = Math.min(bottom, box(dock).top);
    if (room && scrolls(room)) {
      const r = box(room);
      const pad = edge(room);
      top = Math.max(top, r.top + pad.top);
      bottom = Math.min(bottom, r.bottom - pad.bottom);
    }
    return { top, bottom };
  };
  // Is this line across a tile where one of its grid's rows ends? A tile of
  // two or three rows can run past the fold on a row line: whole rows show.
  const isRowLine = (tile, y) => {
    const grid = tile.parentElement;
    const s = getComputedStyle(grid);
    if (!/grid/.test(s.display)) return false;
    const gap = Number.parseFloat(s.rowGap) || 0;
    let at = box(grid).top + (Number.parseFloat(s.paddingTop) || 0);
    for (const track of s.gridTemplateRows.split(' ')) {
      at += Number.parseFloat(track) || 0;
      if (y >= at - 3 && y <= at + gap + 3) return true;
      at += gap;
    }
    return false;
  };
  const check = (where) => {
    const { top, bottom } = shows();
    for (const tile of tiles) {
      const r = box(tile);
      const isSeen = r.bottom > top + 2 && r.top < bottom - 2;
      const isWhole = r.top >= top - 2 && r.bottom <= bottom + 2;
      if (!isSeen || isWhole) continue;
      const seen = Math.min(r.bottom, bottom) - Math.max(r.top, top);
      const cut = r.bottom > bottom + 2 ? bottom : top;
      const by =
        dock && cut === bottom && Math.abs(bottom - box(dock).top) < 3 ? ' by the dock' : '';
      if (r.height > bottom - top + 2) {
        add(
          nameOf(tile),
          `taller than the room${by} ${where}: ${px(seen)} of ${px(r.height)}px show, never whole`,
        );
      } else if (isRowLine(tile, cut)) {
        add(
          nameOf(tile),
          `runs past the fold on a row line${by} ${where}: ${px(seen)} of ${px(r.height)}px show`,
        );
      } else {
        add(nameOf(tile), `sliced at rest${by} ${where}: ${px(seen)} of ${px(r.height)}px show`);
      }
    }
  };

  const wholeBelow = [];
  // The control under a board that scrolls (MoreRows): its "+N more", when it shows.
  const shownMore = () => {
    const more = [...document.querySelectorAll('[data-more-rows] button')].find(
      (button) => box(button).width > 0 && /^\+\d+ more$/.test(button.textContent.trim()),
    );
    return more ? more.textContent.trim() : '';
  };
  // 7b. rows below with no cue: at the top, tiles wholly under what shows
  // while every tile that shows is whole, so the fold falls on a gap and
  // nothing says there is more. On a wall (1680 wide and 1000 high or more),
  // which nobody scrolls, any tile under what shows is a fault.
  const below = () => {
    const { top, bottom } = shows();
    const under = tiles.filter((t) => box(t).top >= bottom - 2);
    // A room that fades at its foot, with a tile showing in that strip, says so.
    const foot = room ? box(room).bottom : bottom;
    const isFaded = !!room && getComputedStyle(room).maskImage !== 'none';
    const isPeeking =
      isFaded && tiles.some((t) => box(t).top >= bottom - 2 && box(t).top < foot - 8);
    const isCutAtFold =
      isPeeking ||
      tiles.some(
        (t) => box(t).top < bottom - 2 && box(t).bottom > bottom + 2 && box(t).top >= top - 2,
      );
    return { under, isCutAtFold };
  };
  scroller.scrollTo(0, 0);
  await settle();
  {
    const { under, isCutAtFold } = below();
    const isWall = innerWidth >= 1680 && innerHeight >= 1000;
    if (under.length > 0 && isWall) {
      add(
        '(board)',
        `wall hides ${under.length} tiles below the room: ${under.map(nameOf).join(', ').slice(0, 80)}`,
      );
    } else if (under.length > 0 && !isCutAtFold && shownMore()) {
      // A board that fits its window rests on whole rows and shows no part of
      // the next one; its "+N more" under the room says so and brings them up.
      wholeBelow.push({
        tile: '(board)',
        note: `${under.length} tiles in whole rows below, under "${shownMore()}"`,
      });
    } else if (under.length > 0 && !isCutAtFold) {
      add('(board)', `rows below with no cue: ${under.length} tiles under a whole-row fold`);
    }
  }

  // 7. sliced at the top and wherever it comes to rest
  check('at the top');
  for (let step = 0; step < 40; step++) {
    const before = scroller.scrollTop;
    const { top, bottom } = shows();
    scroller.scrollBy(0, Math.max(1, bottom - top - 4));
    await settle();
    if (scroller.scrollTop <= before) break;
    check(`scrolled ${px(scroller.scrollTop)}px`);
  }

  // 7c. foot under the dock: scrolled as far as the board goes, a tile whose
  // foot is still under the dock never shows whole.
  if (dock) {
    scroller.scrollTo(0, scroller.scrollHeight);
    await settle();
    const lid = box(dock).top;
    for (const tile of tiles) {
      const r = box(tile);
      if (r.top < lid - 2 && r.bottom > lid + 2) {
        add(nameOf(tile), `foot under the dock at the end: ${px(r.bottom - lid)}px never show`);
      }
    }
  }

  // 8. unreachable: scrolled as far toward it as everything holding it goes,
  // a tile that still starts below what shows
  // Snapping decides where a board rests, not what it can reach: off while this looks.
  const free = document.createElement('style');
  free.textContent = '* { scroll-snap-type: none !important; }';
  document.head.append(free);
  for (const tile of tiles) {
    tile.scrollIntoView({ block: 'end' });
    await settle();
    const { bottom } = shows();
    const r = box(tile);
    if (r.top > bottom - 2) {
      add(nameOf(tile), `unreachable: ${px(r.top - bottom)}px below what shows`);
    }
  }
  free.remove();
  scroller.scrollTo(0, 0);

  // 10. a note, not a fault: a growing tile (data-grows) that takes more rows
  // than its size, so the board no longer fits its window.
  const notes = [...wholeBelow];
  const grid = room?.querySelector('[data-fitted]');
  if (grid && room.scrollHeight > room.clientHeight + 1) {
    const fit = Number.parseFloat(grid.style.getPropertyValue('--row-fit')) || 0;
    const gap = Number.parseFloat(getComputedStyle(grid).rowGap) || 0;
    for (const tile of grid.querySelectorAll(':scope > [data-grows]')) {
      const rows = Math.max(1, Number(getComputedStyle(tile).getPropertyValue('--tile-rows')) || 1);
      if (fit > 0 && box(tile).height > fit * rows + gap * (rows - 1) + 2) {
        notes.push({
          tile: nameOf(tile),
          note: `grows past its size to ${px(box(tile).height)}px`,
        });
      }
    }
  }
  return { faults, notes, tiles: tiles.length };
}

const rows = [];
const notes = [];
const pagesSeen = [];
const errors = [];

async function pagesFor(request) {
  const given = flags.get('pages');
  const people = await (await request.get(`${base}/api/v1/people`)).json();
  const parent = people.people.find((p) => p.role === 'parent');
  const kid = people.people.find((p) => p.role === 'kid');
  const personId = String(parent?.id ?? people.people[0]?.id ?? 1);
  const list = [];
  if (given) list.push(...given.split(','));
  else {
    const modules = await (await request.get(`${base}/api/v1/modules`)).json();
    for (const m of modules.modules) {
      if (!m.isEnabled) continue;
      for (const p of m.pages) list.push(p);
    }
    for (const person of [parent, kid]) if (person) list.push(`/me/${person.id}`);
  }
  const out = new Set();
  for (const raw of list) {
    const path = raw
      .replace('/:personId?', `/${personId}`)
      .replace(':personId', personId)
      .replace(/\/\*$/, '')
      .replace(/\/:\w+\??/g, '');
    out.add(path || '/');
  }
  out.add(`/goals/${personId}`);
  return [...out];
}

const browser = await chromium.launch();

// The report checks itself before it measures anything: a clamp marked
// whole-on-tap counts as cut outside something pressable and is left out
// inside a button or a pressable tile. A mark is only a module's word, so the
// report, not the mark, decides where it holds.
{
  const clamp =
    'style="display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden;width:120px;font:16px/20px sans-serif;margin:0;text-align:left"';
  const words = 'Captain Biscuit and the Moon Boat sail past the lighthouse at night';
  const tile = (id, inner, extra = '') =>
    `<div class="t_tile_1${extra}" style="width:300px;height:200px"><div><p>${id}</p>${inner}</div></div>`;
  const page = await browser.newPage();
  await page.setContent(
    [
      tile('plain', `<p data-whole-on-tap ${clamp}>${words}</p>`),
      tile('button', `<button><p data-whole-on-tap ${clamp}>${words}</p></button>`),
      tile('pressable', `<p data-whole-on-tap ${clamp}>${words}</p>`, ' t_pressable_1'),
      tile('unmarked', `<button><p ${clamp}>${words}</p></button>`),
    ].join(''),
  );
  const { faults } = await page.evaluate(measure);
  await page.close();
  const cut = (id) => faults.some((f) => f.tile.includes(id) && f.fault.startsWith('truncated'));
  const expected = { plain: true, button: false, pressable: false, unmarked: true };
  const wrong = Object.entries(expected).filter(([id, isCut]) => cut(id) !== isCut);
  if (wrong.length > 0) {
    console.error(
      `the report's own check of whole-on-tap failed: ${wrong.map(([id, isCut]) => `${id} should ${isCut ? '' : 'not '}count as cut`).join('; ')}`,
    );
    await browser.close();
    process.exit(2);
  }
}
// And a fade says rows wholly past it are there, never that a line may be
// cut: a line cut under a fade counts, rows wholly under it do not, and a
// line cut at the edge of a part that scrolls is reached by scrolling, along
// the axis it scrolls only. A scroll box is excused only inside its tile.
{
  const line = (height) =>
    `<p style="height:${height}px;margin:0;font:16px/20px sans-serif">A row of words</p>`;
  const part = (overflow, mask, height) =>
    `<div style="height:50px;overflow:${overflow};${mask ? 'mask-image:linear-gradient(black 60%, transparent)' : ''}">${line(height)}${line(height)}${line(height)}</div>`;
  const tile = (id, inner) =>
    `<div class="t_tile_1" style="width:300px;height:200px"><div><p>${id}</p>${inner}</div></div>`;
  const page = await browser.newPage();
  await page.setContent(
    [
      tile('fadecut', part('hidden', true, 30)),
      tile('fadewhole', part('hidden', true, 25)),
      tile('scrollcut', part('auto', false, 30)),
      tile('plaincut', part('hidden', false, 30)),
      tile('sidecut', part('auto hidden', false, 30)),
      // Its wrapper is the tile's height, so only the scroll box spills.
      `<div class="t_tile_1" style="width:300px;height:200px"><div style="height:200px"><p>scrollout</p>` +
        `<div style="height:400px;overflow:auto">${line(150)}${line(150)}${line(150)}</div></div></div>`,
      tile(
        'scrollin',
        `<div style="height:100px;overflow:auto">${line(30)}${line(30)}${line(30)}${line(30)}${line(30)}</div>`,
      ),
    ].join(''),
  );
  const { faults } = await page.evaluate(measure);
  await page.close();
  const has = (id, kind) => faults.some((f) => f.tile.includes(id) && f.fault.startsWith(kind));
  const expected = [
    ['fadecut', 'sliced', true],
    ['fadewhole', 'sliced', false],
    ['fadewhole', 'hidden', false],
    ['scrollcut', 'sliced', false],
    ['plaincut', 'sliced', true],
    // Scrolls sideways only: the rows cut at its foot cannot be scrolled to.
    ['sidecut', 'sliced', true],
    // A scroll box taller than its tile is cut, and so is what is in it.
    ['scrollout', 'spills', true],
    // A scroll box inside its tile: what is past its edges is reached.
    ['scrollin', 'spills', false],
    ['scrollin', 'sliced', false],
    ['scrollin', 'hidden', false],
  ];
  const wrong = expected.filter(([id, kind, isThere]) => has(id, kind) !== isThere);
  if (wrong.length > 0) {
    console.error(
      `the report's own check of fades failed: ${wrong.map(([id, kind, isThere]) => `${id} should ${isThere ? '' : 'not '}count as ${kind}`).join('; ')}`,
    );
    await browser.close();
    process.exit(2);
  }
}
// And a fitted board that cannot scroll a tile's foot out from under the
// dock says so (7c); a tile wholly above the dock does not.
{
  const page = await browser.newPage({ viewport: { width: 1000, height: 700 } });
  await page.setContent(
    `<body style="margin:0;overflow:hidden"><div data-fitted data-board style="height:700px">` +
      `<div class="t_tile_1" style="position:absolute;top:0;height:300px;width:400px"><div><p>above</p></div></div>` +
      `<div class="t_tile_1" style="position:absolute;top:400px;height:280px;width:400px"><div><p>under</p></div></div>` +
      `</div><nav aria-label="Screens" style="position:fixed;left:0;right:0;bottom:0;height:100px"></nav></body>`,
  );
  const { faults } = await page.evaluate(measureFold);
  await page.close();
  const has = (id) =>
    faults.some((f) => f.tile.includes(id) && f.fault.startsWith('foot under the dock'));
  if (!has('under') || has('above')) {
    console.error(
      `the report's own check of the dock failed: "under" should${has('under') ? '' : ' (it does not)'} and "above" should not${has('above') ? ' (it does)' : ''} count as a foot under the dock`,
    );
    await browser.close();
    process.exit(2);
  }
}
try {
  const seedContext = await browser.newContext();
  const enrolled = await seedContext.request.post(`${base}/api/v1/session/device`, {
    data: { token: code },
  });
  if (!enrolled.ok()) throw new Error(`the enroll code was refused (${enrolled.status()})`);
  const signedIn = await seedContext.request.post(`${base}/api/v1/session/pin`, { data: { pin } });
  if (!signedIn.ok()) throw new Error(`the parent PIN was refused (${signedIn.status()})`);
  const state = await seedContext.storageState();
  let pages = await pagesFor(seedContext.request);
  // Admin's sections are the links its own nav draws.
  if (!flags.get('pages')) {
    const probe = await browser.newContext({
      storageState: state,
      viewport: { width: 1920, height: 1080 },
    });
    const page = await probe.newPage();
    await page.goto(`${base}/admin/people`, { waitUntil: 'networkidle' });
    const sections = await page.$$eval('a[href^="/admin/"]', (links) =>
      links.map((a) => a.getAttribute('href')),
    );
    pages = [...new Set([...pages.filter((p) => p !== '/admin'), '/admin/people', ...sections])];
    await probe.close();
  }
  pagesSeen.push(...pages);
  console.error(
    `${pages.length} pages x ${widths.length} widths and ${windows.length} whole windows`,
  );

  for (const width of widths) {
    const context = await browser.newContext({
      storageState: state,
      viewport: { width, height: heightFor(width) },
      ...(width <= 600 ? { hasTouch: true } : {}),
    });
    const page = await context.newPage();
    for (const path of pages) {
      try {
        await page.goto(`${base}${path}`, { waitUntil: 'networkidle', timeout: 20000 });
        await page.waitForTimeout(1000);
        await mustRender(page);
        // Two frames more, so what is measured is what was laid out after the last change.
        await page.evaluate(
          () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))),
        );
        const found = await page.evaluate(measure);
        for (const f of await page.evaluate(measureDock)) found.faults.push(f);
        if (found.tiles === 0) {
          // A page with no tiles can still scroll sideways.
          const sideways = found.faults.filter((f) => f.tile === '(page)');
          for (const f of sideways) rows.push({ page: path, width, ...f });
        }
        for (const f of found.faults) rows.push({ page: path, width, ...f });
      } catch (error) {
        errors.push({ page: path, width, error: String(error).split('\n')[0] });
      }
    }
    await context.close();
    // The dock again at two short heights.
    for (const height of [600, 700]) {
      const short = await browser.newContext({
        storageState: state,
        viewport: { width, height },
        ...(width <= 600 ? { hasTouch: true } : {}),
      });
      const shortPage = await short.newPage();
      for (const path of pages) {
        try {
          await shortPage.goto(`${base}${path}`, { waitUntil: 'networkidle', timeout: 20000 });
          await shortPage.waitForTimeout(300);
          await mustRender(shortPage);
          for (const f of await shortPage.evaluate(measureDock)) {
            rows.push({ page: path, width, ...f, fault: `${f.fault} (height ${height})` });
          }
        } catch (error) {
          errors.push({ page: path, width, error: String(error).split('\n')[0] });
        }
      }
      await short.close();
    }
  }

  // Whole windows: the 16:9 ones at each height, then each of --sizes. Every
  // check runs; the fold checks only where a board fits its window.
  for (const [width, height] of windows) {
    const context = await browser.newContext({
      storageState: state,
      viewport: { width, height },
      ...(width <= 600 ? { hasTouch: true } : {}),
    });
    const page = await context.newPage();
    for (const path of pages) {
      try {
        await page.goto(`${base}${path}`, { waitUntil: 'networkidle', timeout: 20000 });
        await page.waitForTimeout(1000);
        await mustRender(page);
        // Two frames more, so what is measured is what was laid out after the last change.
        await page.evaluate(
          () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))),
        );
        // A tile's own content cut by its edge at rest is a fault here too.
        const found = await page.evaluate(measure);
        for (const f of await page.evaluate(measureDock)) found.faults.push(f);
        if (fitsWindow(width, height)) {
          const fold = await page.evaluate(measureFold);
          for (const f of fold.faults) found.faults.push(f);
          for (const n of fold.notes ?? [])
            notes.push({ page: path, width: `${width}x${height}`, ...n });
        }
        for (const f of found.faults) rows.push({ page: path, width: `${width}x${height}`, ...f });
      } catch (error) {
        errors.push({
          page: path,
          width: `${width}x${height}`,
          error: String(error).split('\n')[0],
        });
      }
    }
    await context.close();
  }
} finally {
  await browser.close();
}

// Drop repeats (a no-tile page's sideways row is added above and below).
const unique = [
  ...new Map(rows.map((r) => [`${r.page}|${r.width}|${r.tile}|${r.fault}`, r])).values(),
];
// The kind of a fault, by how its line starts; the first that matches.
const kinds = [
  ['overlaps', 'overlap'],
  ['spills', 'cut or spill'],
  ['cut', 'cut or spill'],
  ['truncated', 'truncated'],
  ['image under', 'small image'],
  ['scrolls sideways', 'sideways'],
  ['sliced at rest', 'sliced'],
  ['sliced:', 'sliced in a tile'],
  ['hidden:', 'hidden in a tile'],
  ['empty:', 'empty list'],
  ['foot under the dock', 'foot under the dock'],
  ['wall hides', 'wall hides'],
  ['rows below', 'rows below'],
  ['runs past the fold', 'runs past on a row line'],
  ['taller than the room', 'taller than the room'],
  ['unreachable', 'unreachable'],
  ['header', 'header'],
];
const kindOf = (fault) => kinds.find(([start]) => fault.startsWith(start))?.[1] ?? 'dock';
const byKind = {};
const byWidth = {};
for (const r of unique) {
  byKind[kindOf(r.fault)] = (byKind[kindOf(r.fault)] ?? 0) + 1;
  byWidth[r.width] = (byWidth[r.width] ?? 0) + 1;
}
// Faults by page and size: the table a change is judged by, cell by cell.
const columns = [...widths.map(String), ...new Set(windows.map(([w, h]) => `${w}x${h}`))];
const byCell = {};
for (const r of unique) {
  byCell[r.page] ??= {};
  byCell[r.page][r.width] = (byCell[r.page][r.width] ?? 0) + 1;
}
const report = {
  base,
  byCell,
  widths,
  heights,
  sizes: sizes.map(([w, h]) => `${w}x${h}`),
  pages: pagesSeen,
  total: unique.length,
  byKind,
  byWidth,
  errors,
  notes,
  rows: unique,
};
mkdirSync(outDir, { recursive: true });
writeFileSync(join(outDir, 'report.json'), `${JSON.stringify(report, null, 2)}\n`);

// The readable table, worst first: pages with the most faults, narrow widths first.
const cell = (s, n) => (s.length > n ? `${s.slice(0, n - 1)}~` : s.padEnd(n));
const lines = [
  `${unique.length} faults on ${pagesSeen.length} pages at ${widths.length} widths and ${
    new Set(windows.map(([w, h]) => `${w}x${h}`)).size
  } whole windows`,
  `by kind: ${
    Object.entries(byKind)
      .map(([k, v]) => `${k} ${v}`)
      .join(', ') || 'none'
  }`,
  ...(widths.length > 0
    ? [`by width: ${widths.map((w) => `${w}:${byWidth[w] ?? 0}`).join(' ')}`]
    : []),
  `whole windows: ${[...new Set(windows.map(([w, h]) => `${w}x${h}`))]
    .map((w) => `${w}:${byWidth[w] ?? 0}`)
    .join(' ')}`,
  ...(errors.length ? [`pages that did not load: ${errors.length}`] : []),
  ...(notes.length
    ? [
        `notes (not faults): ${notes.length}`,
        ...notes.map((n) => `  ${n.page} ${n.width} ${n.tile}: ${n.note}`),
      ]
    : []),
  '',
  'by page and size:',
  `${cell('page', 22)} ${columns.map((c) => cell(c, 10)).join('')}`,
  ...pagesSeen.map(
    (page) =>
      `${cell(page, 22)} ${columns.map((c) => cell(String(byCell[page]?.[c] ?? 0), 10)).join('')}`,
  ),
  '',
  `${cell('page', 22)} ${cell('width', 5)} ${cell('tile', 34)} fault`,
  ...unique.map(
    (r) => `${cell(r.page, 22)} ${cell(String(r.width), 5)} ${cell(r.tile, 34)} ${r.fault}`,
  ),
];
writeFileSync(join(outDir, 'report.txt'), `${lines.join('\n')}\n`);
const tableAt = lines.indexOf('by page and size:');
console.log(lines.slice(0, tableAt + pagesSeen.length + 2).join('\n'));
console.log(`report: ${join(outDir, 'report.json')} and report.txt`);
if (errors.length > 0) {
  // A page that did not draw has no faults to count: never report it as clean.
  console.error(`\nFAILED: ${errors.length} page loads did not draw the page:`);
  for (const e of errors) console.error(`  ${e.page} ${e.width}: ${e.error}`);
  process.exit(1);
}
if (strict && unique.length > 0) process.exit(1);
