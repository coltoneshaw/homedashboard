// Renders every calendar mockup at each size and lays them out as one sheet
// per question. Run from web/: node mockups/calendar/shoot.mjs <out dir> <before dir>
import { mkdirSync } from 'node:fs';
import { chromium } from '@playwright/test';

const [
  ,
  ,
  OUT = '/tmp/claude-1000/design-calendar',
  BEFORE = '/tmp/claude-1000/design-calendar/walk',
] = process.argv;
const HERE = new URL('.', import.meta.url).pathname;
const PARTS = `${OUT}/parts`;
mkdirSync(PARTS, { recursive: true });

const SIZES = [
  [1440, 900],
  [2560, 1440],
  [1024, 768],
  [390, 844],
];
const RULE = 'Options are drawn on the calmer tile from question 4, option A.';

const QUESTIONS = [
  {
    id: 'q1-now-line',
    title: "1. The time now on Everyone's day (W9)",
    before: 'board',
    a: ['q=now&opt=a', 'A: red line, red time', 'the red already kept for "now" in the tokens'],
    b: ['q=now&opt=b', 'B: dark line, time in a dark pill', 'the color of the words'],
    pick: 'Pick B: red on the wall says "it failed" everywhere else, and a dark hairline still reads across the room. Past hours go quieter in both.',
  },
  {
    id: 'q2-week-agenda',
    title: '2. Expanding This week opens the week (W10, W14)',
    before: 'sheet',
    a: [
      'view=agenda&opt=a',
      'A: month beside a list of the seven days',
      'dates marked, the week shaded',
    ],
    b: ['view=agenda&opt=b', 'B: month above seven columns', 'like the tile, bigger'],
    pick: 'Pick A: a list reads the whole week top to bottom, long titles fit, and it stacks the same on a phone.',
  },
  {
    id: 'q3-month-events',
    title: '3. This month: white events, a dot for each person (W11)',
    before: 'month',
    a: ['q=month&opt=a', 'A: white chips with dots', 'a quiet edge around each event'],
    b: ['q=month&opt=b', 'B: plain lines with dots', 'no box, like This week'],
    pick: 'Pick A: in a narrow day each event stays its own target. In both, what does not fit is "+N more" on the day\'s number line, everyone is one yellow dot, and dates are pale yellow.',
  },
  {
    id: 'q4-tile-tone',
    title: "4. A calmer tile for This month and Everyone's day (W12)",
    before: 'board',
    a: ['q=tone&opt=a', 'A: family-quiet, the palest yellow', 'a theme token, darker in dark mode'],
    b: [
      'q=tone&opt=b',
      'B: white tile, a yellow dot by the name',
      'the family color only as a mark',
    ],
    pick: 'Pick A: the tile still says "the whole family" at a glance, without the shout. New token: familyQuiet (sun[0] light, a sun tint on the surface dark).',
    extra: [[1440, 900, 'q=tone&opt=a&scheme=dark', 'A in dark mode']],
  },
  {
    id: 'q5-add-place',
    title: '5. Where Add event lives (W13)',
    before: 'board',
    a: [
      'q=add&opt=a',
      'A: + on each tile head; tap an empty hour or day',
      'the form opens with it filled in',
    ],
    b: ['q=add&opt=b', 'B: + on each tile head and in every day and lane', 'drawn everywhere'],
    pick: 'Pick A: one small + per tile, and the empty space itself is the big target. Only a signed-in parent sees the +; a parent not signed in is asked for a PIN first.',
  },
  {
    id: 'q6-week-dates',
    title: '6. Dates that matter on the This week tile (W14)',
    before: 'board',
    a: ['q=weektile&opt=a', 'A: pale yellow band at the top of the day', 'icon and name'],
    b: ['q=weektile&opt=b', 'B: icon on the day, name in bold', 'no fill'],
    pick: 'Pick A: birthdays and holidays stand out from across the room, and the agenda and month use the same band.',
  },
];

const FORM = {
  id: 'q7-add-form',
  title: '7. Add event, the event, and removing it (W13)',
  before: 'event',
  panels: [
    [
      'view=form&v=add',
      'Add event',
      'from a tapped day; Calendar lists only calendars we can write, last one remembered',
    ],
    ['view=form&v=readonly', 'Google read-only', 'one line and Reconnect, to Admin, Integrations'],
    ['view=form&v=event', 'An event, for a parent', 'Edit opens the same form'],
    ['view=form&v=delete', 'Delete a repeating event', 'this one or all'],
  ],
};

const b = await chromium.launch();
const errors = [];

async function render(qs, w, h, file) {
  const p = await b.newPage({ viewport: { width: w, height: h } });
  p.on('pageerror', (e) => errors.push(`${qs}: ${e.message}`));
  await p.goto(`file://${HERE}mock.html?${qs}`);
  await p.waitForSelector('body[data-ready="1"]', { state: 'attached' });
  await p.waitForTimeout(250);
  // A dialog covers the screen it opens on, so it is shot at the screen's size.
  if (qs.startsWith('view=form') && w > 600) {
    // On a wide screen the sheet shows the dialog itself, with a little of the screen around it.
    const d = await p.locator('.dialog').boundingBox();
    const m = 40;
    await p.screenshot({
      path: file,
      clip: { x: d.x - m, y: d.y - m, width: d.width + 2 * m, height: d.height + 2 * m },
    });
  } else {
    await p.screenshot({ path: file, fullPage: !qs.startsWith('view=form') });
  }
  await p.close();
  return file;
}

async function sheet(cfg, file) {
  const p = await b.newPage({ viewport: { width: 1200, height: 800 } });
  await p.goto(`file://${HERE}sheet.html#${encodeURIComponent(JSON.stringify(cfg))}`);
  await p.waitForTimeout(600);
  const box = await p.locator('body').boundingBox();
  await p.setViewportSize({ width: Math.ceil(box.width), height: Math.ceil(box.height) });
  await p.screenshot({ path: file, fullPage: true });
  await p.close();
}

const made = [];
for (const [w, h] of SIZES) {
  const size = `${w}x${h}`;
  const panelW = w <= 600 ? 390 : 900;
  for (const qn of QUESTIONS) {
    const a = await render(qn.a[0], w, h, `${PARTS}/${qn.id}-a-${size}.png`);
    const bb = await render(qn.b[0], w, h, `${PARTS}/${qn.id}-b-${size}.png`);
    const panels = [
      { cap: 'Now', src: `file://${BEFORE}/before-${qn.before}-${size}.png`, before: true },
      { cap: `${qn.a[1]} <span>${qn.a[2]}</span>`, src: `file://${a}` },
      { cap: `${qn.b[1]} <span>${qn.b[2]}</span>`, src: `file://${bb}` },
    ];
    const file = `${OUT}/${qn.id}-${size}.png`;
    await sheet(
      { title: qn.title, sub: `${size}. ${RULE}`, w: panelW, panels, pick: qn.pick },
      file,
    );
    made.push(file);
    for (const [ew, eh, qs, cap] of qn.extra || []) {
      if (ew !== w) continue;
      const x = await render(qs, ew, eh, `${PARTS}/${qn.id}-dark-${size}.png`);
      const xf = `${OUT}/${qn.id}-dark-${size}.png`;
      await sheet(
        {
          title: qn.title,
          sub: `${size}. Light tiles stay light by choice; this is the token in dark mode.`,
          w: panelW,
          panels: [{ cap, src: `file://${x}` }],
        },
        xf,
      );
      made.push(xf);
    }
  }
  const fp = [
    { cap: 'Now', src: `file://${BEFORE}/before-${FORM.before}-${size}.png`, before: true },
  ];
  for (const [qs, cap, note] of FORM.panels) {
    const f = await render(qs, w, h, `${PARTS}/${FORM.id}-${qs.split('v=')[1]}-${size}.png`);
    fp.push({ cap: `${cap} <span>${note}</span>`, src: `file://${f}` });
  }
  const ff = `${OUT}/${FORM.id}-${size}.png`;
  await sheet(
    {
      title: FORM.title,
      sub: `${size}. One design: every event goes to a Google calendar.`,
      w: w <= 600 ? 390 : 560,
      panels: fp,
    },
    ff,
  );
  made.push(ff);
}

const xmas = await render(
  'q=now&opt=b&theme=christmas',
  1440,
  900,
  `${OUT}/christmas-1440x900.png`,
);
made.push(xmas);
await b.close();
console.log(made.join('\n'));
if (errors.length) console.log('ERRORS\n' + errors.join('\n'));
