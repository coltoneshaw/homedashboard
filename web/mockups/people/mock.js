// Throwaway mockup for issue #405. Not product code: never built, never shipped.
// screen.html?q=dock|add|dinner&opt=a|b&who=none|alex|wren&page=today|chores|fi|meals
//   &pin=Jo&pop=1&dialog=add:Fi|add:Anyone|sheet:Fi&theme=christmas&rules=1
const q = new URLSearchParams(location.search);
const get = (k, d) => q.get(k) ?? d;
const W = innerWidth;
const size = W >= 1920 ? 'wall' : W >= 1200 ? 'laptop' : W >= 700 ? 'tablet' : 'phone';
document.body.classList.add(size, get('theme', 'everyday'));
if (get('hit')) document.body.classList.add('showhit');

const ICON = '../../node_modules/@tabler/icons/icons/outline/';
const ic = (n, c = '') => `<i class="ic ${c}" style="--m:url(${ICON}${n}.svg)"></i>`;
const people = {
  Alex: { c: '#9ec9ff', i: 'A', n: 1, parent: true },
  Jo: { c: '#ffb3d4', i: 'J', n: 1, parent: true },
  Fi: { c: '#9be7b8', i: 'F', n: 1 },
  Wren: { c: '#cbb8ff', i: 'W', n: 2 },
};
const face = (p, cls = '') =>
  `<span class="face ${cls}" style="background:${people[p].c}">${people[p].i}</span>`;
const rule = (text, style) =>
  get('rules', '1') === '1' ? `<span class="rule" style="${style}">${text}</span>` : '';

const opt = get('opt', 'a');
const who = get('who', 'none');
const signed = who === 'none' ? null : who[0].toUpperCase() + who.slice(1);
const isParent = signed && people[signed].parent;
const pageName = get('page', 'chores');

// ---------- dock ----------
const NAV = [
  ['Today', 'sun'],
  ['Calendar', 'calendar'],
  ['Chores', 'circle-check'],
  ['Meals', 'tools-kitchen-2'],
  ['Goals', 'target'],
  ['House', 'home'],
  ['Movies', 'movie'],
  ['Money', 'wallet'],
];
function dock() {
  const current = { today: 'Today', chores: 'Chores', meals: 'Meals', fi: '' }[pageName];
  const at = pageName === 'fi' ? 'Fi' : null;
  const dface = (p) => {
    const cls = [p === signed ? 'here' : '', p === at ? 'at' : ''].join(' ');
    const count = people[p].n ? `<span class="count">${people[p].n}</span>` : '';
    return `<span class="dface ${cls}" style="background:${people[p].c}">${people[p].i}${count}</span>`;
  };
  let links;
  if (size === 'phone') {
    const n = NAV.find((x) => x[0] === current) ?? ['', 'user'];
    links = `<div class="links" style="flex:none"><span class="link on" style="min-width:52px">${ic(n[1])}</span></div><div style="flex:1"></div>`;
  } else {
    links = `<div class="links ${size === 'tablet' ? 'quiet' : ''}">${NAV.map(
      ([l, i]) =>
        `<span class="link ${l === current ? 'on' : ''}">${ic(i)}<span>${l}</span></span>`,
    ).join('')}</div>`;
  }
  const voice =
    size === 'phone'
      ? ''
      : `<span class="iconbtn bordered">${ic('microphone', 's')}</span><span class="iconbtn bordered">${ic('volume', 's')}</span>`;
  const everyone = Object.keys(people);
  let right;
  if (opt === 'before') {
    right = `<div class="faces">${everyone.map(dface).join('')}</div><span class="pill lg">${ic('users', 's')} Pages</span>${signed ? '<span class="pill lg soft">My page</span><span class="pill lg primary">Done</span>' : ''}`;
  } else if (opt === 'a' || !signed) {
    const words =
      !signed && size !== 'phone'
        ? '<span style="font-weight:700;font-size:14px;color:var(--muted)">Tap your face</span>'
        : '';
    right = `${words}<div class="faces">${everyone.map(dface).join('')}</div>${signed ? '<span class="pill lg primary">Done</span>' : ''}`;
  } else {
    const others = everyone.filter((p) => p !== signed);
    const meFace = `<span class="dface" style="background:${people[signed].c};width:46px;height:46px">${people[signed].i}</span>`;
    right = `<div class="faces">${others.map(dface).join('')}</div><span class="sep"></span><span class="me">${meFace}${size === 'phone' ? '' : signed}</span><span class="pill lg primary">Done</span>`;
  }
  if (size === 'phone') right = right.replaceAll('pill lg', 'pill').replace('gap: 12px', '');
  return `<div class="dock">${links}${voice}${right}${dockRules()}</div>`;
}
function dockRules() {
  if (opt === 'before') return '';
  const top = size === 'phone' ? '-30px' : '-26px';
  if (!signed)
    return rule(
      "PIN: no one here, a face opens that person's PIN pad (as now)",
      `right:12px;top:${top}`,
    );
  if (isParent)
    return rule(
      'Who-sees: parent here, any face opens that page. No PIN. Never signs in as them',
      `right:12px;top:${top}`,
    );
  return rule(
    "PIN: kid here, own face opens own page; another face asks that person's PIN",
    `right:12px;top:${top}`,
  );
}

// ---------- tiles ----------
const jobsOf = {
  Alex: [
    ['Take out the bins', 2, true],
    ['Water the garden', 1, true],
  ],
  Jo: [
    ['Wipe the kitchen counters', 1, true],
    ['Change the sheets', 3, false],
  ],
  Fi: [
    ['Feed the dogs', 1, true],
    ['Vacuum the stairs', 2, false],
    ['Tidy the toy bins', 3, false],
  ],
  Wren: [
    ['Feed the dogs', 1, false],
    ['Set the table', 1, false],
    ['Sort the shoes', 2, false],
  ],
};
const placeOf = { Alex: '2nd · 3 ★', Jo: '1st · 4 ★', Fi: '3rd · 1 ★', Wren: '4th · 0 ★' };
function jobRow([t, s, done], by) {
  const mark = done && by ? `<span title="Ticked by ${by}">${face(by, 'xxs')}</span>` : '';
  return `<div class="job ${done ? 'done' : ''}"><span class="tick ${done ? 'on' : ''}">${done ? ic('check', 'xs') : ''}</span><span class="grow">${t}</span>${mark}<span class="badge sun">${s} ★</span></div>`;
}
function personTile(p, { plus = false, link = false, max = 2, by = null } = {}) {
  const list = jobsOf[p];
  const more = list.length > max ? `<div class="more">+${list.length - max} more</div>` : '';
  const plusMark = plus
    ? `<span class="plus" aria-label="Add job for ${p}">${ic('plus', 's')}</span>`
    : '';
  const nameEl = link
    ? `<span class="name namelink">${p}</span>`
    : `<span class="name">${p}</span>`;
  return `<div class="tile" style="background:${people[p].c};position:relative">
    <div class="tilehead">${face(p, 'white')}${nameEl}<span class="grow"></span><span class="badge">${placeOf[p]}</span>${plusMark}</div>
    ${list
      .slice(0, max)
      .map((j) => jobRow(j, by))
      .join('')}${more}</div>`;
}
function grabsTile({ plus = false } = {}) {
  const plusMark = plus
    ? `<span class="plus" aria-label="Add job for anyone">${ic('plus', 's')}</span>`
    : '';
  return `<div class="tile" style="position:relative"><div class="tilehead"><span class="cap grow">Up for grabs</span><span class="muted" style="font-size:14px">Anyone</span>${plusMark}<span class="plus">${ic('arrows-maximize', 's')}</span></div>
    <div class="job"><span class="tick"></span><span class="grow">Take out the bins<span class="due">Due yesterday</span></span><span class="badge sun">2 ★</span></div><div class="more">+2 more</div></div>`;
}
function starRace() {
  const rows = [
    ['Jo', 4],
    ['Alex', 3],
    ['Fi', 1],
    ['Wren', 0],
  ];
  return `<div class="tile"><div class="tilehead"><span class="cap grow">Star race</span><span class="muted" style="font-size:14px">Resets Monday</span></div>
    ${rows.map(([p, s], i) => `<div style="display:flex;align-items:center;gap:12px;height:40px"><b style="font-family:Fredoka;font-size:22px;width:18px">${i + 1}</b>${face(p, 'sm')}<span style="width:56px">${p}</span><span style="flex:1;height:3px;background:#ddd;border-radius:2px"><span style="display:block;height:3px;width:${s * 22}%;background:${people[p].c}"></span></span><b>${s} ★</b></div>`).join('')}</div>`;
}
function bankTile() {
  return `<div class="tile" style="background:var(--sun)"><div class="cap">Family stars</div><div style="font-family:Fredoka;font-weight:600;font-size:48px;line-height:1.1;margin-top:8px">16</div><div style="font-family:Fredoka;font-weight:600;font-size:24px">stars in the bank</div><div style="font-weight:700">+8 this week</div></div>`;
}
const blank = (title, h = 160) =>
  `<div class="tile" style="min-height:${h}px"><div class="cap">${title}</div></div>`;

// ---------- pages ----------
function choresBoard() {
  const add = get('q') === 'add';
  const parentHere = isParent;
  const plus = add && parentHere && opt === 'a';
  const grabPlus = add && parentHere;
  const link = add && signed !== null;
  const tiles = [
    personTile('Alex', { plus, link }),
    personTile('Jo', { plus, link }),
    grabsTile({ plus: grabPlus }),
    personTile('Fi', { plus, link }),
    personTile('Wren', { plus, link }),
    starRace(),
    bankTile(),
  ];
  if (size === 'phone') (tiles.splice(2, 1), tiles.splice(4, 0, grabsTile({ plus: grabPlus })));
  return tiles.join('');
}
function fiPage() {
  const by = isParent ? signed : null;
  return [
    personTile('Fi', { max: 3, by }),
    blank("Fi's day", 220),
    `<div class="tile"><div class="cap">Fi's goals</div><div class="job"><span class="grow">Read 20 books</span><span class="badge">7 of 20</span></div><div class="job"><span class="grow">Learn to swim</span><span class="badge">Week 3</span></div></div>`,
    blank("Fi's stars", 120),
  ].join('');
}
function todayBoard() {
  return [
    blank("Everyone's day", 300),
    `<div class="tile dark" style="min-height:220px">${tonightInner()}</div>`,
    blank('Dinners this week', 220),
    grabsTile(),
    personTile('Alex'),
    personTile('Jo'),
  ].join('');
}

// ---------- header ----------
function header() {
  const tools =
    size === 'phone'
      ? ''
      : `<div class="tools"><span class="pill">${ic('layout-grid', 's')} Arrange</span><span class="iconbtn">${ic('eye', 's')}</span><span class="iconbtn">${ic('moon', 's')}</span><span class="iconbtn">${ic('lock-open', 's')}</span></div>`;
  let title = {
    chores: 'Chores · this week',
    today: 'Tuesday, December 22',
    meals: 'Meals · December 21 to 27',
  }[pageName];
  if (pageName === 'fi') {
    const helping = isParent
      ? `<span class="helping">${face(signed, 'xs')} ${signed} is helping</span>`
      : '';
    title = `Fi${helping}`;
  }
  return `<div class="head"><h1>${title}</h1>${tools}</div>`;
}

// ---------- dialogs ----------
function pinPad(p) {
  return `<div class="scrim"><div class="dialog" style="width:380px;text-align:center"><div style="display:flex;justify-content:space-between;align-items:center"><span></span><span class="iconbtn">${ic('x', 's')}</span></div>
    ${face(p, 'lg')}<h2 style="margin:8px 0 0">${p}</h2><div class="dots"><i></i><i></i><i></i><i></i></div>
    <div class="keys">${[1, 2, 3, 4, 5, 6, 7, 8, 9, '', 0, '⌫'].map((k) => (k === '' ? '<span></span>' : `<span class="key">${k}</span>`)).join('')}</div></div></div>`;
}
function addJob(forWho) {
  const full =
    size === 'phone' ? 'width:100%;height:100%;max-width:100%;border-radius:0;border:0' : '';
  return `<div class="scrim" style="${size === 'phone' ? 'place-items:stretch' : ''}"><div class="dialog" style="${full}"><h2>Add job</h2>
    <div class="field"><label>Job</label><div class="input placeholder">&nbsp;</div></div>
    <div class="field"><label>Who</label><div class="input">${forWho === 'Anyone' ? 'Anyone' : `<span style="display:flex;gap:8px;align-items:center">${face(forWho, 'xs')}${forWho}</span>`}${ic('chevron-down', 's')}</div></div>
    <div class="field"><label>How often</label><div class="input">Once${ic('chevron-down', 's')}</div></div>
    <div class="field"><label>When</label><div class="input">Any time${ic('chevron-down', 's')}</div></div>
    <div class="field"><label>Due on</label><div class="input">Tue, Dec 22${ic('calendar', 's')}</div></div>
    <div class="actions"><span class="pill">Close</span><span class="pill primary">Save</span></div>
    ${rule('Who-sees: parents only. Server refuses a kid (POST /chores/jobs)', 'position:relative;display:inline-block;margin-top:10px')}</div></div>`;
}
function personSheet(p) {
  const full =
    size === 'phone'
      ? 'width:100%;height:100%;max-width:100%;border-radius:0;border:0'
      : 'width:520px';
  return `<div class="scrim" style="${size === 'phone' ? 'place-items:stretch' : ''}"><div class="dialog" style="${full}">
    <div style="display:flex;align-items:center;gap:14px">${face(p, 'lg')}<div style="flex:1"><h2 style="margin:0">${p}</h2><div class="muted" style="font-weight:700">${placeOf[p]} this week</div></div><span class="iconbtn">${ic('x', 's')}</span></div>
    <div style="margin-top:14px">${jobsOf[p].map((j) => jobRow(j)).join('')}</div>
    <div class="actions" style="justify-content:space-between"><span class="pill">Open ${p}'s page</span><span class="pill primary">${ic('plus', 's')} Add job</span></div></div></div>`;
}

// ---------- meals ----------
function marks(m, variant) {
  const out = [];
  if (variant === 'a') {
    if (m.cook) out.push(`<span class="chip">${face(m.cook, 'xxs')}${m.cook}</span>`);
    if (m.time) out.push(`<span class="chip noface">${ic('clock', 'xs')}${m.time}</span>`);
    for (const t of m.todo ?? [])
      out.push(`<span class="chip todo noface"><span class="tick"></span>${t}</span>`);
    return `<div class="marks a">${out.join('')}</div>`;
  }
  if (m.cook) out.push(`<span class="mark">${face(m.cook, 'xxs')}${m.cook}</span>`);
  if (m.time) out.push(`<span class="mark">${ic('clock', 'xs')}${m.time}</span>`);
  for (const t of m.todo ?? [])
    out.push(`<span class="mark todo"><span class="tick"></span>${t}</span>`);
  return `<div class="marks b">${out.join('')}</div>`;
}
const WEEK = [
  {
    when: 'Mon 21',
    dish: 'Chicken fajitas',
    sides: 'with rice, guacamole',
    cook: 'Jo',
    time: '30 min',
    color: '#f5c04a',
  },
  {
    when: 'Tue 22 · Tonight',
    dish: 'Crock pot pulled pork',
    sides: 'with coleslaw, rolls',
    cook: 'Alex',
    time: '8 hours',
    todo: ['Start by 9 am'],
    tonight: true,
    color: '#9ec9ff',
  },
  {
    when: 'Wed 23',
    dish: 'Pasta bake',
    sides: 'with salad',
    cook: 'Jo',
    time: '45 min',
    color: '#ffb3d4',
  },
  { when: 'Thu 24', dish: 'Leftovers', sides: 'Nothing to cook', color: '#fff' },
  { when: 'Fri 25', dish: 'Pizza and a movie', sides: '', time: 'Order by 5:30', color: '#9be7b8' },
  {
    when: 'Sat 26',
    dish: 'Burgers with friends',
    sides: 'with corn, chips',
    cook: 'Alex',
    time: '40 min',
    todo: ['Buy buns'],
    color: '#cbb8ff',
  },
];
function mealsPage() {
  const v = opt;
  const days = size === 'phone' ? 1 : size === 'tablet' ? 3 : 6;
  const list =
    size === 'phone'
      ? WEEK.slice(1, 2).concat(WEEK.slice(5))
      : size === 'tablet'
        ? WEEK.slice(0, 3).concat(WEEK.slice(3, 6))
        : WEEK;
  const cards = list.map(
    (m) =>
      `<div class="day ${m.tonight ? 'tonight' : ''}"><div class="when">${m.when}</div><div class="photo" style="background:${m.color}"><i></i></div><div class="dish">${m.dish}</div><div class="sides">${m.sides}</div><div class="grow"></div>${marks(m, v)}</div>`,
  );
  return `<div class="week" style="--days:${days}">${cards.join('')}</div>
    <div style="display:grid;grid-template-columns:${size === 'phone' ? '1fr' : '1.3fr 1fr'};gap:14px;margin-top:14px"><div class="tile dark">${tonightInner()}</div>${size === 'phone' ? '' : blank('Groceries', 200)}</div>`;
}
function tonightInner() {
  const m = WEEK[1];
  const v = get('q') === 'dinner' ? opt : 'before';
  const mk =
    v === 'before' ? `<div style="margin-top:12px">${face('Alex', 'sm')}</div>` : marks(m, v);
  return `<div class="cap">Dinner tonight</div><div class="tonight-tile" style="margin-top:10px"><div class="pic"><i></i></div><div style="flex:1;min-width:0"><h3>${m.dish}</h3><div class="sub">${m.sides}</div>${mk}<div style="margin-top:14px"><span class="pill sm sun" style="color:var(--ink)">Recipe</span></div></div></div>`;
}

// ---------- compose ----------
const cols = { wall: 4, laptop: 3, tablet: 2, phone: 1 }[size];
let body;
if (pageName === 'meals')
  body = `<div style="flex:1;min-height:0;overflow:hidden">${mealsPage()}</div>`;
else {
  const inner = pageName === 'fi' ? fiPage() : pageName === 'today' ? todayBoard() : choresBoard();
  body = `<div class="board" style="--cols:${cols}">${inner}</div>`;
}
const lights = get('theme') === 'christmas' ? '<div class="lights"></div>' : '';
let overlay = '';
if (get('pin')) overlay = pinPad(get('pin'));
const d = get('dialog');
if (d?.startsWith('add:')) overlay = addJob(d.slice(4));
if (d?.startsWith('sheet:')) overlay = personSheet(d.slice(6));
document.body.innerHTML = `<div class="screen">${lights}${header()}${body}${get('nodock') ? '' : dock()}${overlay}</div>`;

// Rule tags on the board for the add question
if (get('q') === 'add' && get('rules', '1') === '1') {
  const heads = [...document.querySelectorAll('.tile .tilehead')];
  const first = heads[0];
  if (first) {
    const t = document.createElement('span');
    t.className = 'rule';
    t.style.cssText = 'right:10px;bottom:-12px;z-index:4';
    t.textContent = isParent
      ? opt === 'a'
        ? 'Who-sees: + drawn only for a signed-in parent'
        : 'Who-sees: name opens the sheet only for a parent'
      : signed
        ? 'Kid: own name opens own page; others not a link. No +'
        : 'No one here: no +, names are not links';
    first.parentElement.appendChild(t);
  }
}
