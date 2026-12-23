// Renders the #405 option frames and composes one sheet per question per size.
// Serve web/ on 127.0.0.1:8507 first (python3 -m http.server 8507 --bind 127.0.0.1).
// Usage: node mockups/people/shoot.cjs  (from web/)
const fs = require('fs');
const path = require('path');
const { chromium } = require('../../node_modules/@playwright/test');

const ROOT = 'http://127.0.0.1:8507/mockups/people/screen.html?';
const OUT = '/tmp/claude-1000/design-people/';
const FR = OUT + 'frames/';
const BEFORE = OUT + 'before/';
const WALK = OUT + 'walk/';
fs.mkdirSync(FR, { recursive: true });

const SIZES = [
  [1440, 900],
  [2560, 1440],
  [1024, 768],
  [390, 844],
];

const Q = {
  dock: {
    title: 'W4. The dock when someone is here: faces are the way to each page',
    caps: {
      a: 'A. Faces are the pages. Pages and My page go; your own face is your page.',
      b: 'B. You sit apart: your face and Done at the end; the other faces go to their pages.',
    },
    pick: 'a',
    why: 'Pick A: faces never move, it has the fewest parts, and the kids already know their face.',
    frames: (o) => [
      { label: "Alex is here, on Fi's page", q: `q=dock&opt=${o}&who=alex&page=fi` },
      { label: 'Dock: nobody here', q: `q=dock&opt=${o}&who=none&page=chores`, crop: 'dock' },
      { label: 'Dock: Alex here', q: `q=dock&opt=${o}&who=alex&page=chores`, crop: 'dock' },
      { label: 'Dock: Wren here', q: `q=dock&opt=${o}&who=wren&page=chores`, crop: 'dock' },
      { label: "Wren taps Jo: Jo's PIN", q: `q=dock&opt=${o}&who=wren&page=chores&pin=Jo` },
    ],
    before: (s) => [
      {
        label: 'Now: Alex here (Pages, My page, Done)',
        file: s === '1440x900' ? WALK + '02-today-alex.png' : BEFORE + `chores-alex-${s}.png`,
      },
      {
        label: "Now: Pages lists each person's page and the links that do not fit",
        file: s === '1440x900' ? WALK + '03-pages-open.png' : BEFORE + `pages-alex-${s}.png`,
      },
      {
        label: 'Now: Alex taps Fi: acting for Fi, stays on Today, dashed ring',
        file: s === '1440x900' ? WALK + '04-tap-fi-face-as-alex.png' : null,
      },
      { label: 'Now: nobody here', file: BEFORE + `nobody-${s}.png` },
    ],
  },
  add: {
    title: 'W1 and W2. Add a job from the main screen',
    caps: {
      a: 'A. A small + on each jobs tile and on Up for grabs; the name opens their page.',
      b: 'B. The name opens a short profile with Add job; the + is only on Up for grabs.',
    },
    pick: 'a',
    why: 'Pick A: one tap to the form, and a name does the same thing everywhere (opens that page).',
    frames: (o) => [
      { label: 'Alex is here', q: `q=add&opt=${o}&who=alex&page=chores&nodock=` },
      o === 'a'
        ? { label: 'Tap + on Fi', q: `q=add&opt=a&who=alex&page=chores&dialog=add:Fi` }
        : { label: "Tap Fi's name", q: `q=add&opt=b&who=alex&page=chores&dialog=sheet:Fi` },
      {
        label: 'Tap + on Up for grabs',
        q: `q=add&opt=${o}&who=alex&page=chores&dialog=add:Anyone`,
      },
      { label: 'Wren is here: no +', q: `q=add&opt=${o}&who=wren&page=chores` },
    ],
    before: (s) => [
      {
        label: 'Now: no add on the main screen; tapping a name does nothing',
        file:
          s === '1440x900' ? WALK + '06-tap-fi-name-on-tile.png' : BEFORE + `chores-alex-${s}.png`,
      },
      {
        label: 'Now: Up for grabs opened full',
        file: s === '1440x900' ? WALK + '07-grabs-expand.png' : null,
      },
    ],
  },
  dinner: {
    title: "W6. The dinner card's marks: who cooks, time, Start by 9 am, Buy buns",
    caps: {
      a: 'A. One chip size: face and name, time, then coral to-dos, all 28px.',
      b: 'B. Words, not chips: icons and text one size on one baseline; to-dos in coral.',
    },
    pick: 'b',
    why: 'Pick B: quietest, wraps like text where the card is tight, and nothing is louder than the dish.',
    frames: (o) => [
      { label: 'Meals', q: `q=dinner&opt=${o}&page=meals&who=alex&rules=0` },
      {
        label: 'Cards at full size',
        q: `q=dinner&opt=${o}&page=meals&who=alex&rules=0`,
        crop: 'week',
      },
      {
        label: 'Dinner tonight at full size',
        q: `q=dinner&opt=${o}&page=meals&who=alex&rules=0`,
        crop: 'tonight',
      },
      {
        label: 'Tight: cards on a 1200 wide screen',
        q: `q=dinner&opt=${o}&page=meals&who=alex&rules=0`,
        crop: 'week',
        vw: 1200,
        vh: 900,
      },
    ],
    before: (s) => [
      {
        label: 'Now: Meals',
        file:
          s === '1440x900' ? WALK + '11-meals-tap-start-by.png' : BEFORE + `meals-alex-${s}.png`,
      },
      { label: 'Now: tight, 1024 wide', file: BEFORE + 'meals-alex-1024x768.png' },
      {
        label: 'Now: Dinner tonight',
        file: s === '1440x900' ? WALK + '02-today-alex.png' : BEFORE + `today-alex-${s}.png`,
      },
    ],
  },
};

async function frame(page, f, w0, h0, name) {
  const w = f.vw ?? w0,
    h = f.vh ?? h0;
  await page.setViewportSize({ width: w, height: h });
  await page.goto(ROOT + f.q);
  await page.waitForTimeout(250);
  const file = FR + name + '.png';
  if (!f.crop) {
    await page.screenshot({ path: file });
  } else {
    const sel = { dock: '.dock', week: '.week', tonight: '.tile.dark' }[f.crop];
    const box = await page.locator(sel).first().boundingBox();
    let clip = {
      x: box.x - 4,
      y: box.y - (f.crop === 'dock' ? (w < 700 ? 50 : 34) : 6),
      width: box.width + 8,
      height: box.height + (f.crop === 'dock' ? (w < 700 ? 56 : 40) : 12),
    };
    if (f.crop === 'dock' && w > 700) {
      // the right part of the dock, where the faces are
      const keep = Math.min(box.width, w >= 1920 ? 1150 : 760);
      clip = { ...clip, x: box.x + box.width - keep - 4, width: keep + 8 };
    }
    if (f.crop === 'week' && w > 700 && !f.vw)
      clip = { ...clip, width: Math.min(clip.width, w >= 1920 ? 1300 : 900) };
    clip.y = Math.max(0, clip.y);
    await page.screenshot({ path: file, clip });
  }
  return file;
}

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;');
function sheetHtml(q, s, beforeList, cols, theme) {
  const isPhone = s.startsWith('390');
  const col = (
    title,
    items,
    rec,
  ) => `<div class="col ${rec ? 'rec' : ''}"><h2>${esc(title)}${rec ? ' <span class="pickmark">Recommended</span>' : ''}</h2>
    <div class="grid ${isPhone ? 'phone' : ''}">${items
      .filter((x) => x.file && fs.existsSync(x.file))
      .map(
        (x) =>
          `<figure class="${x.crop ? 'crop' : ''}"><figcaption>${esc(x.label)}</figcaption><img src="file://${x.file}"></figure>`,
      )
      .join('')}</div></div>`;
  return `<!doctype html><html><head><meta charset="utf-8"><style>
    @font-face { font-family: Nunito; src: url('file://${path.resolve(__dirname, '../../node_modules/@fontsource-variable/nunito/files/nunito-latin-wght-normal.woff2')}'); font-weight: 200 1000; }
    body { margin: 0; padding: 28px; background: #fff; font-family: Nunito, sans-serif; color: #1d1d27; width: max-content; }
    h1 { margin: 0 0 4px; font-size: 30px; } .sub { font-size: 18px; margin-bottom: 18px; color: #4a4a5a; }
    .row { display: flex; gap: 28px; align-items: flex-start; }
    .col { width: ${isPhone ? 900 : 860}px; padding: 14px; border-radius: 16px; background: #f6f6f8; }
    .col.rec { background: #eef1ff; outline: 2px solid #5c7cfa; }
    .col h2 { font-size: 20px; margin: 0 0 12px; line-height: 1.3; }
    .pickmark { font-size: 13px; background: #5c7cfa; color: #fff; padding: 2px 8px; border-radius: 99px; vertical-align: middle; }
    .grid { display: flex; flex-direction: column; gap: 14px; }
    .grid.phone { flex-direction: row; flex-wrap: wrap; }
    .grid.phone figure { width: 280px; } .grid.phone figure.crop { width: 100%; }
    figure { margin: 0; } figcaption { font-size: 15px; font-weight: 700; margin-bottom: 4px; }
    img { max-width: 100%; display: block; border: 1px solid #c8c8d0; border-radius: 6px; }
    figure.crop img { max-width: 100%; }
  </style></head><body><h1>${esc(q.title)} · ${s}${theme ? ' · Christmas' : ''}</h1><div class="sub">${esc(q.why)}</div>
  <div class="row">${beforeList ? col('Now', beforeList, false) : ''}${cols.map((c) => col(c.cap, c.items, c.rec)).join('')}</div></body></html>`;
}

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage();
  const only = process.argv[2];
  const jobs = [];
  for (const [w, h] of SIZES) for (const key of Object.keys(Q)) jobs.push({ w, h, key });
  jobs.push({ w: 1440, h: 900, key: 'dock', theme: 'christmas' });
  jobs.push({ w: 1440, h: 900, key: 'dinner', theme: 'christmas' });
  for (const { w, h, key, theme } of jobs) {
    if (only && !`${key}-${w}`.startsWith(only)) continue;
    const q = Q[key];
    const s = `${w}x${h}`;
    const cols = [];
    for (const o of ['a', 'b']) {
      const items = [];
      let i = 0;
      for (const f of q.frames(o)) {
        const ff = theme ? { ...f, q: f.q + '&theme=christmas' } : f;
        const file = await frame(page, ff, w, h, `${key}-${s}${theme ? '-xmas' : ''}-${o}-${i++}`);
        items.push({ ...f, file });
      }
      cols.push({ cap: q.caps[o], items, rec: q.pick === o });
    }
    const html = sheetHtml(
      q,
      s,
      theme ? null : q.before(s),
      theme ? cols.filter((c) => c.rec) : cols,
      theme,
    );
    const htmlFile = FR + `sheet-${key}-${s}${theme ? '-xmas' : ''}.html`;
    fs.writeFileSync(htmlFile, html);
    await page.setViewportSize({ width: 1200, height: 800 });
    await page.goto('file://' + htmlFile);
    await page.waitForTimeout(400);
    const out = OUT + `${key}-${s}${theme ? '-christmas' : ''}.png`;
    await page.screenshot({ path: out, fullPage: true });
    console.log(out);
  }
  await browser.close();
})();
