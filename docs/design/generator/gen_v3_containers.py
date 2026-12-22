"""Goals containers (COL-375, G11): a container's page, first run, the Put away sheet and list, and the way in.
Run from this folder: python3 gen_v3_containers.py
Writes ../boards/V3Container*.html, V3FirstRun*.html, V3PutAway*.html, V3WayIn*.html
Same look as the COL-78 boards (gen_v3_common.py). Bars are 6 px at most and a today mark 12 px at most."""
from gen_v3_common import *

PEOPLE.update({'Alex': '#9ec9ff', 'Jo': '#ffb3d4', 'Fi': '#9be7b8', 'Wren': '#cbb8ff'})
B = '../boards/'

EX = '''.thin{position:relative;height:6px;border-radius:3px;background:#e6e3f2;flex-shrink:0}.thin b{position:absolute;left:0;top:0;bottom:0;border-radius:3px;background:var(--p,#1d1d27)}
.thin i{position:absolute;top:-3px;width:3px;height:12px;border-radius:2px;background:#1d1d27}
.strip{display:flex;gap:4px;height:6px}.strip b{border-radius:3px;height:6px}
.hh{width:40px;height:40px;border-radius:50%;border:2px solid #1d1d27;background:#ffe37a;display:inline-flex;align-items:center;justify-content:center;font:700 15px Fredoka;flex-shrink:0}
.faces{display:flex;gap:4px;flex-shrink:0}
.gt2{gap:10px;justify-content:space-between}.gt2 .top{display:flex;align-items:flex-start;gap:14px}.gt2 .top>div{flex:1;min-width:0}
.gt2 .ti{font-family:Fredoka;font-size:32px;font-weight:600;line-height:1.1;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.cn{font-size:16px;font-weight:800;color:#4a4a5a;text-transform:uppercase;letter-spacing:1px}
.link{text-decoration:underline;text-underline-offset:4px;text-decoration-thickness:2px}
.fig{display:flex;align-items:baseline;gap:12px}.fig .v{font-family:Fredoka;font-size:120px;font-weight:700;line-height:1}.sv{font-size:88px!important}.fig .w{font-size:28px;font-weight:700;color:#4a4a5a}
.foot{display:flex;justify-content:space-between;align-items:center;gap:12px}
.log{height:52px;padding:0 22px;font-size:22px}
.marks{display:flex;gap:6px}.marks span{width:18px;height:18px;border-radius:5px;border:2px solid #1d1d27;background:#fff}.marks span.on{background:var(--p)}.marks span.no{background:#ff8a70}
.gh{display:flex;justify-content:space-between;align-items:center;font-family:Fredoka;font-size:26px;font-weight:600;padding:12px 0 6px;border-bottom:2px solid #1d1d27}.gh .gname{font:600 26px Fredoka;color:#1d1d27}.gh span{font-family:Nunito;font-size:18px;font-weight:800;color:#4a4a5a}
.lr{display:grid;grid-template-columns:auto 1fr auto;gap:6px 14px;align-items:center;padding:10px 0;border-bottom:2px solid #e6e3f2}.lr .nm{font-size:22px;font-weight:800;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.lr .nu{font-size:18px;font-weight:700;color:#4a4a5a;text-align:right}.lr .thin{grid-column:2/4}
.sl{flex:1;min-height:0;overflow:hidden;position:relative}.sl:after{content:'';position:absolute;left:0;right:0;bottom:0;height:70px;background:linear-gradient(rgba(255,255,255,0),#fff)}
.lfoot{padding-top:12px;border-top:2px solid #e6e3f2;font-size:20px;font-weight:700;color:#4a4a5a}
.quiet{font-size:22px;font-weight:800;color:#4a4a5a;text-decoration:underline;text-underline-offset:4px;padding:0 8px}
.add{border:2px dashed #4a4a5a;box-shadow:none;background:transparent;align-items:center;justify-content:center;text-align:center;font-size:22px;font-weight:800;color:#4a4a5a}.add .plus{font:600 56px Fredoka;line-height:1}
.ring{width:150px;height:150px;border-radius:50%;background:conic-gradient(var(--p) 0 var(--v),#e6e3f2 var(--v) 100%);display:flex;align-items:center;justify-content:center;flex-shrink:0}.ring div{width:126px;height:126px;border-radius:50%;background:#fff;display:flex;align-items:center;justify-content:center;font:700 40px Fredoka}
.cnt{display:flex;flex-wrap:wrap;gap:8px 20px;font-size:22px;font-weight:700}.cnt span{display:inline-flex;align-items:center;gap:8px}.cnt span i{width:14px;height:14px;border-radius:50%;border:2px solid #1d1d27;display:inline-block}
.panel{position:absolute;right:44px;top:150px;width:1060px;bottom:44px;background:#fff;border:2px solid #1d1d27;border-radius:32px;box-shadow:5px 5px 0 #1d1d27;padding:28px 32px;display:flex;flex-direction:column;gap:14px;z-index:5}
.panel h3{margin:0;font-family:Fredoka;font-size:38px}.scrim{position:absolute;inset:0;background:rgba(29,29,39,.25);z-index:4}
.pr{display:grid;grid-template-columns:1fr auto;gap:8px 18px;padding:14px 0;border-bottom:2px solid #e6e3f2;align-items:center}.pr .nm{font-size:24px;font-weight:800;display:flex;gap:10px;align-items:center;min-width:0}.pr .nm span{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.pr small{grid-column:1/3;font-size:18px;font-weight:700;color:#4a4a5a}
.pr .then{grid-column:1/3;display:flex;gap:10px;flex-wrap:wrap;align-items:center}
.seg2{display:inline-flex;border:2px solid #1d1d27;border-radius:999px;overflow:hidden;flex-shrink:0}.seg2 span{padding:8px 20px;font-size:20px;font-weight:800;background:#fff}.seg2 span+span{border-left:2px solid #1d1d27}.seg2 span.sel{background:#1d1d27;color:#fff}
.oc{font-size:20px!important;padding:6px 16px!important}.sel2{border:2px solid #1d1d27;border-radius:14px;padding:6px 16px;font-size:20px;font-weight:800;background:#fff}
.tick{display:inline-flex;align-items:center;gap:8px;font-size:20px;font-weight:800}.tick i{width:24px;height:24px;border:2px solid #1d1d27;border-radius:6px;background:#fff;display:inline-block}.tick i.on{background:#1d1d27}
.sum{background:#fffbe6;border:2px dashed #1d1d27;border-radius:20px;padding:14px 18px;font-size:22px;font-weight:700}
.pl{display:grid;grid-template-columns:2.2fr 1fr 1.3fr 1.3fr 220px;gap:16px;align-items:center;padding:12px 0;border-bottom:2px solid #e6e3f2;font-size:22px;font-weight:700}.pl b{font-size:24px}.pl small{display:block;font-size:18px;color:#4a4a5a}
.pg{display:flex;justify-content:space-between;align-items:center;gap:18px;padding:16px 0 8px;border-bottom:2px solid #1d1d27}.pg .t1{font-family:Fredoka;font-size:30px;font-weight:600}.pg small{display:block;font-family:Nunito;font-size:18px;font-weight:700;color:#4a4a5a}.pg .acts{display:flex;gap:10px}
.sec{font-size:18px;font-weight:800;text-transform:uppercase;letter-spacing:1.2px;color:#4a4a5a;padding-top:18px}
.empty{align-items:center;justify-content:center;text-align:center;gap:18px}.empty .ti{font-family:Fredoka;font-size:44px;font-weight:600}
.mg{flex:1;min-height:0;display:grid;grid-template-columns:repeat(4,1fr);grid-template-rows:auto 1fr auto 1fr 1fr;gap:20px 28px}
.who{display:flex;align-items:center;gap:12px;font-family:Fredoka;font-size:30px;font-weight:600}.who span{font-family:Nunito;font-size:18px;font-weight:700;color:#4a4a5a}
.sect{font-size:18px;font-weight:800;text-transform:uppercase;letter-spacing:1.2px;grid-column:1/5}
.mt .top{display:flex;justify-content:space-between;align-items:center;gap:10px}.mt .ti{font-family:Fredoka;font-size:32px;font-weight:600;line-height:1.1}
.kind{font-size:15px;font-weight:800;background:#1d1d27;color:#fff;border-radius:999px;padding:3px 12px;margin-right:10px}
.mk{display:flex;gap:6px}.mk span{flex:1;height:56px;border:2px solid #1d1d27;border-radius:9px;background:#fff;display:flex;align-items:center;justify-content:center;font-size:15px;font-weight:800}.mk span.on{background:#1d1d27;color:#fff}.mk span.p{background:var(--p)}.mk span.c{background:#ff8a70}.mk span.y{background:#ffe37a}
.hl{outline:4px solid #ff8a70;outline-offset:4px;border-radius:8px}
.gal{display:grid;grid-template-columns:1fr 1fr;gap:16px}.gal>.g{border:2px solid #1d1d27;border-radius:20px;padding:14px 16px;display:flex;flex-direction:column;gap:8px;background:#fff}.gal>.g.pick{background:#fffbe6;box-shadow:3px 3px 0 #1d1d27}.gal>.g b{font-size:20px}.gal>.g small{font-size:16px;font-weight:700;color:#4a4a5a}
@media (max-width:700px){.oc{font-size:13px!important;padding:4px 10px!important}.mg>*{order:var(--o,0)}.sl{max-height:520px}.page:has(.panel) .grid,.page:has(.panel) .mg{display:none}.panel .sl{max-height:none}.panel .sl:after{display:none}.panel{margin-top:0}.hd .l .btn{white-space:nowrap;flex-shrink:0}.gh .gname{font-size:18px}.fig .v,.sv{font-size:22px!important}.fig{gap:8px}.panel{position:static;width:auto;margin-top:8px;padding:18px}.scrim{display:none}.gt2 .ti,.mt .ti{font-size:20px!important}.fig .v{font-size:32px}.fig .w{font-size:13px}.cn{font-size:11px}.log{height:36px!important;font-size:14px!important;padding:0 14px!important}
.hh{width:30px;height:30px;font-size:11px;border-width:1.5px}.marks span{width:12px;height:12px;border-width:1.5px;border-radius:4px}.gh{font-size:18px;border-bottom-width:1.5px}.gh span{font-size:13px}.lr .nm{font-size:16px}.lr .nu{font-size:13px}.lfoot{font-size:13px}
.quiet{font-size:14px;padding:0 4px}.add{min-height:64px!important;font-size:14px}.add .plus{font-size:28px}.ring{width:84px;height:84px}.ring div{width:70px;height:70px;font-size:22px}.cnt{font-size:14px;gap:6px 12px}.cnt span i{width:10px;height:10px;border-width:1.5px}
.panel h3{font-size:24px}.pr{grid-template-columns:1fr}.pr .nm{align-items:flex-start}.pr .nm>span:not(.faces){white-space:normal;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}.pr .seg2{justify-self:start}.pr small,.pr .then{grid-column:1}.pfoot{flex-wrap:wrap}.pfoot .q{order:-1;width:100%;margin-left:0!important}.pfoot .btn{white-space:nowrap!important}.pr .nm{font-size:16px}.pr small{font-size:13px}.seg2{border-width:1.5px}.seg2 span{font-size:13px;padding:5px 12px}.seg2 span+span{border-left-width:1.5px}.sel2{font-size:13px;padding:4px 10px;border-width:1.5px}.tick{font-size:13px}.tick i{width:16px;height:16px;border-width:1.5px}.sum{font-size:14px;border-width:1.5px}
.pl{grid-template-columns:1fr auto!important;font-size:14px;gap:4px 10px}.pl b{font-size:16px}.pl small{font-size:13px}.pl .hide{display:none}.pg{flex-wrap:wrap;border-bottom-width:1.5px}.pg .t1{font-size:20px}.pg small{font-size:13px}.sec{font-size:11px}.empty .ti{font-size:24px}
.mg{display:flex;flex-direction:column;gap:14px}.who{font-size:20px}.who span{font-size:13px}.sect{font-size:12px}.kind{font-size:11px;padding:2px 8px}.mk span{height:24px;font-size:11px;border-width:1.5px;border-radius:6px}.mk{gap:3px}.gal{grid-template-columns:1fr}.gal>.g b{font-size:16px}.gal>.g small{font-size:13px}.gal>.g{border-width:1.5px}.hl{outline-width:3px}}'''


def faces(who):
    if who == 'All':
        return '<span class="faces"><span class="hh">All</span></span>'
    return '<span class="faces">%s</span>' % ''.join(av(w, True) for w in who)


def thin(pct, col, today=None):
    t = '<i style="left:%d%%"></i>' % today if today is not None else ''
    return '<div class="thin" style="--p:%s"><b style="width:%d%%"></b>%s</div>' % (col, pct, t)


ST = {'On track': 'y', 'Hit last week': 'g', 'Behind': 'c', 'Missed yesterday': 'c', 'Reached': 'g', 'Ahead': 'g'}


def goal_tile(n, cont, who, title, status, value, word, pct, today, line, streak, marks, logl, col, cls='c2'):
    mk = '<span class="marks" style="--p:%s">%s</span>' % (col, ''.join('<span class="%s"></span>' % m for m in marks))
    inner = ('<div class="top">%s<div><div class="cn"><span class="link">%s</span> &rsaquo;</div><div class="ti">%s</div></div><span class="pill %s">%s</span></div>'
             '<div class="fig"><span class="v">%s</span><span class="w">%s</span></div>%s'
             '<div class="q">%s</div>'
             '<div class="foot push"><span class="m" style="font-size:20px;display:flex;gap:12px;align-items:center">%s %s</span><a class="btn y log">%s</a></div>') % (
        faces(who), cont, title, ST.get(status, ''), status, value, word, thin(pct, col, today), line, streak, mk, logl)
    return '<div class="t %s gt2"><span class="n">%d</span>%s</div>' % (cls, n, inner) if n else '<div class="t %s gt2">%s</div>' % (cls, inner)


# ---------- sample container: Goals > 2026 > Outdoors ----------
OWN = [  # name, who, status, number, pct, colour
    ('Hike 12 trails', 'All', 'On track', '9 of 12', 75, '#ffe37a'),
    ('Swim 2 times a week', ['Fi'], 'Hit last week', '2 of 2', 100, PEOPLE['Fi']),
    ('Ride a bike without help', ['Wren'], 'On track', 'Step 2 of 4', 50, PEOPLE['Wren']),
    ('Walk after dinner', ['Alex'], 'Missed yesterday', '4 of 7', 57, PEOPLE['Alex']),
]
GARDEN = [
    ('Grow our own tomatoes', ['Jo'], 'On track', '14 of 20 lb', 70, PEOPLE['Jo']),
    ('Plant 10 trees', 'All', 'Behind', '6 of 10', 60, '#ffe37a'),
]
CAMP = [
    ('Camp 4 nights', ['Alex', 'Jo'], 'Behind', '1 of 4', 25, '#ffe37a'),
    ('Light a campfire safely', ['Fi'], 'On track', 'Step 1 of 3', 33, PEOPLE['Fi']),
]


def lrow(name, who, status, num, pct, col):
    return '<div class="lr">%s<span class="nm">%s</span><span class="pill %s">%s</span><div class="thin" style="--p:%s"><b style="width:%d%%"></b></div><span class="nu" style="grid-column:2/4">%s</span></div>' % (
        faces(who), name, ST.get(status, ''), status, col, pct, num)


def all_list(n):
    body = ('<div class="sl"><div class="gh"><span class="link gname">Outdoors</span><span>4 goals</span></div>' + ''.join(lrow(*r) for r in OWN)
            + '<div class="gh"><span class="link gname">Camping &rsaquo;</span><span>2 goals</span></div>' + ''.join(lrow(*r) for r in CAMP)
            + '<div class="gh"><span class="link gname">Garden &rsaquo;</span><span>2 goals</span></div>' + ''.join(lrow(*r) for r in GARDEN)
            + '</div><div class="lfoot">Beach week was put away on Aug 30. <span class="link" style="color:#1d1d27">See Put away</span></div>')
    return tile(n, 'c2 r3', 'Everything in here', body, '8 goals')


def summary(n, cls='c2'):
    strip = '<div class="strip"><b style="flex:4;background:#ffe37a"></b><b style="flex:1;background:#9be7b8"></b><b style="flex:3;background:#ff8a70"></b></div>'
    cells = ''.join('<div><div class="fig"><span class="v sv">%s</span></div><div class="cnt"><span><i style="background:%s"></i>%s</span></div></div>' % x for x in [('4', '#ffe37a', 'on track'), ('1', '#9be7b8', 'hit last week'), ('2', '#ff8a70', 'behind'), ('1', '#ff8a70', 'missed yesterday')])
    return tile(n, cls, 'How Outdoors is going', strip + '<div style="display:grid;grid-template-columns:repeat(4,1fr);gap:12px;flex:1;align-items:center">' + cells + '</div><div class="q">8 goals open, 1 done. Counted inside Camping and Garden too. Never a percent.</div>', '')


def example(n):
    return tile(n, 'c1', 'Done in Outdoors', '<div style="display:flex;flex-direction:column;align-items:center;gap:10px;flex:1;justify-content:center"><div class="ring" style="--p:#9be7b8;--v:11%"><div>1 of 9</div></div><span class="q" style="text-align:center">An example. A parent can change it.</span></div>', '')


def square(n):
    return '<div class="t c1 add"><span class="n">%d</span><span class="plus">+</span>Add a widget<span class="q" style="font-size:18px">Suggested: what\'s due, recent activity, the note</span></div>' % n


def cont_header(parent=True, fixed=False, up='2026', title='Outdoors', crumb='Goals &rsaquo; 2026 &rsaquo; Outdoors &middot; Jan 1 to Dec 31, 2026'):
    if fixed:
        r = '<span class="pill">Put away on Aug 30, 2026</span>'
        back = '<a class="btn">&larr; Put away</a>'
    else:
        r = ('<a class="quiet">Put away</a><a class="btn">Arrange</a>' if parent else '') + '<a class="btn">Add a heading</a><a class="btn dk">+ Add a goal</a>'
        back = '<a class="btn">&larr; %s</a>' % up
    who = 'Signed in as Jo, a parent' if parent else 'Fi is here'
    return '<div class="hd"><div class="l">%s<div><h1>%s</h1><div class="crumb">%s &middot; %s</div></div></div><div class="r">%s</div></div>' % (back, title, crumb, who, r)


TILES = [
    ('Outdoors', 'All', 'Hike 12 trails', 'On track', '9', 'of 12 trails by Dec 31', 75, 74, '1 more this month &middot; last Dec 14', 'Streak 5 months', ['on'] * 5 + [''], '+ 1', '#ffe37a'),
    ('Outdoors', ['Fi'], 'Swim 2 times a week', 'Hit last week', '2', 'of 2 this week', 100, None, 'Done for this week &middot; last yesterday', 'Streak 6 weeks', ['on'] * 6, '+ 1', PEOPLE['Fi']),
    ('Outdoors', ['Wren'], 'Ride a bike without help', 'On track', '2', 'of 4 steps &middot; gliding', 50, 45, 'Next: pedal to the corner &middot; last Dec 19', 'Best 2 steps a month', ['on', 'on', '', ''], 'Tick', PEOPLE['Wren']),
    ('Camping', ['Alex', 'Jo'], 'Camp 4 nights', 'Behind', '1', 'of 4 nights by Dec 31', 25, 97, '3 more by Dec 31 &middot; last Jul 12', 'Best 1 night', ['on', 'no', 'no', ''], '+ 1', '#ffe37a'),
]


def cont_tiles(num=True):
    k = [2, 3, 4, 5] if num else [0, 0, 0, 0]
    return ''.join(goal_tile(k[i], *t) for i, t in enumerate(TILES))


css = '.page{--p:#ffe37a}' + EX
GRID = '<div class="grid">%s</div>'

# 1. Container page, full (parent)
full = all_list(1) + cont_tiles() + summary(6) + example(7) + square(8)
open(B + 'V3Container.html', 'w').write(page('A container\'s page', cont_header(), GRID % full, css))

# 1. Container page, empty (parent)
emp_list = tile(1, 'c2 r3', 'Everything in here', '<div class="empty" style="display:flex;flex-direction:column;flex:1"><div class="ti">No goals here yet.</div><span class="m">Add a goal, or a heading with one goal for each.</span><a class="btn y cta" style="align-self:center">+ Add a goal</a></div>', '0 goals')
emp_sum = tile(2, 'c2', 'How Allowance is going', '<div class="strip"><b style="flex:1;background:#e6e3f2"></b></div><div class="m">No goals yet.</div><div class="q push">Counts by status show here once a goal is added.</div>', '')
emp_ex = tile(3, 'c1', 'Done in Allowance', '<div style="display:flex;flex-direction:column;align-items:center;gap:10px;flex:1;justify-content:center"><div class="ring" style="--p:#9be7b8;--v:0%"><div>0</div></div><span class="q" style="text-align:center">An example. A parent can change it.</span></div>', '')
emp = emp_list + emp_sum + emp_ex + square(4)
open(B + 'V3Container-empty.html', 'w').write(page('A container\'s page, empty', cont_header(up='2027', title='Allowance', crumb='Goals &rsaquo; 2027 &rsaquo; Allowance &middot; Jan 1 to Dec 31, 2027'), GRID % emp, css))

# 2. First run
def fr_header(who, r=''):
    return '<div class="hd"><div class="l"><div><h1>Goals</h1><div class="crumb">%s</div></div></div><div class="r">%s</div></div>' % (who, r)


first = ('<div class="grid"><div class="t c2 empty" style="grid-column:3/5;grid-row:2"><span class="n">1</span>'
         '<div class="ti">Make your first container</div><span class="m">Goals sit in containers. Name one, then add goals to it.</span>'
         '<a class="btn y cta" style="align-self:center">+ Make a container</a></div></div>')
open(B + 'V3FirstRun.html', 'w').write(page('Goals, first run', fr_header('Signed in as Jo, a parent'), first, css))
others = ('<div class="grid"><div class="t c2 empty x" style="grid-column:3/5;grid-row:2"><span class="n">2</span>'
          '<div class="ti">No goals yet.</div><span class="m">A parent makes the first one.</span></div></div>')
open(B + 'V3FirstRun-others.html', 'w').write(page('Goals, first run, not a parent', fr_header('Fi is here, or nobody'), others, css))


def fld(l, inner): return '<div class="fld"><span class="lab">%s</span>%s</div>' % (l, inner)
def inp(t, ph=False): return '<div class="in"%s>%s</div>' % (' style="color:#8a8a99"' if ph else '', t)


form = ('<div class="scrim"></div><div class="panel" style="width:900px"><span class="n" style="top:-14px;left:-14px">3</span><h3>New container</h3>'
        + fld('Name', inp('2027'))
        + fld('Note, optional', inp('Say yes to more things outside.'))
        + '<div class="fr">' + fld('Starts, optional', inp('Jan 1, 2027')) + fld('Ends, optional', inp('Dec 31, 2027')) + '</div>'
        + '<span class="q">Dates are for information and for looking back. A goal inside may start or end outside them.</span>'
        + fld('Where it sits', '<div class="pills"><span class="opt sel">At the top of Goals</span></div><span class="q">Inside another container is offered once there is one.</span>')
        + '<div style="display:flex;gap:14px;margin-top:auto"><a class="btn y cta">Make the container</a><a class="btn cta">Cancel</a></div></div>')
open(B + 'V3FirstRun-form.html', 'w').write(page('New container', fr_header('Signed in as Jo, a parent'), first + form, css + FORM_CSS))

# 3. Put away sheet, over the container page
def prow(name, who, now, choice, then):
    return '<div class="pr"><div class="nm">%s<span>%s</span></div><div class="seg2"><span class="%s">Keep going</span><span class="%s">Close</span></div><small>%s</small><div class="then">%s</div></div>' % (
        faces(who), name, 'sel' if choice == 'keep' else '', 'sel' if choice == 'close' else '', now, then)


def where(c): return '<span class="q" style="font-size:20px">to</span><span class="sel2">%s &#9662;</span>' % c
def outcome(sel, again=None):
    o = ''.join('<span class="opt oc%s">%s</span>' % (' sel' if x == sel else '', x) for x in ['Reached', 'Missed', 'Dropped', 'Replaced'])
    a = '<span class="tick" style="margin-left:8px"><i class="%s"></i>Do again in 2027</span>' % ('on' if again else '') if again is not None else ''
    return '<div class="pills">%s</div>%s' % (o, a)


sheet = ('<div class="scrim"></div><div class="panel"><span class="n" style="top:-14px;left:-14px">9</span><h3>Put away Outdoors</h3>'
         '<span class="q">8 goals are still running in here, Camping and Garden included. Choose for each. All of it is done today, Dec 22, 2026.</span>'
         '<div class="sl">'
         + prow('Hike 12 trails', 'All', 'On track, 9 of 12, ends Dec 31', 'close', outcome('Missed', True))
         + prow('Swim 2 times a week', ['Fi'], 'Hit last week, no end date', 'keep', where('2027 &rsaquo; Outdoors'))
         + prow('Ride a bike without help', ['Wren'], 'On track, step 2 of 4, no end date', 'keep', where('2027 &rsaquo; Outdoors'))
         + prow('Walk after dinner', ['Alex'], 'Missed yesterday, no end date', 'close', outcome('Dropped'))
         + prow('Camp 4 nights', ['Alex', 'Jo'], 'Behind, 1 of 4, ends Dec 31', 'close', outcome('Missed', False))
         + prow('Light a campfire safely', ['Fi'], 'On track, step 1 of 3, no end date', 'keep', where('2027 &rsaquo; Outdoors'))
         + prow('Grow our own tomatoes', ['Jo'], 'On track, 14 of 20 lb, no end date', 'keep', where('2027 &rsaquo; Outdoors'))
         + prow('Plant 10 trees', 'All', 'Behind, 6 of 10, ended Nov 30', 'close', outcome('Missed', False))
         + '</div><div class="sum push"><b>3 tiles leave the boards</b>: 2 on this page and 1 on the main Goals page. They come back where they were if Outdoors is brought back. Everything stays in the Put away list.</div>'
         '<div class="pfoot" style="display:flex;gap:14px;align-items:center"><a class="btn y cta">Put away Outdoors</a><a class="btn cta">Cancel</a><span class="q" style="margin-left:auto">Every goal has a choice.</span></div></div>')
open(B + 'V3PutAwaySheet.html', 'w').write(page('Put away a container', cont_header(), GRID % full + sheet, css + FORM_CSS))

# 3. Put away list
def pl(name, who, ended, ec, dates, act=''):
    return '<div class="pl"><div style="display:flex;gap:12px;align-items:center">%s<div><b>%s</b></div></div><div class="hide">%s</div><div><span class="pill %s">%s</span></div><div><small>%s</small></div><div>%s</div></div>' % (
        faces(who), name, ', '.join(who) if who != 'All' else 'Everyone', ec, ended, dates, act)


def pgrp(title, sub, acts):
    return '<div class="pg"><div class="t1">%s<small>%s</small></div><div class="acts">%s</div></div>' % (title, sub, acts)


again = '<a class="btn sm">Do this again</a>'
lst = ('<div class="sec">Put away, newest first</div>'
       + pgrp('Beach week', 'In 2026 &rsaquo; Outdoors &middot; put away Aug 30, 2026 &middot; held 3 goals', '<a class="btn sm">Open its page</a><a class="btn sm y">Bring back</a>')
       + pl('Swim in the sea every day', ['Fi', 'Wren'], 'Reached', 'g', 'Aug 23 to Aug 30, 2026', again)
       + pl('Build a sandcastle', 'All', 'Reached', 'g', 'Aug 23 to Aug 30, 2026', again)
       + pl('Learn to bodyboard', ['Alex'], 'Missed', 'c', 'Aug 23 to Aug 30, 2026', again)
       + pgrp('2025', 'At the top &middot; put away Jan 4, 2026 &middot; held 3 goals', '<a class="btn sm">Open its page</a><a class="btn sm y">Bring back</a>')
       + pl('Read 20 books', ['Fi'], 'Reached', 'g', 'Jan 1 to Dec 12, 2025', again)
       + pl('Save for a bike', ['Wren'], 'Replaced', '', 'Mar 1 to Oct 2, 2025')
       + pl('Plant a garden', ['Jo'], 'Dropped', '', 'Apr 1 to Jun 20, 2025')
       + '<div class="sec">Closed goals in live containers</div>'
       + pgrp('2026 &rsaquo; Outdoors', 'Still live', '')
       + pl('Climb the big hill', 'All', 'Reached', 'g', 'Jan 1 to May 9, 2026', again)
       + pgrp('2026 &rsaquo; Home', 'Still live', '')
       + pl('Clear the garage', ['Alex', 'Jo'], 'Reached', 'g', 'Feb 1 to Mar 15, 2026', again)
       + pl('Paint the fence', ['Alex', 'Fi'], 'Dropped', '', 'Apr 4 to Jun 1, 2026'))
lt = '<div class="t c6 r3"><span class="n">10</span><h2>Put away<span>2 containers, 8 goals</span></h2><div style="overflow:hidden;display:flex;flex-direction:column">%s</div></div>' % lst
ph = '<div class="hd"><div class="l"><a class="btn">&larr; Goals</a><div><h1>Put away</h1><div class="crumb">Goals &rsaquo; Put away &middot; Signed in as Jo, a parent</div></div></div><div class="r"></div></div>'
open(B + 'V3PutAwayList.html', 'w').write(page('Put away', ph, GRID % lt, css))
le = '<div class="t c2 empty x" style="grid-column:3/5;grid-row:2"><span class="n">11</span><div class="ti">Nothing has been put away.</div><span class="m">A container or goal that is put away is kept here.</span></div>'
open(B + 'V3PutAwayList-empty.html', 'w').write(page('Put away, empty', ph, GRID % le, css))

# 4. The way in: the approved main page, unchanged but for the numbered parts
def mtile(kind, cont, who, title, draw, line, status, sc, hl=False, num=0):
    c = '<span class="%s"><span class="link">%s</span> &rsaquo;</span>' % ('hl' if hl else '', cont)
    n = '<span class="n">%d</span>' % num if num else ''
    return '<div class="t mt">%s<div class="top"><span class="cn" style="display:flex;align-items:center"><span class="kind">%s</span>%s</span>%s</div><div class="ti">%s</div>%s<div class="foot push"><span class="m" style="font-size:22px">%s</span><span class="pill %s">%s</span></div></div>' % (
        n, kind, c, faces(who), title, draw, line, sc, status)


def mk(items, cls=''):
    return '<div class="mk">%s</div>' % ''.join('<span class="%s">%s</span>' % (c, l) for l, c in items)


months = 'JFMAMJJASOND'
mg = ('<div class="sect">Together <span style="color:#4a4a5a;text-transform:none;letter-spacing:0">&middot; 3 money goals sit behind the parent PIN</span></div>'
      + mtile('Reach a number', 'Outdoors', 'All', '12 family adventures', mk([(m, '') for m in months]), 'Starts in January', 'Pick the first', 'y', True, 12)
      + mtile('Stay under', 'Money', ['Alex', 'Jo'], 'Eating out', mk([(m, 'on' if i == 0 else ('c' if i == 11 else '')) for i, m in enumerate(months)]), 'Under the limit 1 of 12 months', 'Limit reached', 'c')
      + mtile('Make time', 'Us two', ['Alex', 'Jo'], 'Date night, once a month', mk([(m, 'on' if i in (0, 1, 9) else ('y' if i == 11 else '')) for i, m in enumerate(months)]), '6 weeks without one', 'Plan one', 'y')
      + mtile('Look forward', 'Holidays', 'All', 'Winter break', '<div class="fig"><span class="v">11</span><span class="w">sleeps &middot; Friday, Dec 25</span></div>', 'Still to do: wrap presents', '2 of 3 ready', '')
      + ''.join('<div class="who">%s %s <span>%s</span></div>' % (av(p), p, g) for p, g in [('Alex', '2 goals'), ('Jo', '1 goal'), ('Fi', '2 goals'), ('Wren', '2 goals')])
      + '<div class="t x"><b style="font-size:26px">A private goal</b><span class="m">Only Alex sees this one.</span></div>'
      + mtile('Follow a plan', 'Running', ['Jo'], 'Half marathon in March', '<div class="fig"><span class="v">1</span><span class="w">of 3 runs this week</span></div>' + thin(15, PEOPLE['Jo'], 18), 'Week 2 of 13 &middot; 1 of 3 runs', 'On track', 'y')
      + mtile('Reach a number', 'Learning', ['Fi'], 'Read 20 books', '<div class="fig"><span class="v">12</span><span class="w">of 20 books</span></div>' + thin(60, PEOPLE['Fi'], 58), '12 read &middot; 8 to go', 'On track', 'y')
      + mtile('Follow a plan', 'Outdoors', ['Wren'], 'Ride a bike without help', '<div class="fig"><span class="v">2</span><span class="w">of 4 steps</span></div>' + thin(50, PEOPLE['Wren'], 45), 'Step 2 of 4 &middot; gliding', 'On track', 'y')
      + mtile('Keep a rhythm', 'Outdoors', ['Alex'], 'Move 3 times a week', mk([(d, 'on' if i == 0 else '') for i, d in enumerate('MTWTFSS')]), '1 of 3 this week', 'On track', 'y')
      + '<div class="t x"><b style="font-size:26px">Something just for me</b><span class="m">Not about parenting or work</span><a class="btn y">+ Add a goal</a></div>'
      + mtile('Keep a rhythm', 'Outdoors', ['Fi'], 'Swim 2 times a week', mk([(d, 'p' if i in (0, 2) else '') for i, d in enumerate('MTWTFSS')]).replace('<div class="mk">', '<div class="mk" style="--p:#9be7b8">'), '2 of 2 this week', 'Hit last week', 'g')
      + mtile('Make time', 'Us all', ['Wren', 'Jo'], 'One-on-one time', '<div class="fig"><span class="v" style="font-size:64px">Sat</span><span class="w">with Jo, Jan 9</span></div>', 'Once a month with each parent', 'Planned', ''))
import re
_k = [0]
def _ord(m):
    i = _k[0]; _k[0] += 1
    if i < 4: return m.group(0)
    j = i - 4
    o = 10 + j * 3 if j < 4 else (11 + (j - 4) * 3 if j < 8 else 12 + (j - 8) * 3)
    return m.group(0)[:-1] + ' style="--o:%d">' % o
mg = re.sub(r'<div class="(?:who|t mt|t x)">', _ord, mg)
mh = ('<div class="hd"><div class="l"><div><h1>Our goals</h1><div class="crumb">Signed in as Jo, a parent</div></div></div><div class="r">'
      '<span class="hl" style="position:relative"><span class="n" style="top:-34px;left:-44px">13</span><a class="quiet">Put away</a></span><a class="btn">Look back</a><a class="btn">Arrange</a><a class="btn dk">+ New goal</a></div></div>')
open(B + 'V3WayIn.html', 'w').write(page('Main Goals page, the way in', mh, '<div class="mg">%s</div>' % mg, css))

# 4. Gallery: a parent adds a container tile (decision 34)
def ctile(num=0, cls='c2'):
    n = '<span class="n">%d</span>' % num if num else ''
    rows = (lrow('Hike 12 trails', 'All', 'On track', '9 of 12', 75, '#ffe37a') + lrow('Swim 2 times a week', ['Fi'], 'Hit last week', '2 of 2', 100, PEOPLE['Fi']))
    return '<div class="t %s">%s<h2><span class="link">Outdoors</span> &rsaquo;<span class="pill y" style="font-size:16px;text-transform:none;letter-spacing:0">4 on track, 2 need a look</span></h2>%s<div class="q">and 3 more, and Camping</div></div>' % (cls, n, rows)


gal = ('<div class="scrim"></div><div class="panel" style="width:980px;bottom:auto"><span class="n" style="top:-14px;left:-14px">14</span><h3>Add a widget</h3>'
       '<div class="sec" style="padding-top:0">Goals</div><div class="gal">'
       '<div class="g pick"><b>A container</b><small>Its name, its counts, a row and a bar for each thing directly inside. Tapping opens its page.</small>'
       '<span class="lab">Which</span><div class="pills"><span class="opt sel">2026 &rsaquo; Outdoors</span><span class="opt">2026 &rsaquo; Home</span><span class="opt">2027</span></div>'
       '<span class="lab">Size</span><div class="pills"><span class="opt sel">2x1</span><span class="opt">1x1</span><span class="opt">2x2</span></div></div>'
       '<div class="g">' + ctile(0, '').replace('class="t ', 'class="') + '</div>'
       '<div class="g"><b>How it is going</b><small>Counts by status, never a percent</small></div><div class="g"><b>What is due</b><small>What is still asked this week</small></div>'
       '<div class="g"><b>A goal</b><small>One goal in its drawing</small></div><div class="g"><b>A container\'s note</b><small>In the family\'s words</small></div>'
       '</div><div style="display:flex;gap:14px;margin-top:12px"><a class="btn y cta">Add it</a><a class="btn cta">Cancel</a></div></div>')
open(B + 'V3WayIn-gallery.html', 'w').write(page('Main Goals page, adding a container tile', mh.replace('<span class="n" style="top:-34px;left:-44px">13</span>', ''), '<div class="mg">%s</div>%s' % (mg.replace('<span class="n">12</span>', ''), gal), css + FORM_CSS))
