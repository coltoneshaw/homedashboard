// Calendar mockups for issue 405. Static: one page drawn from the query string.
//   view=board   q=now|month|tone|add|weektile  opt=a|b
//   view=agenda  opt=a|b
//   view=form    v=add|readonly|event|delete
//   scheme=dark, theme=christmas
const P = new URLSearchParams(location.search);
const view = P.get('view') || 'board';
const q = P.get('q') || '';
const opt = P.get('opt') || 'a';
const phone = innerWidth <= 600;
if (P.get('scheme') === 'dark') document.body.classList.add('dark');
if (P.get('theme') === 'christmas') document.body.classList.add('christmas');

const icon = (name, cls = '') =>
  `<svg class="i ${cls}" viewBox="0 0 24 24">${window.ICONS[name] || ''}</svg>`;

const people = [
  { id: 'A', name: 'Alex', c: '#9ec9ff' },
  { id: 'J', name: 'Jo', c: '#ffb3d4' },
  { id: 'F', name: 'Fi', c: '#9be7b8' },
  { id: 'W', name: 'Wren', c: '#cbb8ff' },
];
const color = (id) => people.find((p) => p.id === id).c;
const dots = (who) =>
  who.length === 4
    ? '<span class="dots"><span class="dot" style="background:var(--sun)"></span></span>'
    : `<span class="dots">${who.map((w) => `<span class="dot" style="background:${color(w)}"></span>`).join('')}</span>`;
const av = (p) => `<span class="av" style="background:${p.c}">${p.id}</span>`;
const ALL = ['A', 'J', 'F', 'W'];

// Day numbers: 1..31 are December 2026; 0 is Nov 30; 32.. are January.
const TODAY = 22;
const NOW = 14 * 60 + 40; // 2:40 pm
const WD = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const wdOf = (d) => WD[((d % 7) + 7) % 7]; // Nov 30 2026 (0) is a Monday
const dateOf = (d) => (d < 1 ? `Nov ${30 + d}` : d > 31 ? `Jan ${d - 31}` : `Dec ${d}`);
const numOf = (d) => (d < 1 ? 30 + d : d > 31 ? d - 31 : d);

// An event: day, start minutes, end minutes, title, who; sig marks a significant all-day date.
const E = [];
const ev = (d, s, e, t, who, extra = {}) => E.push({ d, s, e, t, who, ...extra });
const at = (h, m = 0) => h * 60 + m;
ev(1, at(16), at(17), 'Piano lesson', ['F']);
ev(3, at(18), at(19), 'Parent evening', ['A', 'J']);
ev(5, at(9), at(12), 'Swim meet', ['F']);
ev(8, at(16), at(17), 'Piano lesson', ['F']);
ev(8, at(19), at(21), 'Book club', ['J']);
ev(9, at(10), at(11), 'Dentist', ['W']);
ev(11, at(18), at(20), 'Winter concert', ALL);
ev(12, at(10), at(13), 'Tree farm', ALL);
ev(15, at(15), at(16), 'Haircut', ['J']);
ev(15, at(16), at(17), 'Piano lesson', ['F']);
ev(15, at(19), at(21), 'Team dinner', ['A']);
ev(16, at(14), at(15), 'School play', ['F', 'W']);
ev(16, at(16), at(17), 'Swim class', ['F']);
ev(16, at(19), at(21), 'Book club', ['J']);
ev(17, at(18), at(19), 'Council meeting', ['A']);
ev(18, 0, 0, 'Last day of school', ['F', 'W'], { sig: 'calendar-event' });
ev(19, at(13), at(15), 'Cookie swap', ALL);
ev(21, 0, 0, 'First day of winter', [], { sig: 'star' });
ev(22, at(8), at(9), 'School run', ['J']);
ev(22, at(9), at(10), 'Team stand-up', ['A']);
ev(22, at(11), at(12), 'Dentist', ['F'], { place: 'Bright Smiles' });
ev(22, at(15), at(16), 'Pick up Fi', ['A', 'J']);
ev(22, at(16), at(17), 'Swim class', ['W'], { place: 'Aquatic Center' });
ev(22, at(17), at(18), 'Pick up Fi', ['J']);
ev(23, at(9), at(10), 'Eye test', ['A'], { place: 'Clear Optics' });
ev(23, at(16), at(17), 'Swim class', ['F', 'J'], { place: 'Aquatic Center' });
ev(23, at(19), at(21), 'Book club', ['J']);
ev(24, 0, 0, 'Christmas Eve', [], { sig: 'star' });
ev(24, at(17), at(20), "Dinner at Gran's", ALL);
ev(25, 0, 0, 'Christmas Day', [], { sig: 'star' });
ev(25, at(11), at(13), 'Brunch', ALL);
ev(26, at(19), at(21), 'Movie night', ALL);
ev(27, 0, 0, "Wren's birthday", ['W'], { sig: 'cake' });
ev(27, at(14), at(16), 'Party', ALL, { place: 'Bounce Park' });
ev(28, at(10), at(11), 'Appointment', ['J']);
ev(29, 0, 0, 'Conference', ['A'], { sig: 'calendar-event' });
ev(30, 0, 0, 'Conference', ['A'], { sig: 'calendar-event' });
ev(31, 0, 0, "New Year's Eve", [], { sig: 'star' });
ev(32, 0, 0, "New Year's Day", [], { sig: 'star' });

const on = (d) => E.filter((e) => e.d === d).sort((a, b) => (a.sig ? -1 : b.sig ? 1 : a.s - b.s));
const hm = (m) => `${((Math.floor(m / 60) + 11) % 12) + 1}:${String(m % 60).padStart(2, '0')}`;

// ---------- Board ----------
const isParent = q === 'add' || view === 'form';
const tileBg =
  q === 'tone'
    ? opt === 'b'
      ? 'var(--surface)'
      : 'var(--family-quiet)'
    : P.get('tilebg') === 'old'
      ? 'var(--sun)'
      : 'var(--family-quiet)';
document.body.style.setProperty('--tile-bg', tileBg);
const famMark = q === 'tone' && opt === 'b' ? '<span class="fam"></span>' : '';

function head(label, { expand = true } = {}) {
  const plus = isParent ? `<span class="ib" title="Add event">${icon('plus')}</span>` : '';
  return `<div class="head"><span class="label">${famMark}${label}</span><span class="sp"></span>${plus}${expand ? `<span class="ib">${icon('maximize')}</span>` : ''}</div>`;
}

function dayTile() {
  const H0 = 7,
    H1 = 20; // 7 am to 8 pm
  const span = (H1 - H0) * 60;
  const pct = (m) => ((m - H0 * 60) / span) * 100;
  const shown = phone ? people.slice(0, 4) : people;
  const n = shown.length;
  const today = on(TODAY).filter((e) => !e.sig);
  const showNow = q !== 'none';
  const pastWash = showNow ? `<div class="past" style="height:${pct(NOW)}%"></div>` : '';
  const lanes = shown
    .map((p, idx) => {
      const evs = today
        .filter((e) => e.who.includes(p.id))
        .map((e) => {
          const done = showNow && e.e <= NOW ? ' was' : '';
          return `<div class="ev${done}" style="top:${pct(e.s)}%;height:calc(${pct(e.e) - pct(e.s)}% - 3px);background:${p.c}"><b>${e.t}</b><small>${hm(e.s)} to ${hm(e.e)}</small></div>`;
        })
        .join('');
      let extra = '';
      if (q === 'add' && opt === 'a' && p.id === 'F')
        extra = `<div class="tap" style="top:${pct(at(13))}%;height:calc(${100 / 13}% - 3px)">${icon('plus', 'xs')} 1:00</div>`;
      if (q === 'add' && opt === 'b') extra = `<span class="cplus">${icon('plus', 'xs')}</span>`;
      return `<div class="lanecol">${pastWash}${evs}${extra}</div>`;
    })
    .join('');
  const hours = [];
  for (let h = H0; h <= H1; h++)
    hours.push(`<span style="top:${pct(h * 60)}%">${((h + 11) % 12) + 1}</span>`);
  let now = '';
  if (showNow) {
    const red = q === 'now' && opt === 'a' ? ' red' : '';
    now = `<div class="nowline${red}" style="top:${pct(NOW)}%"></div><div class="nowtag${red}" style="top:${pct(NOW)}%">${hm(NOW)}</div>`;
  }
  return `<section class="tile day" style="--n:${n}">${head("Everyone's day")}
    <div class="faces"><span></span>${shown.map((p) => `<div class="face">${av(p)}<b>${p.name}</b></div>`).join('')}</div>
    <div class="hours"><div class="gutter">${hours.join('')}</div>${lanes}${now}</div></section>`;
}

function sigLine(e, style) {
  if (style === 'b') return `<div class="sigb">${icon(e.sig, 'sm')}<span>${e.t}</span></div>`;
  return `<div class="sig">${icon(e.sig, 'sm')}<span>${e.t}</span></div>`;
}

function weekTile() {
  const style = q === 'weektile' ? opt : 'a';
  const max = phone ? 3 : 4;
  const days = [];
  for (let d = TODAY; d < TODAY + 7; d++) {
    const list = on(d);
    const sig = list.filter((e) => e.sig);
    const rest = list.filter((e) => !e.sig);
    const room = Math.max(0, max - sig.length);
    const shown = rest.length > room ? rest.slice(0, room - 1) : rest;
    const more = rest.length - shown.length;
    const icn = style === 'b' && sig.length ? icon(sig[0].sig, 'xs') : '';
    days.push(`<div class="wday${d === TODAY ? ' today' : ''}"><div class="wh"><b>${wdOf(d)}</b> ${numOf(d)} ${icn}</div><div>
      ${sig.map((e) => sigLine(e, style)).join('')}
      ${shown.map((e) => `<div class="wline">${dots(e.who)}<span>${e.t} ${hm(e.s)}</span></div>`).join('')}
      ${more ? `<div class="more">+${more} more</div>` : ''}</div></div>`);
  }
  return `<section class="tile white weektile">${head('This week')}<div class="week">${days.join('')}</div></section>`;
}

function monthTile() {
  const style = q === 'month' ? opt : 'a';
  const rows = [];
  for (let w = 0; w < 5; w++) {
    const cells = [];
    for (let i = 0; i < 7; i++) {
      const d = w * 7 + i;
      const cls = ['cell'];
      if (d < 1 || d > 31) cls.push('out');
      if (d < TODAY && d >= 1) cls.push('past');
      if (d === TODAY) cls.push('today');
      if (q === 'add' && opt === 'a' && d === 29) cls.push('tapped');
      const list = on(d);
      let body;
      if (phone) {
        body = `<div class="dotsonly">${list
          .slice(0, 3)
          .map(
            (e) =>
              `<span class="bar" style="background:${e.sig ? 'var(--sun-1)' : color(e.who[0])}"></span>`,
          )
          .join('')}</div>`;
      } else {
        body = list
          .map((e) => {
            const k = style === 'b' ? 'mline' : 'chip';
            const lead = e.sig ? icon(e.sig, 'xs') : dots(e.who);
            return `<div class="${k}${e.sig ? ' sig2' : ''}">${lead}<span>${e.t}</span></div>`;
          })
          .join('');
      }
      const plus =
        q === 'add' && opt === 'b' && d >= TODAY && d <= 34
          ? `<span class="cplus">${icon('plus', 'xs')}</span>`
          : '';
      cells.push(
        `<div class="${cls.join(' ')}" data-fit="${phone ? '' : '1'}"><div class="nr"><span class="n">${numOf(d)}</span></div>${body}${plus}</div>`,
      );
    }
    rows.push(`<div class="mrow">${cells.join('')}</div>`);
  }
  const wd = phone ? ['M', 'T', 'W', 'T', 'F', 'S', 'S'] : WD;
  return `<section class="tile monthtile">${head('This month')}<div class="month" style="--rows:5"><div class="mhead">${wd.map((x) => `<div>${x}</div>`).join('')}</div>${rows.join('')}</div></section>`;
}

// A day cell shows the events that fit. What does not fit is counted as
// "+N more" on the day's number line, so it never takes an event's place.
function fitMonth() {
  document.querySelectorAll('.cell[data-fit="1"]').forEach((cell) => {
    const items = [...cell.querySelectorAll('.chip, .mline')];
    if (!items.length) return;
    const limit = cell.clientHeight - 4;
    const bottom = (el) => el.offsetTop + el.offsetHeight;
    if (bottom(items[items.length - 1]) <= limit) return;
    let keep = items.length;
    while (keep > 0 && bottom(items[keep - 1]) > limit) keep--;
    const hidden = items.length - keep;
    items.slice(keep).forEach((el) => el.remove());
    cell
      .querySelector('.nr')
      .insertAdjacentHTML('beforeend', `<span class="mmore">+${hidden} more</span>`);
  });
}

function topBar() {
  const xmas = document.body.classList.contains('christmas');
  return `${xmas ? '<div class="lights"></div>' : ''}<div class="top"><h1>Calendar</h1>${xmas ? '<span class="banner">Merry Christmas</span>' : ''}<span class="sp"></span>
    ${phone ? '' : `<span class="pill">${icon('layout-grid', 'sm')} Arrange</span><span class="ib">${icon('eye')}</span><span class="ib">${icon('moon')}</span>`}
    <span class="ib pad">${icon('user-check')}</span><span class="ib">${icon('lock-open')}</span></div>`;
}

function dock() {
  const nav = [
    ['sun', 'Today'],
    ['calendar', 'Calendar', 1],
    ['checkbox', 'Chores'],
    ['tools-kitchen-2', 'Meals'],
    ['target', 'Goals'],
    ['home', 'House'],
    ['movie', 'Movies'],
    ['wallet', 'Money'],
  ];
  return `<nav class="dock">${nav.map(([i, l, o]) => `<span class="nav${o ? ' on' : ''}">${icon(i)}${phone ? '' : l}</span>`).join('')}
    <span class="sp"></span><span class="ib hide">${icon('microphone')}</span><span class="ib hide">${icon('volume')}</span>
    ${people.map((p) => `<span class="face${p.id === 'A' ? '' : ' hide'}">${av(p)}</span>`).join('')}<span class="done">Done</span></nav>`;
}

function board() {
  return `<div class="screen">${topBar()}<div class="grid">${dayTile()}${weekTile()}${monthTile()}</div>${dock()}</div>`;
}

// ---------- Week agenda (opened from This week) ----------
function miniMonth() {
  const cells = WD.map((x) => `<div class="wd">${x[0]}</div>`);
  for (let d = 0; d < 35; d++) {
    const cls = ['d'];
    if (d < 1 || d > 31) cls.push('out');
    if (d < TODAY && d >= 1) cls.push('past');
    if (d >= TODAY && d < TODAY + 7) {
      cls.push('wk');
      if (d === TODAY || d % 7 === 0) cls.push('first');
      if (d === TODAY + 6 || d % 7 === 6) cls.push('last');
    }
    if (d === TODAY) cls.push('today');
    if (on(d).some((e) => e.sig)) cls.push('mark');
    cells.push(`<div class="${cls.join(' ')}"><span>${numOf(d)}</span></div>`);
  }
  const dates = E.filter((e) => e.sig && e.d >= TODAY && e.d < TODAY + 14).slice(0, 6);
  return `<div class="mini"><div class="mt">December 2026<span class="sp"></span><span class="ib">${icon('chevron-left')}</span><span class="ib">${icon('chevron-right')}</span></div>
    <div class="g">${cells.join('')}</div></div>
    <div class="datelist"><h3>Dates</h3>${dates.map((e) => `<div class="r"><span class="when">${wdOf(e.d)}, ${dateOf(e.d)}</span>${icon(e.sig, 'sm')}<b>${e.t}</b></div>`).join('')}</div>`;
}

function agendaDays() {
  const out = [];
  for (let d = TODAY; d < TODAY + 7; d++) {
    const list = on(d);
    const sig = list.filter((e) => e.sig);
    const rest = list.filter((e) => !e.sig);
    const label =
      d === TODAY
        ? `<b>${wdOf(d)}</b><span>${dateOf(d)}</span><br><span class="today">Today</span>`
        : `<b>${wdOf(d)}</b><span>${dateOf(d)}</span>`;
    out.push(`<div class="aday${d === TODAY ? ' isToday' : ''}"><div class="dl">${label}</div><div>
      ${sig.map((e) => `<div class="asig">${icon(e.sig, 'sm')}<span>${e.t}</span><span class="sp"></span>${e.who.length ? dots(e.who) : ''}<small>All day</small></div>`).join('')}
      ${rest.map((e) => `<div class="arow${d === TODAY && e.e <= NOW ? ' past' : ''}"><span class="t">${hm(e.s)}</span>${dots(e.who)}<span class="ti">${e.t}${e.place ? `<small>${e.place}</small>` : ''}</span></div>`).join('')}
      ${list.length ? '' : '<div class="aempty">Nothing planned</div>'}</div></div>`);
  }
  return out.join('');
}

function agendaCols() {
  const out = [];
  for (let d = TODAY; d < TODAY + 7; d++) {
    const list = on(d);
    out.push(`<div class="col${d === TODAY ? ' isToday' : ''}"><div class="ch">${wdOf(d)} <span>${dateOf(d)}</span></div>
      ${list
        .filter((e) => e.sig)
        .map((e) => sigLine(e, 'a'))
        .join('')}
      ${list
        .filter((e) => !e.sig)
        .map(
          (e) =>
            `<div class="ce"><span class="t">${dots(e.who)} ${hm(e.s)}</span><b>${e.t}</b></div>`,
        )
        .join('')}</div>`);
  }
  return out.join('');
}

function agenda() {
  const top = `<div class="shead"><h1>This week</h1><span class="lead">Tue, Dec 22 to Mon, Dec 28</span><span class="sp"></span><span class="ib">${icon('plus')}</span><span class="ib">${icon('x', 'lg')}</span></div>`;
  if (opt === 'b') {
    const strip = phone
      ? `<div class="panel">${miniMonth()}</div>`
      : `<div style="display:grid;grid-template-columns:22rem 1fr;gap:1rem"><div class="panel">${miniMonth().split('<div class="datelist">')[0]}</div><div class="panel"><div class="datelist" style="margin:0;border:0;padding:0">${miniMonth().split('<div class="datelist">')[1]}</div></div>`;
    return `<div class="sheet">${top}${strip}<div class="cols">${agendaCols()}</div></div>`;
  }
  const layout = phone
    ? `<div class="panel">${miniMonth()}</div><div class="panel agenda">${agendaDays()}</div>`
    : `<div style="flex:1;min-height:0;display:grid;grid-template-columns:22rem minmax(0,1fr);gap:1rem"><div class="panel">${miniMonth()}</div><div class="panel agenda">${agendaDays()}</div></div>`;
  return `<div class="sheet">${top}${layout}</div>`;
}

// ---------- Add event, the event, deleting ----------
function form() {
  const v = P.get('v') || 'add';
  const close = `<span class="ib">${icon('x', 'lg')}</span>`;
  if (v === 'event') {
    return `<div class="scrim"><div class="dialog"><div class="dh"><h2>Swim class</h2>${close}</div><div class="db"><dl class="kv">
      <dt>When</dt><dd>Wed, Dec 23, 4:00 to 5:00</dd>
      <dt>Where</dt><dd>Aquatic Center</dd>
      <dt>Who</dt><dd>${dots(['F', 'J'])} Fi, Jo</dd>
      <dt>Calendar</dt><dd>Family</dd>
      <dt>Repeats</dt><dd>${icon('repeat', 'sm')} Every week</dd></dl></div>
      <div class="df"><span class="btn softdanger">${icon('trash', 'sm')} Delete</span><span class="sp"></span><span class="btn primary">${icon('pencil', 'sm')} Edit</span></div></div></div>`;
  }
  if (v === 'delete') {
    return `<div class="scrim"><div class="dialog"><div class="dh"><h2>Delete Swim class?</h2>${close}</div><div class="db">
      <div style="font-weight:600;color:var(--dim)">It repeats every week.</div>
      <div class="choices"><span class="btn softdanger" style="justify-content:center">This one, Wed, Dec 23</span><span class="btn softdanger" style="justify-content:center">Every week</span></div></div>
      <div class="df"><span class="sp"></span><span class="btn quiet">Close</span></div></div></div>`;
  }
  const ro = v === 'readonly';
  const dis = ro ? ' dis' : '';
  const roLine = ro
    ? `<div class="ro">${icon('lock', 'sm')}<span>Google lets the wall read only.</span><span class="sp"></span><span class="btn soft">Reconnect</span></div>`
    : '';
  return `<div class="scrim"><div class="dialog"><div class="dh"><h2>Add event</h2>${close}</div><div class="db">${roLine}
    <div class="fl${dis}"><label>Title</label><div class="in${ro ? '' : ' focus'}">Dentist</div></div>
    <div class="fl${dis}"><label>Day</label><div class="in">Tue, Dec 29<span class="sp"></span>${icon('calendar')}</div></div>
    <div class="row2${dis}"><div class="fl"><label>Start</label><div class="in">1:00 PM<span class="sp"></span>${icon('clock')}</div></div><div class="fl"><label>End</label><div class="in">2:00 PM<span class="sp"></span>${icon('clock')}</div></div></div>
    <div class="sw${dis}"><span class="tr"></span>All day</div>
    <div class="fl${dis}"><label>Who</label><div class="who">${people.map((p) => `<span class="pk${p.id === 'F' ? ' on' : ''}">${av(p)}${p.name}</span>`).join('')}</div></div>
    <div class="row2${dis}"><div class="fl"><label>Calendar</label><div class="in">Family<span class="sp"></span>${icon('chevron-down')}</div></div><div class="fl"><label>Repeat</label><div class="in">Never<span class="sp"></span>${icon('chevron-down')}</div></div></div>
    </div><div class="df"><span class="sp"></span><span class="btn quiet">Close</span><span class="btn primary${ro ? ' off' : ''}">Save</span></div></div></div>`;
}

let html = board();
if (view === 'agenda') html = agenda();
if (view === 'form') html = board() + form();
document.getElementById('app').innerHTML = html;
requestAnimationFrame(() => {
  fitMonth();
  document.body.dataset.ready = '1';
});
