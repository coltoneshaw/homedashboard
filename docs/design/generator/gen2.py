exec(open('./gen_base.py').read())
PEOPLE=[('c','C','Colton','1','#'),('h','H','Haley','1','#'),('p','P','Philip','3','V2Kid.dc.html'),('k','W','Winston','2','#')]
PATCH={
 'V2Reset.dc.html':[('[Kid 2]','Winston'),('font-weight:700;">2</span>','font-weight:700;">W</span>'),('Marathon by March','Half marathon in March'),('All 4 runs done','All 3 runs done'),
   ('About 10 minutes, all together','15 to 20 minutes, all together'),('Sunday, December 20','Sunday, December 13'),('Limit reached on the 14th','December is already spent'),
   ('7 weeks since the last one','6 weeks since the last one'),('5 sleeps to go','12 sleeps to go'),('Summer camp fund','12 family adventures'),('A little behind pace','Starts in January'),('Add extra','Pick the first')],
 'V2Kid.dc.html':[('4:30 · Swim lesson','5:00 · BJJ')],
 'V2NewGoal.dc.html':[('Marathon training · Learn to ride a bike · Finish the bathroom','Half marathon training · Learn to ride a bike · Estate plan'),
   ('Save for camp · Read 20 books · Run 500 miles','Van fund · Read 20 books · 12 family adventures'),
   ('<div style="font-size:23px;font-weight:700">{{ask1}}</div>','<div style="display:flex;align-items:center;gap:8px;font-size:23px;font-weight:700"><span>Which pillar?</span><span style="margin-left:auto;display:flex;gap:6px">'
     +''.join('<span style="background:#fff;color:#1d1d27;border-radius:999px;padding:4px 12px;font-size:16px;font-weight:800">'+x+'</span>' for x in ['Financial','Physical','Relational'])+'</span></div><div style="font-size:23px;font-weight:700">{{ask1}}</div>')]}
_page=page
def page(fname,title,body,script=NOSCRIPT):
    for a,b in PATCH.get(fname,[]):
        assert a in body, (fname,a)
        body=body.replace(a,b)
    _page(fname,title,body,script)
def topbar2(left,right='',h=76):
    return topbar(left,right).replace('height:92px','height:'+str(h)+'px',1)
SB='@BLK@padding:22px;'
def dots(ks,size=12):
    return ''.join('<span style="width:'+str(size)+'px;height:'+str(size)+'px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:2px solid @INK@;background:@'+k+'@"></span>' for k in ks)

# ---------- Today (denser) ----------
def today():
    g='<div style="display:grid;grid-template-columns:250px repeat(14,minmax(0,1fr));grid-template-rows:24px repeat(4,78px);row-gap:8px;align-items:center">'
    for i,hh in enumerate(['7','8','9','10','11','12','1','2','3','4','5','6','7','8']):
        g+=f('<span style="grid-row:1;grid-column:[[c]];font-size:17px;font-weight:800;color:@MUTE@;padding-left:6px;border-left:2px solid @LINE@">[[h]]</span>',c=i+2,h=hh)
    rows=[('c','C','Colton','1 to-do · move today','#'),('h','H','Haley','Run 3 miles today','#'),('p','P','Philip','3 jobs · BJJ at 5:00','V2Kid.dc.html'),('k','W','Winston','2 jobs · BJJ at 5:00','#')]
    for r,(k,l,n,sub,href) in enumerate(rows):
        g+=f('<a href="[[href]]" style="grid-row:[[r]];grid-column:1;display:flex;align-items:center;gap:12px;height:78px">[[av]]<span style="display:flex;flex-direction:column;gap:1px"><span style="@FD@font-size:26px;font-weight:700;line-height:1.1">[[n]]</span><span style="font-size:17px;font-weight:700;color:@MUTE@">[[sub]]</span></span></a>',href=href,r=r+2,av=av(l,'@'+k+'@',56),n=n,sub=sub)
        g+=f('<span style="grid-row:[[r]];grid-column:2 / span 14;height:78px;border-radius:18px;background:@BG@"></span>',r=r+2)
    EV='<span style="grid-row:[[r]];grid-column:[[c]] / span [[sp]];height:62px;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;justify-content:center;padding:0 8px;border:[[bw]] solid @INK@;border-radius:14px;background:[[bg]];line-height:1.12;overflow:hidden;white-space:nowrap"><span style="font-size:19px;font-weight:800">[[t]]</span><span style="font-size:16px;font-weight:700">[[tm]]</span></span>'
    for r,c,sp,t,tm,bg,bw in [(0,10,2,'Pickup','3:00','@c@','3px'),(0,15,1,'Bulls','8:00','@c@','3px'),(1,3,2,'Drop-off','8:15','@h@','3px'),(1,7,2,'Run · 3 mi','12:00','@h@','3px'),
                              (2,3,7,'School','8:00 to 3:00','#fff','2px'),(2,12,1,'BJJ','5:00','@p@','3px'),(3,3,7,'School','8:00 to 3:00','#fff','2px'),(3,12,1,'BJJ','5:00','@k@','3px')]:
        g+=f(EV,r=r+2,c=c,sp=sp,t=t,tm=tm,bg=bg,bw=bw)
    g+='<span style="grid-row:2 / span 4;grid-column:13 / span 2;align-self:stretch;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:2px;border:3px solid @INK@;border-radius:18px;background:@f@"><span style="@FD@font-size:25px;font-weight:700">Dinner</span><span style="font-size:17px;font-weight:800">at 6:00</span></span>'
    g+='<span style="grid-row:1 / span 5;grid-column:5;align-self:stretch;justify-self:start;width:5px;border-radius:3px;background:#e03131;z-index:2"></span></div>'
    tl=('<div style="grid-column:span 8;'+SB+'background:#fff;display:flex;flex-direction:column;gap:12px;min-height:0">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:24px"><span style="@LABEL@">Everyone\'s day</span><span style="font-size:17px;font-weight:700;color:@MUTE@">Red line is now · tap a face for your own day</span></div>'+g+'</div>')
    dinner=('<div style="'+SB+'background:@INK@;color:#fff;height:176px;flex-shrink:0;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@color:@f@">Dinner at 6:00 · BJJ night, keep it quick</div>'
        '<div style="@FD@font-size:34px;font-weight:700;line-height:1.1">Sheet-pan chicken fajitas</div>'
        '<div style="margin-top:auto;display:flex;gap:10px"><button style="height:46px;padding:0 20px;border-radius:999px;border:0;background:#fff;color:@INK@;font-size:19px;font-weight:800">Recipe</button><button style="height:46px;padding:0 20px;border-radius:999px;border:2px solid #fff;background:none;color:#fff;font-size:19px;font-weight:800">Send to phone</button></div></div>')
    dd=''.join('<span style="width:40px;height:40px;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;background:'+('@INK@' if i<5 else '#fff')+'"></span>' for i in range(7))
    chips=''.join('<span style="display:flex;align-items:center;gap:8px;font-size:19px;font-weight:800">'+av(l,'@'+k+'@',40,18)+c+'</span>' for k,l,c in [('c','C','4/5'),('h','H','4/5'),('p','P','4/7'),('k','W','3/5')])
    week=('<div style="'+SB+'background:@f@;flex:1;min-height:0;display:flex;flex-direction:column;gap:10px"><div style="@LABEL@">Friday family fun · this week\'s reward</div>'
        '<div style="@FD@font-size:30px;font-weight:700;line-height:1.1">2 more jobs for movie night</div><div style="display:flex;gap:8px">'+dd+'</div>'
        '<div style="margin-top:auto;display:flex;justify-content:space-between">'+chips+'</div></div>')
    DAYS=[('Mon','14',[('BJJ 5:00','pk')],'Chicken fajitas',1),('Tue','15',[('Appt 4:30','p')],'Freezer chili',0),('Wed','16',[('Colton away','c'),('BJJ 5:00','pk')],'Pasta bake',0),
          ('Thu','17',[('Colton away','c')],'Leftovers',0),('Fri','18',[('Early out','pk'),('Colton home','c'),('Family fun','f')],'Pizza and movie',0),
          ('Sat','19',[('Garcias stay','f')],'With the Garcias',0),('Sun','20',[('Cookie day','f'),('Weekly reset','f')],'Not planned yet',0)]
    cols=''
    for d,n,items,din,on in DAYS:
        its=''.join('<span style="display:flex;align-items:center;gap:5px;height:28px;box-sizing:border-box;background:#fff;border:2px solid @INK@;border-radius:10px;padding:0 6px;font-size:14px;font-weight:800;white-space:nowrap;overflow:hidden">'+dots(ks)+t+'</span>' for t,ks in items)
        cols+=('<div style="display:flex;flex-direction:column;gap:6px;min-width:0;box-sizing:border-box;border-radius:16px;padding:8px;background:'+('@f@;border:3px solid @INK@' if on else '@BG@;border:3px solid @BG@')+'">'
            '<span style="display:flex;align-items:baseline;gap:6px"><span style="@FD@font-size:22px;font-weight:700">'+d+'</span><span style="font-size:17px;font-weight:800">'+n+'</span></span>'+its+
            '<span style="margin-top:auto;font-size:15px;font-weight:700;color:@MUTE@;line-height:1.2">'+din+'</span></div>')
    strip=('<div style="grid-column:span 8;'+SB+'padding:20px 22px;background:#fff;display:flex;flex-direction:column;gap:10px;min-height:0">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:24px"><span style="@LABEL@">This week</span><span style="display:flex;align-items:center;gap:14px;font-size:16px;font-weight:700;color:@MUTE@"><span>Bottom line is dinner</span><span style="display:flex;align-items:center;gap:6px">'+dots('f')+'everyone</span><span>Dec 23 · Seven Fishes</span><span>Dec 25 · Christmas</span></span></div>'
        '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:10px">'+cols+'</div></div>')
    def prow(p,t): return '<a href="V2Year.dc.html" style="display:flex;align-items:center;height:48px;box-sizing:border-box;border:2px solid @INK@;border-radius:14px;padding:0 14px;font-size:18px;font-weight:700;white-space:nowrap;overflow:hidden"><span style="width:108px;flex-shrink:0;font-weight:800">'+p+'</span>'+t+'</a>'
    yr=('<div style="grid-column:span 4;'+SB+'padding:20px 22px;background:#fff;display:flex;flex-direction:column;gap:10px;min-height:0">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:44px"><span style="display:flex;align-items:baseline;gap:12px"><span style="@LABEL@">2027</span><span style="@FD@font-size:36px;font-weight:700;line-height:1">Intentional</span></span>'
        '<a href="V2Year.dc.html" style="display:inline-flex;align-items:center;height:44px;box-sizing:border-box;border:2px solid @INK@;border-radius:999px;padding:0 18px;font-size:17px;font-weight:800;background:@f@">Our year</a></div>'
        '<div style="display:flex;flex-direction:column;gap:8px">'+prow('Financial','Eating out · spent for December')+prow('Physical','Half marathon · week 2 of 13')+prow('Relational','Date night · 6 weeks without one')+'</div></div>')
    left='<h1 style="margin:0;@FD@font-size:68px;font-weight:700;line-height:1">10:05</h1><span style="@FD@font-size:30px;font-weight:500">Monday, December 14</span>'
    main='<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(12,minmax(0,1fr));grid-template-rows:464px minmax(0,1fr);gap:28px">'
    body=(topbar2(left,pill('34° and cloudy · high of 41°',fs=22)+pill('11 sleeps to Christmas',bg='@f@',fs=22))+main+tl+'<div style="grid-column:span 4;display:flex;flex-direction:column;gap:28px;min-height:0">'+dinner+week+'</div>'+strip+yr+'</div>'+dock('today'))
    page('V2Today.dc.html','Today',body)

# ---------- Goals by person ----------
def gcard(kind,pillar,owners,title,viz,foot,status=None,st='ok',href=None):
    tag='a' if href else 'div'
    stc={'ok':'#fff','push':'@f@','over':'@CORAL@'}[st]
    return ('<'+tag+(' href="'+href+'"' if href else '')+' style="height:204px;flex-shrink:0;box-sizing:border-box;border:3px solid @INK@;border-radius:24px;box-shadow:6px 6px 0 @INK@;background:#fff;padding:14px 18px;display:flex;flex-direction:column;gap:8px">'
      '<div style="display:flex;align-items:center;gap:10px;height:30px"><span style="background:@INK@;color:#fff;border-radius:999px;padding:3px 12px;font-size:14px;font-weight:800;white-space:nowrap">'+kind+'</span><span style="font-size:14px;font-weight:800;text-transform:uppercase;letter-spacing:1px;color:@MUTE@">'+pillar+'</span><span style="margin-left:auto;display:flex;gap:4px">'+owners+'</span></div>'
      '<div style="@FD@font-size:25px;font-weight:700;line-height:1.1;white-space:nowrap">'+title+'</div>'
      '<div style="flex:1;min-height:0;display:flex;align-items:center;gap:8px">'+viz+'</div>'
      '<div style="display:flex;align-items:center;justify-content:space-between;gap:10px;height:30px"><span style="font-size:16px;font-weight:700;white-space:nowrap">'+foot+'</span>'+(pill(status,stc,fs=15,extra='padding:3px 12px;') if status else '')+'</div></'+tag+'>')
def ghost(title,sub):
    return ('<div style="height:204px;flex-shrink:0;box-sizing:border-box;border:3px dashed @INK@;border-radius:24px;padding:14px 18px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;text-align:center">'
      '<div style="@FD@font-size:25px;font-weight:700">'+title+'</div><div style="font-size:17px;font-weight:700;color:@MUTE@">'+sub+'</div>'
      '<a href="V2NewGoal.dc.html" style="display:inline-flex;align-items:center;height:44px;border:2px solid @INK@;border-radius:999px;padding:0 18px;font-size:17px;font-weight:800;background:#fff">+ Add a goal</a></div>')
def boxes(n,done,col,h=30,r=7): return '<div style="flex:1;display:flex;gap:4px">'+''.join('<span style="flex:1;height:'+str(h)+'px;box-sizing:border-box;border:2px solid @INK@;border-radius:'+str(r)+'px;background:'+(col if i<done else '#fff')+'"></span>' for i in range(n))+'</div>'
def ladder(hs,done,col,now=None): return '<div style="flex:1;display:flex;align-items:flex-end;gap:5px;height:52px">'+''.join('<span style="flex:1;height:'+str(h)+'px;box-sizing:border-box;border:2px solid @INK@;border-radius:6px;background:'+(col if i<done else ('@INK@' if i==now else '#fff'))+'"></span>' for i,h in enumerate(hs))+'</div>'
def dayrow(plan,done,col): return '<div style="display:flex;gap:6px">'+''.join('<span style="width:34px;height:34px;box-sizing:border-box;border:2px solid @INK@;border-radius:10px;display:flex;align-items:center;justify-content:center;font-size:17px;font-weight:800;background:'+('@INK@;color:#fff' if i in done else (col if i in plan else '#fff'))+'">'+d+'</span>' for i,d in enumerate('MTWTFSS'))+'</div>'
HALF=[4,5,6,5,7,8,6,9,10,8,11,7,13.1]
def goals():
    A=lambda k,l: av(l,'@'+k+'@',30,14)
    FAM=av('All','@f@',30,11)
    mo='<div style="flex:1">'
    tog=(gcard('Reach a number','Relational',FAM,'12 family adventures',boxes(12,0,'@f@'),'Starts in January','Pick the first','push')
      +gcard('Stay under','Financial',A('c','C')+A('h','H'),'Eating out',mo+months({0:'yes',11:'now'})+'</div>','Under the limit 1 of 12 months','Limit reached','over')
      +gcard('Make time','Relational',A('c','C')+A('h','H'),'Date night, once a month',mo+months({0:'yes',1:'yes',9:'yes',11:'soon'})+'</div>','6 weeks without one','Plan one','push')
      +gcard('Look forward','Relational',FAM,'Christmas','<span style="@FD@font-size:50px;font-weight:700;line-height:0.9">11</span><span style="font-size:18px;font-weight:800">sleeps</span><span style="margin-left:auto;font-size:16px;font-weight:700;color:@MUTE@">Still to do: wrap presents</span>','Friday, December 25','2 of 3 ready'))
    lock=('<div style="height:204px;flex-shrink:0;box-sizing:border-box;border:3px solid @INK@;border-radius:24px;box-shadow:6px 6px 0 @INK@;background:@BG@;padding:14px 18px;display:flex;align-items:center;gap:16px">'
      '<span style="width:64px;height:64px;flex-shrink:0;border-radius:50%;background:@INK@;color:#fff;display:flex;align-items:center;justify-content:center">'+svg(ICON['money'],32)+'</span>'
      '<span style="display:flex;flex-direction:column;gap:4px"><span style="@FD@font-size:25px;font-weight:700">A private goal</span><span style="font-size:17px;font-weight:700;color:@MUTE@;line-height:1.25">Only Colton sees this one. It opens with his PIN, or on his phone.</span></span></div>')
    cols=[('c','C','Colton','2 goals',lock+gcard('Keep a rhythm','Physical',A('c','C'),'Move 3 times a week',dayrow([],[0],'@c@')+'<span style="margin-left:auto;font-size:16px;font-weight:700;color:@MUTE@">5-week streak</span>','1 of 3 this week','On track')),
          ('h','H','Haley','1 goal',gcard('Follow a plan','Physical',A('h','H'),'Half marathon in March',ladder([10+int(m*3) for m in HALF],1,'@h@',1),'Week 2 of 13 · 1 of 3 runs','On track','ok','V2GoalPlan.dc.html')+ghost('Something just for me','Not about parenting or work')),
          ('p','P','Philip','2 goals',gcard('Reach a number','Relational',A('p','P'),'Read 20 books',boxes(20,12,'@p@',34,5),'12 read · 8 to go','On track')+gcard('Keep a rhythm','Physical',A('p','P'),'BJJ, twice a week',dayrow([0,2],[],'@p@')+'<span style="margin-left:auto;font-size:16px;font-weight:700;color:@MUTE@">Today at 5:00</span>','0 of 2 this week','On track')),
          ('k','W','Winston','2 goals',gcard('Follow a plan','Physical',A('k','W'),'Ride a bike without help',ladder([16,28,40,52],1,'@k@',1),'Step 2 of 4 · gliding','On track')+gcard('Make time','Relational',A('k','W')+A('h','H'),'One-on-one time','<span style="@FD@font-size:24px;font-weight:700">Saturday with Mom</span>','Once a month with each parent','Planned'))]
    pc=''
    for k,l,n,cnt,cards in cols:
        pc+=('<div style="display:flex;flex-direction:column;gap:12px;min-width:0"><div style="display:flex;align-items:center;gap:12px;height:48px">'+av(l,'@'+k+'@',48,22)+'<span style="@FD@font-size:28px;font-weight:700">'+n+'</span><span style="font-size:17px;font-weight:700;color:@MUTE@">'+cnt+'</span></div>'+cards+'</div>')
    G4='display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:24px'
    main=('<div style="flex:1;min-height:0;display:flex;flex-direction:column;gap:10px">'
      '<div style="display:flex;align-items:center;gap:14px;height:28px"><span style="@LABEL@">Together</span><span style="display:flex;align-items:center;gap:6px;font-size:16px;font-weight:700;color:@MUTE@">'+svg(ICON['money'],18)+'3 money goals sit behind the parent PIN</span></div>'
      '<div style="'+G4+'">'+tog+'</div><div style="'+G4+';margin-top:12px">'+pc+'</div></div>')
    right=(pill('All pillars',bg='@INK@',fg='#fff',fs=18)+pill('Financial',fs=18)+pill('Physical',fs=18)+pill('Relational',fs=18)
        +linkpill('Our year','V2Year.dc.html',fs=20)+linkpill('Sunday reset','V2Reset.dc.html',fs=20)+linkpill('+ New goal','V2NewGoal.dc.html',bg='@f@',fs=20))
    body=topbar(h1('Our goals',60)+pill('Draft · agree them at the retreat',bg='@f@',fs=19),right)+main+dock('goals')
    page('V2Goals.dc.html','Goals',body)

# ---------- Our year ----------
def year():
    li=lambda t:'<div style="display:flex;gap:10px;font-size:19px;font-weight:700;line-height:1.3"><span style="width:10px;height:10px;margin-top:8px;flex-shrink:0;border-radius:50%;background:@f@"></span>'+t+'</div>'
    left=('<div style="grid-column:span 4;@BLK@background:@INK@;color:#fff;display:flex;flex-direction:column;gap:14px;min-height:0"><div style="@LABEL@color:@f@">Our word for 2027</div>'
      '<div style="@FD@font-size:84px;font-weight:700;line-height:1">Intentional</div>'
      '<div style="font-size:22px;font-weight:600;line-height:1.35">In 2027, we choose to live with purpose. We will be deliberate with our money, our health, our time and our relationships. We will focus on consistent progress, not perfection.</div>'
      '<div style="background:@f@;color:@INK@;border-radius:22px;padding:18px 20px;display:flex;flex-direction:column;gap:6px"><span style="@LABEL@">Our guiding question</span><span style="@FD@font-size:29px;font-weight:700;line-height:1.2">Does this choice move us toward the kind of family we want to be?</span></div>'
      '<div style="margin-top:auto;display:flex;flex-direction:column;gap:6px"><span style="@LABEL@color:@f@">How we decide</span>'+li('Count the money, time and energy cost.')+li('Everyone gets a voice. Nobody is handed a goal.')+li('Leave room for rest, fun and the unexpected.')+'</div></div>')
    def chip(t,owners,href='V2Goals.dc.html'): return '<a href="'+href+'" style="display:inline-flex;align-items:center;gap:8px;height:44px;box-sizing:border-box;background:#fff;border:2px solid @INK@;border-radius:999px;padding:0 14px 0 8px;font-size:18px;font-weight:800;white-space:nowrap">'+owners+t+'</a>'
    A=lambda k,l: av(l,'@'+k+'@',28,13)
    FAM=av('All','@f@',28,10)
    def pil(name,mean,n,chips): return ('<div style="'+SB+'background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:8px"><div style="display:flex;align-items:baseline;justify-content:space-between"><span style="@FD@font-size:30px;font-weight:700">'+name+'</span><span style="font-size:17px;font-weight:800;color:@MUTE@">'+n+'</span></div>'
        '<div style="font-size:18px;font-weight:700;line-height:1.3;color:@MUTE@">'+mean+'</div><div style="margin-top:auto;display:flex;gap:8px">'+chips+'</div></div>')
    mid=('<div style="grid-column:span 5;display:flex;flex-direction:column;gap:28px;min-height:0">'
      +pil('Financial health','Build security, reduce debt, grow savings, protect our family, and spend in line with our values.','4 goals',chip('Eating out',A('c','C')+A('h','H'))+chip('3 behind the parent PIN','<span style="display:flex;width:28px;justify-content:center">'+svg(ICON['money'],20)+'</span>','#'))
      +pil('Physical health','Move regularly, eat well, recover, and make outdoor activity part of family life.','4 goals',chip('Half marathon',A('h','H'),'V2GoalPlan.dc.html')+chip('Move 3 a week',A('c','C'))+chip('BJJ',A('p','P'))+chip('Ride a bike',A('k','W')))
      +pil('Relational health','Be present, strengthen our marriage, raise confident and independent children, and share experiences.','5 goals',chip('Date night',A('c','C')+A('h','H'))+chip('12 adventures',FAM)+chip('1-on-1',A('k','W'))+chip('20 books',A('p','P')))
      +'</div>')
    def rr(t,sub,nxt): return '<div style="display:flex;align-items:center;justify-content:space-between;gap:10px;height:62px;box-sizing:border-box;border:2px solid @INK@;border-radius:16px;padding:0 14px"><span style="display:flex;flex-direction:column"><span style="font-size:20px;font-weight:800;line-height:1.15">'+t+'</span><span style="font-size:16px;font-weight:700;color:@MUTE@">'+sub+'</span></span><span style="font-size:16px;font-weight:800;white-space:nowrap">'+nxt+'</span></div>'
    sd=''.join('<span style="width:36px;height:36px;box-sizing:border-box;border-radius:50%;border:3px solid @INK@;background:#fff;display:flex;align-items:center;justify-content:center;font-size:16px;font-weight:800">'+str(i+1)+'</span>' for i in range(6))
    def dr(d,t): return '<div style="display:flex;align-items:center;gap:10px;height:40px;box-sizing:border-box;background:#fff;border:2px solid @INK@;border-radius:12px;padding:0 12px;font-size:18px;font-weight:700;white-space:nowrap;overflow:hidden"><span style="font-weight:800;width:128px;flex-shrink:0">'+d+'</span>'+t+'</div>'
    right=('<div style="grid-column:span 3;display:flex;flex-direction:column;gap:28px;min-height:0">'
      '<div style="'+SB+'background:#fff;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@">Keeping it alive</div>'
      +rr('Weekly reset','Sunday · 15 to 20 minutes','Dec 20').replace('<div style="display:flex;align-items:center;justify-content:space-between;gap:10px;height:62px','<a href="V2Reset.dc.html" style="display:flex;align-items:center;justify-content:space-between;gap:10px;height:62px',1).replace('</span></div>','</span></a>',1)
      +rr('Monthly check-in','Money and family','January')+rr('Quarterly review','Adjust, celebrate, defer','March')
      +'<div style="@LABEL@margin-top:8px">Planning retreat · 0 of 6 sessions</div><div style="display:flex;gap:8px">'+sd+'</div><div style="font-size:16px;font-weight:700;color:@MUTE@">Next: Annual vision · 45 minutes · not scheduled</div></div>'
      '<div style="'+SB+'background:@f@;flex:1;min-height:0;display:flex;flex-direction:column;gap:6px"><div style="@LABEL@margin-bottom:4px">2027 dates to protect</div>'
      +dr('March','Half marathon')+dr('Apr 24','Jim\'s wedding')+dr('Jul 8 to 12','Wyoming')+dr('Aug 28 to Sep 6','Italy')+'</div></div>')
    body=topbar(linkpill('← Goals','V2Goals.dc.html')+h1('Our year',60),pill('2027 · The year of intentional living',fs=21)+pill('Draft until the retreat',bg='@f@',fs=21))+'<div style="'+MAIN+'">'+left+mid+right+'</div>'+dock('goals')
    page('V2Year.dc.html','Our year',body)

# ---------- Goal detail: half marathon ----------
def goalplan():
    cols=''
    for i,m in enumerate(HALF):
        bg='@h@' if i<1 else ('@INK@' if i==1 else '#fff')
        wl=('background:@INK@;color:#fff;border-radius:999px;padding:2px 12px;' if i==1 else 'color:@MUTE@;padding:2px 0;')
        cols+=('<div style="flex:1;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;gap:8px"><span style="font-size:20px;font-weight:800">'+str(m)+'</span>'
            '<span style="width:100%;height:'+str(int(m*26))+'px;box-sizing:border-box;border:3px solid @INK@;border-radius:12px;background:'+bg+'"></span><span style="font-size:18px;font-weight:800;'+wl+'">'+str(i+1)+'</span></div>')
    def lg(bg,t): return '<span style="display:flex;align-items:center;gap:8px;font-size:18px;font-weight:700"><span style="width:22px;height:22px;box-sizing:border-box;border:2px solid @INK@;border-radius:6px;background:'+bg+'"></span>'+t+'</span>'
    left=('<div style="grid-column:span 8;@BLK@background:#fff;display:flex;flex-direction:column;gap:20px"><div style="display:flex;align-items:center;justify-content:space-between"><span style="@LABEL@">The plan · long run each week, in miles</span><span style="display:flex;gap:20px">'+lg('@h@','Done')+lg('@INK@','This week')+lg('#fff','To come')+'</span></div>'
        '<div style="flex:1;min-height:0;display:flex;align-items:flex-end;gap:14px">'+cols+'</div>'
        '<div style="display:flex;align-items:center;gap:14px;flex-wrap:wrap"><span style="@LABEL@">Milestones</span>'+pill('Week 9 · first 10 miles',fs=21)+pill('Week 11 · 11 miles, the longest',fs=21)+pill('March · race day, date to confirm',bg='@f@',fs=21)+'</div></div>')
    wkb=('<div style="@BLK@background:@h@;display:flex;flex-direction:column;gap:12px"><div style="@LABEL@">This week · week 2</div>'
        '<sc-for list="{{ rows }}" as="r" hint-placeholder-count="3"><button onClick="{{ r.toggle }}" style="display:flex;align-items:center;gap:16px;height:70px;background:#fff;border:3px solid @INK@;border-radius:20px;padding:0 18px;text-align:left"><span style="{{r.box}}">{{r.mark}}</span><span style="display:flex;flex-direction:column"><span style="font-size:22px;font-weight:800">{{r.title}}</span><span style="font-size:17px;font-weight:700;color:@MUTE@">{{r.note}}</span></span></button></sc-for>'
        '<div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:4px"><span style="@FD@font-size:26px;font-weight:700">{{count}}</span><button style="height:52px;padding:0 22px;border-radius:999px;border:0;background:@INK@;color:#fff;font-size:19px;font-weight:800">Log a run by hand</button></div></div>')
    def ln(a,b): return '<div style="font-size:21px;font-weight:700;line-height:1.25"><strong style="font-weight:800">'+a+'</strong> · '+b+'</div>'
    where=('<div style="@BLK@background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:10px"><div style="@LABEL@">Where this shows up</div>'+ln('Haley\'s dashboard','this week\'s runs')+ln('Today','each run on the timeline')+ln('Sunday reset','set next week\'s runs')
        +'<div style="@LABEL@margin-top:8px">Support</div><div style="display:flex;align-items:center;gap:10px;font-size:20px;font-weight:700;line-height:1.25">'+av('C','@c@',40,18)+'Colton has the kids on long-run Saturdays</div>'
        '<div style="margin-top:auto;font-size:17px;font-weight:700;color:@MUTE@">Runs come in from Strava by themselves.</div></div>')
    tb=topbar(linkpill('← Goals','V2Goals.dc.html')+h1('Half marathon in March',60),pill('Follow a plan',bg='@INK@',fg='#fff',fs=20)+pill('Physical health',fs=20)+av('H','@h@',52,24)+'<span style="font-size:22px;font-weight:800">Haley</span>'+pill('On track',fs=20))
    body=tb+'<div style="'+MAIN+'">'+left+'<div style="grid-column:span 4;display:flex;flex-direction:column;gap:28px;min-height:0">'+wkb+where+'</div></div>'+dock('goals','h')
    js='''class Component extends DCLogic {
state = { done: { r1: true } };
renderVals() {
const s = this.state;
const runs = [['r1', 'Monday · 3 miles'], ['r2', 'Thursday · 3 miles'], ['r3', 'Saturday · 5 miles, the long run']];
const n = runs.filter((r) => s.done[r[0]]).length;
return {
rows: runs.map((r) => ({ title: r[1], note: s.done[r[0]] ? (r[0] === 'r1' ? 'Came in from Strava' : 'Ticked by hand') : 'Still to do', mark: s.done[r[0]] ? '✓' : '',
box: 'width:40px;height:40px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:20px;font-weight:800;color:#fff;background:' + (s.done[r[0]] ? '@INK@' : '#fff'),
toggle: () => this.setState({ done: { ...s.done, [r[0]]: !s.done[r[0]] } }) })),
count: n + ' of 3 runs done'
};
}
}'''
    page('V2GoalPlan.dc.html','Goal: follow a plan',body,js)

today(); goals(); year(); goalplan(); newgoal(); kid(); reset()
