"""Opened goal, one board per kind (COL-78, G4+G5). Run: python3 gen_v3_goal_opened.py
Writes ../boards/V3GoalOpened-<kind>.html for number, rhythm, under, time, forward."""
from gen_v3_common import *
def segs(n,on): return ''.join('<i class="seg%s"></i>'%(' on' if i<on else '') for i in range(n))
def cols(vals,labels,maxv,h=300,state=None):
    o=''
    for i,(v,l) in enumerate(zip(vals,labels)):
        cls=(state[i] if state else '')
        o+='<div class="col"><b class="%s" style="height:%dpx"></b><span>%s</span></div>'%(cls,max(4,int(v/maxv*h)),l)
    return o
def add(n): return '<div class="t x c2"><span class="n">%d</span><b style="font-size:28px">+ Add a tile</b><span class="m">Parents only, in Arrange</span></div>'%n
def hdr(title,crumb,kind,who,status,stc):
    return '<div class="hd"><div class="l"><a class="btn">&larr; Goals</a><div><h1>%s</h1><div class="crumb">%s</div></div></div><div class="r"><span class="pill dk">%s</span>%s<span style="font-size:22px;font-weight:800">%s</span><span class="pill %s">%s</span><a class="btn">Arrange</a><a class="btn">Edit goal</a></div></div>'%(title,crumb,kind,av(who),who,stc,status)
def about(n,rows_):
    return tile(n,'c2','About this goal','<div class="kv">%s</div>'%''.join('<b>%s</b><span>%s</span>'%r for r in rows_))
def people(n,who,others):
    inner='<div class="row" style="border:0">%s<div><b>%s</b><small>Owner</small></div></div>'%(av(who,True),who)
    for o in others: inner+='<div class="row" style="border:0">%s<div><b>%s</b><small>Helps</small></div></div>'%(av(o,True),o)
    return tile(n,'c1','People',inner)
def board(slug,title,crumb,kind,who,status,stc,tiles):
    html=page(title,hdr(title,crumb,kind,who,status,stc),'<div class="grid">%s</div>'%tiles,'.page{--p:%s}'%PEOPLE[who])
    open('../boards/V3GoalOpened-%s.html'%slug,'w').write(html)
mo=['J','F','M','A','M','J','J','A','S','O','N','D']
# 1 Reach a number
board('number','Read 20 books','Relational health','Reach a number','Philip','On track','y',
 tile(1,'c2 r2','Read 20 books','<div class="big">12 <small>of 20</small></div><div class="bar">%s</div><div class="m push">8 to go &middot; 1 due each month</div><a class="btn y" style="align-self:flex-start;height:72px;font-size:26px">+ Finished a book</a>'%segs(20,12),'2027')
 +tile(2,'c2 r2','Books finished each month','<div class="cols">%s</div>'%cols([2,1,2,0,1,2,1,2,1,1,0,0],mo,2),'this year')
 +tile(3,'c2 r2','Recent','<div style="overflow:hidden">%s</div>'%rows([('The Wild Robot','Finished','Dec 20'),('Matilda','Finished','Dec 6'),('Holes','Finished','Nov 22'),("Charlotte's Web",'Finished','Nov 3'),('The BFG','Finished','Oct 18')],'Philip'),'last 30 days')
 +about(4,[('Why','Read more together at bedtime'),('Counted by','Tap when a book is finished'),('Ends','Dec 31, 2027'),('Who sees it','Everyone')])
 +tile(5,'c1','Pace','<div class="big" style="font-size:90px">+1</div><span class="m">book ahead of the month</span>')
 +people(6,'Philip',['Haley'])+add(7))
# 2 Keep a rhythm
board('rhythm','Run 3 times a week','Body and energy','Keep a rhythm','Colton','Hit last week','g',
 tile(1,'c2 r2','This week','<div class="big">2 <small>of 3 runs</small></div><div class="dots">%s</div><div class="m push">One more by Sunday. A week is hit or missed when it ends.</div><a class="btn y" style="align-self:flex-start;height:72px;font-size:26px">+ I ran</a>'%''.join('<i class="dot%s"></i>'%(' on' if i<2 else '') for i in range(3)),'Dec 21 to 27')
 +tile(2,'c2 r2','Last 12 weeks','<div class="cols">%s</div><div class="q">Full bar = hit. Coral = missed.</div>'%cols([3,3,2,3,3,3,3,1,3,3,3,3],['%d'%w for w in range(40,52)],3,300,['','','bad','','','','','bad','','','','']),'hit 10 of 12')
 +tile(3,'c2 r2','Streak','<div class="big">4 <small>weeks in a row</small></div><div class="m">Best: 9 weeks, in June</div><div class="row" style="border:0">%s<div><b>Run, 5.2 km</b><small>Today</small></div><em>Mon</em></div><div class="row" style="border:0">%s<div><b>Run, 4.8 km</b><small>Last week</small></div><em>Sat</em></div>'%(av('Colton',True),av('Colton',True)),'')
 +about(4,[('Why','Keep my head clear'),('Counted by','Tap, or a watch later'),('Each week','3 runs, any days'),('Who sees it','Everyone')])
 +tile(5,'c1','Pace','<div class="big" style="font-size:90px">1</div><span class="m">run to go, 5 days left</span>')
 +people(6,'Colton',[])+add(7))
# 3 Stay under
board('under','Screen time under 10 hours a week','Body and energy','Stay under','Winston','Close to the limit','c',
 tile(1,'c2 r2','This week','<div class="big">8.5 <small>of 10 hours</small></div><div class="line"><b style="width:85%"></b><span class="cap" style="left:100%;margin-left:-6px"></span></div><div class="m push">1.5 hours left, 3 days to go. Going over is a miss.</div><a class="btn y" style="align-self:flex-start;height:72px;font-size:26px">+ Log screen time</a>','Dec 21 to 27')
 +tile(2,'c2 r2','Last 8 weeks','<div class="cols"><span class="capl" style="bottom:calc(10/12*300px + 34px)"></span>%s</div><div class="q">Coral means over the limit of 10 hours.</div>'%cols([9,10,11,8,12,9,7,8.5],['%d'%w for w in range(44,52)],12,300,['','','bad','','bad','','','']),'6 of 8 under')
 +tile(3,'c2 r2','Recent','<div style="overflow:hidden">%s</div>'%rows([('Tablet','2 hours','Today'),('Games','1.5 hours','Yesterday'),('Videos','1 hour','Sat'),('Games','2 hours','Fri'),('Tablet','2 hours','Thu')],'Winston'),'this week')
 +about(4,[('Why','Sleep better, more outside'),('Counted by','A parent logs it'),('Limit','10 hours a week'),('Who sees it','Parents and Winston')])
 +tile(5,'c1','Left','<div class="big" style="font-size:90px">1.5</div><span class="m">hours until Sunday</span>')
 +people(6,'Winston',['Haley'])+add(7))
# 4 Make time
board('time','Piano, 150 minutes a week','Learning','Make time','Philip','On track','y',
 tile(1,'c2 r2','This week','<div class="big">95 <small>of 150 min</small></div><div class="bar">%s</div><div class="m push">55 minutes to go, 3 days left</div><a class="btn y" style="align-self:flex-start;height:72px;font-size:26px">+ Add minutes</a>'%segs(15,9),'Dec 21 to 27')
 +tile(2,'c2 r2','Minutes each day','<div class="cols">%s</div>'%cols([30,0,25,40,0,0,0],['M','T','W','T','F','S','S'],40),'this week')
 +tile(3,'c2 r2','Recent','<div style="overflow:hidden">%s</div>'%rows([('Piano','40 minutes','Thu'),('Piano','25 minutes','Tue'),('Piano','30 minutes','Sun'),('Piano','35 minutes','Fri'),('Piano','20 minutes','Wed')],'Philip'),'last 7 days')
 +about(4,[('Why','Play the song for Grandma'),('Counted by','Minutes, added by hand'),('Each week','150 minutes'),('Who sees it','Everyone')])
 +tile(5,'c1','Pace','<div class="big" style="font-size:90px">on</div><span class="m">time for Thursday</span>')
 +people(6,'Philip',['Colton'])+add(7))
# 5 Look forward
board('forward','Plan the summer trip','Family','Look forward','Haley','Due in 41 days','y',
 tile(1,'c2 r2','Due Aug 2','<div class="big">41 <small>days to go</small></div><div class="bar">%s</div><div class="m push">3 of 7 steps done</div><a class="btn y" style="align-self:flex-start;height:72px;font-size:26px">&#10003; Mark a step done</a>'%segs(7,3),'')
 +tile(2,'c2 r2','Steps','<div style="overflow:hidden">%s</div>'%''.join('<div class="step"><i class="%s"></i>%s<em>%s</em></div>'%x for x in [('on','Pick the dates','Done Dec 2'),('on','Choose where','Done Dec 15'),('on','Ask for time off','Done Dec 20'),('','Book the cabin','Jan 15'),('','Book the car','Feb 1'),('','Make a packing list','Jul 1'),('','Pack','Aug 1')]),'')
 +tile(3,'c2 r2','Recent','<div style="overflow:hidden">%s</div>'%rows([('Ask for time off','Done','Dec 20'),('Choose where','Done','Dec 15'),('Pick the dates','Done','Dec 2')],'Haley'),'')
 +about(4,[('Why','Something to look forward to'),('Counted by','Tap a step when done'),('Due','Aug 2, 2027'),('Who sees it','Everyone')])
 +tile(5,'c1','Next step','<div class="m" style="font-size:30px">Book the cabin</div><span class="q">due Jan 15</span>')
 +people(6,'Haley',['Colton'])+add(7))
