"""A person's goals page and the look-back (COL-78, G10 and G12). Run: python3 gen_v3_person_lookback.py
Writes ../boards/V3Person.html, V3Person-timeaway.html, V3Lookback.html"""
from gen_v3_common import *
EX='''.gt{justify-content:space-between}.gt .ti{font-family:Fredoka;font-size:32px;font-weight:600;line-height:1.1}.mini{height:36px;border:3px solid #1d1d27;border-radius:999px;background:#fff;overflow:hidden;position:relative}.mini b{position:absolute;inset:0 auto 0 0;background:var(--p)}
.panel{position:absolute;right:44px;top:150px;width:760px;bottom:44px;background:#fff;border:3px solid #1d1d27;border-radius:32px;box-shadow:8px 8px 0 #1d1d27;padding:28px;display:flex;flex-direction:column;gap:16px;z-index:5}
.panel h3{margin:0;font-family:Fredoka;font-size:38px}.scrim{position:absolute;inset:0;background:rgba(29,29,39,.25);z-index:4}
.rng{display:flex;gap:10px;flex-wrap:wrap}.rng .opt{font-size:22px;padding:6px 18px}.lh{font-family:Fredoka;font-size:30px;font-weight:600;padding-top:6px;display:flex;justify-content:space-between;border-bottom:3px solid #1d1d27}
.ln{display:grid;grid-template-columns:1.6fr 1fr 1fr 2fr 2fr;gap:16px;align-items:center;padding:12px 0;border-bottom:2px solid #e6e3f2;font-size:22px}.ln b{font-size:24px}.ln small{display:block;color:#4a4a5a;font-size:18px;font-weight:700}
.ln.h{font-size:16px;font-weight:800;text-transform:uppercase;letter-spacing:1px;color:#4a4a5a;border-bottom:3px solid #1d1d27;padding:6px 0}
@media (max-width:700px){.panel{position:static;width:auto;margin-top:16px}.scrim{display:none}.ln{grid-template-columns:1fr 1fr;font-size:16px}.ln.h{display:none}.ln b{font-size:18px}.gt .ti{font-size:24px}}'''
def goalt(n,who,title,status,stc,pct,line):
    return tile(n,'c2 gt','%s'%who,'<div class="ti">%s</div><div class="mini" style="--p:%s"><b style="width:%d%%"></b></div><div style="display:flex;justify-content:space-between;align-items:center"><span class="m">%s</span><span class="pill %s">%s</span></div>'%(title,PEOPLE[who],pct,line,stc,status),'')
def header(parent):
    r='<span class="pill">Philip, 9</span>'+('<a class="btn">Time away</a>' if parent else '')+'<a class="btn">Arrange</a><a class="btn dk">+ New goal</a>'
    return '<div class="hd"><div class="l"><a class="btn">&larr; Goals</a>%s<div><h1>Philip\'s goals</h1><div class="crumb">%s</div></div></div><div class="r">%s</div></div>'%(av('Philip'),'Signed in as Haley, a parent' if parent else 'Signed in',r)
allrows=[('Read 20 books','On track','y',60),('Piano, 150 minutes a week','On track','y',63),('Swim 2 times a week','Hit last week','g',100),('Clean my room every day','Missed yesterday','c',40),('Learn 50 spelling words','Behind','c',22),('Plan the summer trip (with Haley)','Due in 41 days','y',43)]
allt=tile(1,'c2 r3','All of Philip\'s goals','<div style="overflow:hidden">%s</div>'%''.join('<div class="row" style="flex-direction:column;align-items:stretch;gap:6px"><div style="display:flex;justify-content:space-between"><b>%s</b><span class="pill %s">%s</span></div><div class="mini" style="--p:%s"><b style="width:%d%%"></b></div></div>'%(a,c,b,PEOPLE['Philip'],p) for a,b,c,p in allrows),'6 goals')
tiles=allt+goalt(2,'Philip','Read 20 books','On track','y',60,'12 of 20')+goalt(3,'Philip','Piano, 150 minutes a week','On track','y',63,'95 of 150 min')+goalt(4,'Philip','Swim 2 times a week','Hit last week','g',100,'2 of 2 this week')+goalt(5,'Philip','Clean my room every day','Missed yesterday','c',40,'4 of 7 this week')\
 +tile(6,'c2','Coming due','<div class="row">%s<div><b>Learn 50 spelling words</b><small>Share due Dec 31</small></div><em>4 to go</em></div><div class="row">%s<div><b>Read 20 books</b><small>Share due Dec 31</small></div><em>1 to go</em></div>'%(av('Philip',True),av('Philip',True)),'next 7 days')\
 +tile(7,'c2 x','','<b style="font-size:26px">This is Philip\'s page</b><span class="m">A parent can change it with Arrange.</span>')
css='.page{--p:%s}'%PEOPLE['Philip']+EX
open('../boards/V3Person.html','w').write(page('Person goals',header(True),'<div class="grid">%s</div>'%tiles,css))
away=''.join('<div class="row" style="padding:14px 0"><div><b>%s</b><small>%s</small></div><a class="btn" style="height:44px;font-size:18px">Undo</a></div>'%x for x in [('Dec 26 to Jan 2','Family trip. Nothing is due and no streak breaks.'),('Mar 10 to Mar 12','Sick days')])
panel='<div class="scrim"></div><div class="panel"><h3>Time away for Philip</h3><span class="q">Days away are skipped: nothing comes due and no streak breaks.</span>%s<div class="lab" style="margin-top:10px">Add days away</div><div class="fr"><div class="fld"><span class="lab">From</span><div class="in">Jul 3, 2027</div></div><div class="fld"><span class="lab">To</span><div class="in">Jul 10, 2027</div></div></div><div class="fld"><span class="lab">Note, optional</span><div class="in">Camp</div></div><a class="btn y push" style="align-self:flex-start;height:72px;font-size:26px">Save time away</a></div>'%away
open('../boards/V3Person-timeaway.html','w').write(page('Person goals, time away',header(True),'<div class="grid">%s</div>%s'%(tiles,panel),css+FORM_CSS))
# Look-back
def line(n,sub,who,span,res,rc,stand,inside):
    return '<div class="ln"><div><b>%s</b><small>%s</small></div><div>%s %s</div><div>%s</div><div><span class="pill %s">%s</span><small>%s</small></div><div>%s</div></div>'%(n,sub,av(who,True),who,span,rc,res,stand,inside)
def sec(t,r,lines): return '<div class="lh"><span>%s</span><span style="font-size:22px">%s</span></div>'%(t,r)+lines
body=''.join([
 '<div class="ln h"><div>Goal</div><div>Who</div><div>Ran</div><div>Result</div><div>Inside these dates</div></div>',
 sec('Body and energy','2 of 3 reached',
  line('Run 3 times a week','Every week','Colton','Jan 1 to now','Going','y','Hit 41 of 51 weeks','41 weeks hit, 10 missed')
  +line('Swim 2 times a week','Every week','Philip','Mar 1 to now','Going','g','Hit 30 of 42 weeks','30 weeks hit')
  +line('Screen time under 10 hours','Every week','Winston','Jan 1 to now','Going','y','Under in 44 of 51','7 weeks over')),
 sec('Learning','1 of 2 reached',
  line('Read 20 books','By Dec 31','Philip','Jan 1 to Dec 12','Reached','g','20 of 20, finished Dec 12','20 books')
  +line('Learn 50 spelling words','By Dec 31','Winston','Jan 1 to now','Behind','c','38 of 50','38 words')),
 sec('Family','1 reached, 1 dropped',
  line('Plan the summer trip','By Aug 2','Haley','Mar 1 to Aug 2','Reached','g','All 7 steps done','7 steps')
  +line('Walk after dinner','Every day','Colton','Jan 1 to Mar 3','Dropped','','Stopped on Mar 3','61 of 62 days'))])
rng='<div class="rng"><span class="opt sel">This year</span><span class="opt">Last year</span><span class="opt">Last 90 days</span><span class="opt">Summer trip dates</span><span class="opt">Pick dates</span></div>'
lb=tile(1,'c4 r3','Goals, Jan 1 to Dec 22, 2026',body,'all of the family')
side=tile(2,'c2','Range',rng+'<div class="fr"><div class="fld"><span class="lab">From</span><div class="in">Jan 1, 2026</div></div><div class="fld"><span class="lab">To</span><div class="in">Dec 22, 2026</div></div></div>','')\
 +tile(3,'c2','The year in numbers','<div class="kv"><b>Reached</b><span>4</span><b>Going</b><span>3</span><b>Behind</b><span>1</span><b>Dropped</b><span>1</span></div>','')\
 +tile(4,'c2','Show','<div class="pills"><span class="opt sel">Everyone</span><span class="opt">Colton</span><span class="opt">Haley</span><span class="opt">Philip</span><span class="opt">Winston</span></div><span class="q">Only goals you may see are listed.</span>','')
h='<div class="hd"><div class="l"><a class="btn">&larr; Goals</a><div><h1>Look back</h1><div class="crumb">What happened over a stretch of days</div></div></div><div class="r"><a class="btn">Print</a></div></div>'
open('../boards/V3Lookback.html','w').write(page('Look back',h,'<div class="grid">%s%s</div>'%(lb,side),FORM_CSS+EX))
