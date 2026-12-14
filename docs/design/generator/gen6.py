D='./'
s5=open(D+'gen5.py').read()
a="today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); kid(); reset()"
assert s5.count(a)==1
exec(s5.replace(a,''))
PATCH['V2Goals.dc.html']=[]
H=316
def gcard(kind,pillar,owners,title,viz,foot,status=None,st='ok',href=None):
    tag='a' if href else 'div'
    stc={'ok':'#fff','push':'@f@','over':'@CORAL@'}[st]
    return ('<'+tag+(' href="'+href+'"' if href else '')+' style="height:'+str(H)+'px;flex-shrink:0;box-sizing:border-box;border:3px solid @INK@;border-radius:28px;box-shadow:8px 8px 0 @INK@;background:#fff;padding:18px 22px;display:flex;flex-direction:column;gap:10px">'
      '<div style="display:flex;align-items:center;gap:12px;height:40px"><span style="background:@INK@;color:#fff;border-radius:999px;padding:5px 16px;font-size:19px;font-weight:800;white-space:nowrap">'+kind+'</span><span style="font-size:17px;font-weight:800;text-transform:uppercase;letter-spacing:1px;color:@MUTE@">'+pillar+'</span><span style="margin-left:auto;display:flex;gap:6px">'+owners+'</span></div>'
      '<div style="@FD@font-size:38px;font-weight:700;line-height:1.1;white-space:nowrap">'+title+'</div>'
      '<div style="flex:1;min-height:0;display:flex;align-items:center;gap:12px">'+viz+'</div>'
      '<div style="display:flex;align-items:center;justify-content:space-between;gap:10px;height:38px"><span style="font-size:23px;font-weight:700;white-space:nowrap">'+foot+'</span>'+(pill(status,stc,fs=20,extra='padding:5px 16px;') if status else '')+'</div></'+tag+'>')
def ghost(title,sub):
    return ('<div style="height:'+str(H)+'px;flex-shrink:0;box-sizing:border-box;border:3px dashed @INK@;border-radius:28px;padding:18px 22px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px;text-align:center">'
      '<div style="@FD@font-size:38px;font-weight:700">'+title+'</div><div style="font-size:23px;font-weight:700;color:@MUTE@">'+sub+'</div>'
      '<a href="V2NewGoal.dc.html" style="display:inline-flex;align-items:center;height:56px;border:3px solid @INK@;border-radius:999px;padding:0 26px;font-size:22px;font-weight:800;background:@f@">+ Add a goal</a></div>')
def months2(fill):
    css={'yes':'background:@INK@;color:#fff','no':'background:#fff;color:@MUTE@','now':'background:@CORAL@;color:@INK@','soon':'background:@f@;color:@INK@'}
    return '<div style="flex:1;display:flex;gap:8px">'+''.join('<span style="flex:1;height:64px;box-sizing:border-box;border:3px solid @INK@;border-radius:14px;display:flex;align-items:center;justify-content:center;font-size:22px;font-weight:800;'+css[fill.get(i,'no')]+'">'+m+'</span>' for i,m in enumerate('JFMAMJJASOND'))+'</div>'
def boxes2(n,done,col,h=64,r=14,gap=8): return '<div style="flex:1;display:flex;gap:'+str(gap)+'px">'+''.join('<span style="flex:1;height:'+str(h)+'px;box-sizing:border-box;border:3px solid @INK@;border-radius:'+str(r)+'px;background:'+(col if i<done else '#fff')+'"></span>' for i in range(n))+'</div>'
def ladder2(hs,done,col,now=None): return '<div style="flex:1;display:flex;align-items:flex-end;gap:8px;height:112px">'+''.join('<span style="flex:1;height:'+str(h)+'px;box-sizing:border-box;border:3px solid @INK@;border-radius:10px;background:'+(col if i<done else ('@INK@' if i==now else '#fff'))+'"></span>' for i,h in enumerate(hs))+'</div>'
def dayrow2(plan,done,col): return '<div style="display:flex;gap:8px">'+''.join('<span style="width:54px;height:64px;box-sizing:border-box;border:3px solid @INK@;border-radius:14px;display:flex;align-items:center;justify-content:center;font-size:24px;font-weight:800;background:'+('@INK@;color:#fff' if i in done else (col if i in plan else '#fff'))+'">'+d+'</span>' for i,d in enumerate('MTWTFSS'))+'</div>'
def side(t): return '<span style="margin-left:auto;font-size:21px;font-weight:700;color:@MUTE@;text-align:right;line-height:1.2">'+t+'</span>'
def goals():
    A=lambda k,l: av(l,'@'+k+'@',40,18)
    FAM=av('All','@f@',40,14)
    tog=(gcard('Reach a number','Relational',FAM,'12 family adventures',boxes2(12,0,'@f@'),'Starts in January','Pick the first','push')
      +gcard('Stay under','Financial',A('c','C')+A('h','H'),'Eating out',months2({0:'yes',11:'now'}),'Under the limit 1 of 12 months','Limit reached','over')
      +gcard('Make time','Relational',A('c','C')+A('h','H'),'Date night, once a month',months2({0:'yes',1:'yes',9:'yes',11:'soon'}),'6 weeks without one','Plan one','push')
      +gcard('Look forward','Relational',FAM,'Christmas','<span style="@FD@font-size:104px;font-weight:700;line-height:0.9">11</span><span style="font-size:28px;font-weight:800">sleeps</span>'+side('Still to do:<br>wrap presents'),'Friday, December 25','2 of 3 ready'))
    lock=('<div style="height:'+str(H)+'px;flex-shrink:0;box-sizing:border-box;border:3px solid @INK@;border-radius:28px;box-shadow:8px 8px 0 @INK@;background:@BG@;padding:18px 26px;display:flex;align-items:center;gap:22px">'
      '<span style="width:96px;height:96px;flex-shrink:0;border-radius:50%;background:@INK@;color:#fff;display:flex;align-items:center;justify-content:center">'+svg(ICON['money'],48)+'</span>'
      '<span style="display:flex;flex-direction:column;gap:6px"><span style="@FD@font-size:38px;font-weight:700">A private goal</span><span style="font-size:23px;font-weight:700;color:@MUTE@;line-height:1.25">Only Colton sees this one. It opens with his PIN, or on his phone.</span></span></div>')
    cols=[('c','C','Colton','2 goals',lock+gcard('Keep a rhythm','Physical',A('c','C'),'Move 3 times a week',dayrow2([],[0],'@c@')+side('5-week<br>streak'),'1 of 3 this week','On track')),
          ('h','H','Haley','1 goal',gcard('Follow a plan','Physical',A('h','H'),'Half marathon in March',ladder2([20+int(m*7) for m in HALF],1,'@h@',1),'Week 2 of 13 · 1 of 3 runs','On track','ok','V2GoalPlan.dc.html')+ghost('Something just for me','Not about parenting or work')),
          ('p','P','Philip','2 goals',gcard('Reach a number','Relational',A('p','P'),'Read 20 books',boxes2(20,12,'@p@',72,8,6),'12 read · 8 to go','On track')+gcard('Keep a rhythm','Physical',A('p','P'),'BJJ, twice a week',dayrow2([0,2],[],'@p@')+side('Today<br>at 5:00'),'0 of 2 this week','On track')),
          ('k','W','Winston','2 goals',gcard('Follow a plan','Physical',A('k','W'),'Ride a bike without help',ladder2([34,60,86,112],1,'@k@',1),'Step 2 of 4 · gliding','On track')+gcard('Make time','Relational',A('k','W')+A('h','H'),'One-on-one time','<span style="@FD@font-size:44px;font-weight:700;line-height:1.1">Saturday with Mom</span>','Once a month with each parent','Planned'))]
    pc=''
    for k,l,n,cnt,cards in cols:
        pc+=('<div style="display:flex;flex-direction:column;gap:12px;min-width:0"><div style="display:flex;align-items:center;gap:14px;height:56px">'+av(l,'@'+k+'@',56,26)+'<span style="@FD@font-size:36px;font-weight:700">'+n+'</span><span style="font-size:21px;font-weight:700;color:@MUTE@">'+cnt+'</span></div>'+cards+'</div>')
    G4='display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:24px'
    main=('<div style="flex:1;min-height:0;display:flex;flex-direction:column;gap:10px">'
      '<div style="display:flex;align-items:center;gap:16px;height:28px"><span style="@LABEL@font-size:21px;">Together</span><span style="display:flex;align-items:center;gap:8px;font-size:20px;font-weight:700;color:@MUTE@">'+svg(ICON['money'],22)+'3 money goals sit behind the parent PIN</span></div>'
      '<div style="'+G4+'">'+tog+'</div><div style="'+G4+';margin-top:12px">'+pc+'</div></div>')
    right=(pill('All pillars',bg='@INK@',fg='#fff',fs=21)+pill('Financial',fs=21)+pill('Physical',fs=21)+pill('Relational',fs=21)
        +linkpill('Our year','V2Year.dc.html',fs=23)+linkpill('Sunday reset','V2Reset.dc.html',fs=23)+linkpill('+ New goal','V2NewGoal.dc.html',bg='@f@',fs=23))
    body=topbar(h1('Our goals',68)+pill('Draft · agree them at the retreat',bg='@f@',fs=22),right)+main+dock('goals')
    page('V2Goals.dc.html','Goals',body)
goals()
