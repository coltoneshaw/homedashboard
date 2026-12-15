import json, sys
from html.parser import HTMLParser
OUT='../boards/'
TOK={'@INK@':'#1d1d27','@BG@':'#f2f0fa','@MUTE@':'#4a4a5a','@CORAL@':'#ff8a70','@c@':'#9ec9ff','@h@':'#ffb3d4','@p@':'#9be7b8','@k@':'#cbb8ff','@f@':'#ffe37a','@LINE@':'#d9d6e6',
 '@FD@':'font-family:Fredoka,sans-serif;','@LABEL@':'font-size:18px;font-weight:800;text-transform:uppercase;letter-spacing:1.2px;',
 '@BLK@':'border:3px solid #1d1d27;border-radius:32px;box-shadow:8px 8px 0 #1d1d27;box-sizing:border-box;padding:28px;'}
def f(s,**k):
    for a,b in k.items(): s=s.replace('[['+a+']]',str(b))
    return s
def svg(inner,size=30,sw='2.4'):
    return '<svg aria-hidden="true" width="'+str(size)+'" height="'+str(size)+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="'+sw+'" stroke-linecap="round" stroke-linejoin="round">'+inner+'</svg>'
ICON={
 'today':'<circle cx="12" cy="12" r="4"></circle><path d="M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5L19 19M5 19l1.5-1.5M17.5 6.5L19 5"></path>',
 'calendar':'<rect x="3" y="5" width="18" height="16" rx="3"></rect><path d="M3 10h18M8 3v4M16 3v4"></path>',
 'chores':'<circle cx="12" cy="12" r="9"></circle><path d="M8 12.5l3 3 5-6"></path>',
 'meals':'<path d="M7 3v8M5 3v4a2 2 0 0 0 4 0V3M7 11v10M17 3c-2 2-2 6 0 8v10"></path>',
 'goals':'<circle cx="12" cy="12" r="9"></circle><circle cx="12" cy="12" r="5"></circle><circle cx="12" cy="12" r="1"></circle>',
 'house':'<path d="M3 11l9-7 9 7M5 10v10h14V10"></path>',
 'movies':'<rect x="3" y="5" width="18" height="14" rx="3"></rect><path d="M10 9l5 3-5 3z"></path>',
 'money':'<rect x="5" y="11" width="14" height="9" rx="2"></rect><path d="M8 11V8a4 4 0 0 1 8 0v3"></path>',
 'mic':'<rect x="9" y="3" width="6" height="11" rx="3"></rect><path d="M5 11a7 7 0 0 0 14 0M12 18v3"></path>'}
def av(letter,col,size=72,fs=None,ring=False):
    fs=fs or int(size*0.46)
    return ('<span style="width:'+str(size)+'px;height:'+str(size)+'px;flex-shrink:0;border-radius:50%;box-sizing:border-box;background:'+col+';border:3px solid @INK@;display:flex;align-items:center;justify-content:center;@FD@font-size:'+str(fs)+'px;font-weight:700;'
        +('box-shadow:0 0 0 4px #fff,0 0 0 8px @INK@;' if ring else '')+'">'+letter+'</span>')
def pill(text,bg='#fff',fg='@INK@',fs=18,extra=''):
    return '<span style="display:inline-flex;align-items:center;gap:8px;background:'+bg+';color:'+fg+';border:2px solid @INK@;border-radius:999px;padding:6px 16px;font-size:'+str(fs)+'px;font-weight:800;white-space:nowrap;'+extra+'">'+text+'</span>'
def linkpill(text,href,bg='#fff',fg='@INK@',fs=22):
    return '<a href="'+href+'" style="display:inline-flex;align-items:center;height:60px;box-sizing:border-box;background:'+bg+';color:'+fg+';border:3px solid @INK@;border-radius:999px;padding:0 26px;font-size:'+str(fs)+'px;font-weight:800;white-space:nowrap">'+text+'</a>'
NAV=[('today','Today','V2Today.dc.html'),('calendar','Calendar','#'),('chores','Chores','#'),('meals','Meals','#'),('goals','Goals','V2Goals.dc.html'),('house','House','#'),('movies','Movies','#'),('money','Money','#')]
PEOPLE=[('c','C','Colton','1','#'),('h','H','Haley','1','#'),('p','P','Philip','3','V2Kid.dc.html'),('k','2','[Kid 2]','2','#')]
def dock(active=None,me=None):
    items=''
    for key,label,href in NAV:
        on='background:@INK@;color:#fff;' if key==active else ''
        items+='<a href="'+href+'" style="display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;width:124px;height:80px;border-radius:22px;font-size:18px;font-weight:800;'+on+'">'+svg(ICON[key])+label+'</a>'
    faces=''
    for k,l,n,cnt,href in PEOPLE:
        faces+=('<a href="'+href+'" aria-label="'+n+', '+cnt+' left" style="position:relative;display:flex">'+av(l,'@'+k+'@',72,ring=(k==me))
            +'<span style="position:absolute;top:-6px;right:-8px;min-width:28px;height:28px;box-sizing:border-box;border-radius:14px;background:@INK@;color:#fff;display:flex;align-items:center;justify-content:center;font-size:16px;font-weight:800">'+cnt+'</span></a>')
    return ('<div style="height:108px;flex-shrink:0;box-sizing:border-box;background:#fff;border:3px solid @INK@;border-radius:36px;box-shadow:8px 8px 0 @INK@;padding:0 24px 0 14px;display:flex;align-items:center;justify-content:space-between">'
        '<div style="display:flex;gap:6px">'+items+'</div>'
        '<button style="display:flex;align-items:center;gap:12px;height:76px;padding:0 30px;border-radius:999px;border:3px solid @INK@;background:@f@;font-size:23px;font-weight:800">'+svg(ICON['mic'],30)+'Talk to me</button>'
        '<div style="display:flex;align-items:center;gap:18px"><span style="font-size:18px;font-weight:800">Tap your face</span>'+faces+'</div></div>')
def topbar(left,right=''):
    return '<div style="height:92px;flex-shrink:0;display:flex;align-items:center;justify-content:space-between;gap:24px"><div style="display:flex;align-items:center;gap:22px">'+left+'</div><div style="display:flex;align-items:center;gap:14px">'+right+'</div></div>'
def h1(t,size=68): return '<h1 style="margin:0;@FD@font-size:'+str(size)+'px;font-weight:700;line-height:1">'+t+'</h1>'
MAIN='flex:1;min-height:0;display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:28px'
HEAD='''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>[[TITLE]]</title>
<script src="./support.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link href="https://fonts.googleapis.com/css2?family=Fredoka:wght@500;600;700&family=Nunito:wght@600;700;800&display=swap" rel="stylesheet">
<style>
body{margin:0}
button{font:inherit;color:inherit;cursor:pointer}
a{color:inherit;text-decoration:none}
</style>
</helmet>
'''
NOSCRIPT='class Component extends DCLogic {\nrenderVals() {\nreturn {};\n}\n}'
class Chk(HTMLParser):
    VOID={'meta','link','br','input','img','rect','circle','path'}
    def __init__(s): super().__init__(); s.st=[]; s.err=[]
    def handle_starttag(s,t,a):
        if t not in ('meta','link','br','input','img'): s.st.append(t)
    def handle_endtag(s,t):
        if not s.st or s.st[-1]!=t: s.err.append((t,s.st[-3:],s.getpos()))
        else: s.st.pop()
def page(fname,title,body,script=NOSCRIPT):
    html=(HEAD.replace('[[TITLE]]',title)
      +'<div style="width:1920px;height:1080px;box-sizing:border-box;background:@BG@;color:@INK@;font-family:Nunito,system-ui,sans-serif;padding:36px 40px;display:flex;flex-direction:column;gap:28px">\n'
      +body+'\n</div>\n</x-dc>\n<script type="text/x-dc" data-dc-script data-props=\'{"$preview":{"width":1920,"height":1080}}\'>\n'+script+'\n</script>\n</body>\n</html>\n')
    for a,b in TOK.items(): html=html.replace(a,b)
    assert '@' not in html.replace('@font','') or True
    c=Chk(); c.feed(html.split('<script type="text/x-dc"')[0]+'</body></html>')
    if c.err or c.st: print('TAG PROBLEM',fname,c.err[:3],c.st[-4:])
    if '[[' in html: print('UNFILLED',fname,html[html.index('[['):html.index('[[')+40])
    open(OUT+fname,'w').write(html); print(fname,len(html))

# ---------- Today ----------
def today():
    g='<div style="display:grid;grid-template-columns:230px repeat(14,minmax(0,1fr));grid-template-rows:28px repeat(4,104px);row-gap:12px;align-items:center">'
    for i,hh in enumerate(['7','8','9','10','11','12','1','2','3','4','5','6','7','8']):
        g+=f('<span style="grid-row:1;grid-column:[[c]];font-size:18px;font-weight:800;color:@MUTE@;padding-left:8px;border-left:2px solid @LINE@">[[h]]</span>',c=i+2,h=hh)
    rows=[('c','C','Colton','1 thing left','#'),('h','H','Haley','1 thing left','#'),('p','P','Philip','3 jobs left','V2Kid.dc.html'),('k','2','[Kid 2]','2 jobs left','#')]
    for r,(k,l,n,sub,href) in enumerate(rows):
        g+=f('<a href="[[href]]" style="grid-row:[[r]];grid-column:1;display:flex;align-items:center;gap:14px;height:104px">[[av]]<span style="display:flex;flex-direction:column;gap:2px"><span style="@FD@font-size:30px;font-weight:700;line-height:1.1">[[n]]</span><span style="font-size:19px;font-weight:700;color:@MUTE@">[[sub]]</span></span></a>',href=href,r=r+2,av=av(l,'@'+k+'@',72),n=n,sub=sub)
        g+=f('<span style="grid-row:[[r]];grid-column:2 / span 14;height:104px;border-radius:22px;background:@BG@"></span>',r=r+2)
    for r,c,sp,t,tm,k in [(1,3,2,'Drop-off','8:15','h'),(0,7,2,'Dentist','12:00','c'),(2,11,2,'Swim lesson','4:30','p')]:
        g+=f('<span style="grid-row:[[r]];grid-column:[[c]] / span [[sp]];height:84px;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;justify-content:center;padding:0 12px;border:3px solid @INK@;border-radius:18px;background:[[bg]];line-height:1.12"><span style="font-size:20px;font-weight:800">[[t]]</span><span style="font-size:17px;font-weight:700">[[tm]]</span></span>',r=r+2,c=c,sp=sp,bg='@'+k+'@',t=t,tm=tm)
    g+='<span style="grid-row:2 / span 4;grid-column:13 / span 2;align-self:stretch;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;border:3px solid @INK@;border-radius:22px;background:@f@"><span style="@FD@font-size:28px;font-weight:700">Dinner</span><span style="font-size:19px;font-weight:800">at 6:00</span></span>'
    g+='<span style="grid-row:1 / span 5;grid-column:5;align-self:stretch;justify-self:start;width:5px;border-radius:3px;background:#e03131;z-index:2"></span></div>'
    tl=('<div style="grid-column:span 8;@BLK@background:#fff;display:flex;flex-direction:column;gap:18px">'
        '<div style="display:flex;align-items:center;justify-content:space-between"><span style="@LABEL@">Everyone\'s day</span><span style="font-size:19px;font-weight:700;color:@MUTE@">Red line is now · tap a face for your own day</span></div>'
        +g+'<div style="margin-top:auto;display:flex;align-items:center;gap:14px;flex-wrap:wrap"><span style="@LABEL@">Coming up</span>'
        +pill('Wed to Fri · Colton away',fs=22)+pill('Saturday · Birthday party',fs=22)+pill('Dec 25 · Christmas',bg='@f@',fs=22)+'</div></div>')
    dinner=('<div style="@BLK@background:@INK@;color:#fff;height:300px;flex-shrink:0;display:flex;flex-direction:column;gap:10px"><div style="@LABEL@color:@f@">Dinner at 6:00</div>'
        '<div style="@FD@font-size:46px;font-weight:700;line-height:1.08">Sheet-pan chicken fajitas</div>'
        '<div style="margin-top:auto;display:flex;gap:12px"><button style="height:56px;padding:0 24px;border-radius:999px;border:0;background:#fff;color:@INK@;font-size:21px;font-weight:800">Recipe</button><button style="height:56px;padding:0 24px;border-radius:999px;border:2px solid #fff;background:none;color:#fff;font-size:21px;font-weight:800">Send to phone</button></div></div>')
    dots=''.join('<span style="width:52px;height:52px;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;background:'+('@INK@' if i<5 else '#fff')+'"></span>' for i in range(7))
    def prow(a,b,href='#'):
        return '<a href="'+href+'" style="display:flex;align-items:center;gap:12px;height:50px;box-sizing:border-box;background:#fff;border:2px solid @INK@;border-radius:16px;padding:0 18px;font-size:21px;font-weight:800"><span>'+a+'</span><span style="margin-left:auto;font-weight:700">'+b+'</span></a>'
    week=('<div style="@BLK@background:@f@;flex:1;min-height:0;display:flex;flex-direction:column;gap:14px"><div style="@LABEL@">This week together</div>'
        '<div style="@FD@font-size:34px;font-weight:700;line-height:1.1">2 more jobs for movie night</div><div style="display:flex;gap:10px">'+dots+'</div>'
        '<div style="margin-top:auto;display:flex;flex-direction:column;gap:8px">'+prow('Goals','3 need a push','V2Goals.dc.html')+prow('Groceries','Week 2 of 5 · on track')+prow('Eating out','Spent for December')+'</div></div>')
    left='<h1 style="margin:0;@FD@font-size:88px;font-weight:700;line-height:1">10:05</h1><span style="@FD@font-size:36px;font-weight:500">Monday, December 14</span>'
    body=(topbar(left,pill('34° and cloudy · high of 41°',fs=24))+'<div style="'+MAIN+'">'+tl+'<div style="grid-column:span 4;display:flex;flex-direction:column;gap:28px;min-height:0">'+dinner+week+'</div></div>'+dock('today'))
    page('V2Today.dc.html','Today',body)

# ---------- Goals ----------
def months(fill):
    css={'yes':'background:@INK@;color:#fff','no':'background:#fff;color:@MUTE@','now':'background:@CORAL@;color:@INK@','soon':'background:@f@;color:@INK@'}
    return '<div style="display:flex;gap:6px">'+''.join('<span style="flex:1;height:38px;box-sizing:border-box;border:2px solid @INK@;border-radius:10px;display:flex;align-items:center;justify-content:center;font-size:16px;font-weight:800;'+css[fill.get(i,'no')]+'">'+m+'</span>' for i,m in enumerate('JFMAMJJASOND'))+'</div>'
MILES=[6,7,8,10,11,12,9,14,15,16,12,18,20,13,8,26]
def card(typ,owners,title,viz,foot,status,st,href=None):
    tag='a' if href else 'div'
    stc={'ok':'#fff','push':'@f@','over':'@CORAL@'}[st]
    return ('<'+tag+(' href="'+href+'"' if href else '')+' style="@BLK@padding:24px 26px;background:#fff;display:flex;flex-direction:column;gap:12px;min-height:0">'
      '<div style="display:flex;align-items:center;justify-content:space-between"><span style="background:@INK@;color:#fff;border-radius:999px;padding:5px 14px;font-size:16px;font-weight:800">'+typ+'</span><span style="display:flex;gap:6px">'+owners+'</span></div>'
      '<div style="@FD@font-size:32px;font-weight:700;line-height:1.15">'+title+'</div>'
      '<div style="flex:1;min-height:0;display:flex;flex-direction:column;justify-content:center;gap:10px">'+viz+'</div>'
      '<div style="display:flex;align-items:center;justify-content:space-between;gap:12px"><span style="font-size:19px;font-weight:700">'+foot+'</span>'+pill(status,stc,fs=17)+'</div></'+tag+'>')
def big(n,rest): return '<div style="display:flex;align-items:baseline;gap:12px"><span style="@FD@font-size:46px;font-weight:700;line-height:1">'+n+'</span><span style="font-size:19px;font-weight:700">'+rest+'</span></div>'
def cap(t): return '<div style="font-size:16px;font-weight:700;color:@MUTE@">'+t+'</div>'
def goals():
    A=lambda k,l: av(l,'@'+k+'@',40,18)
    FAM=av('All','@f@',40,14)
    bars=''.join('<span style="flex:1;height:'+str(14+int(m*3.6))+'px;box-sizing:border-box;border:2px solid @INK@;border-radius:6px;background:'+('@c@' if i<3 else ('@INK@' if i==3 else '#fff'))+'"></span>' for i,m in enumerate(MILES))
    v1='<div style="display:flex;align-items:flex-end;gap:6px;height:110px">'+bars+'</div>'+cap('Week 4 of 16 · each bar is that week\'s long run')
    days=''.join('<span style="width:56px;height:56px;box-sizing:border-box;border:3px solid @INK@;border-radius:16px;display:flex;align-items:center;justify-content:center;font-size:22px;font-weight:800;'+('background:@INK@;color:#fff' if i==0 else 'background:#fff')+'">'+d+'</span>' for i,d in enumerate('MTWTFSS'))
    wk=''.join('<span style="width:24px;height:24px;box-sizing:border-box;border:2px solid @INK@;border-radius:7px;background:'+('@INK@' if x else '#fff')+'"></span>' for x in [1,1,0,1,1,1,1,1])
    v2='<div style="display:flex;gap:10px">'+days+'</div><div style="display:flex;align-items:center;gap:6px">'+wk+'<span style="font-size:16px;font-weight:700;color:@MUTE@;margin-left:8px">Last 8 weeks · 5 in a row</span></div>'
    v3=(big('35%','saved · camp starts in July')+'<div style="position:relative;height:40px"><div style="height:100%;box-sizing:border-box;border:3px solid @INK@;border-radius:20px;background:#fff;overflow:hidden"><div style="height:100%;width:35%;background:@p@"></div></div><span style="position:absolute;left:42%;top:-7px;bottom:-7px;width:5px;border-radius:3px;background:@INK@"></span></div>'+cap('The dark line is where on-pace would be today'))
    v4=big('Spent','for December, with 17 days to go')+months({0:'yes',11:'now'})+cap('Dark = a month we stayed under the limit')
    v5=('<div style="display:flex;align-items:center;justify-content:space-between;gap:12px">'+big('6 weeks','without one')+'<button style="height:52px;padding:0 22px;border-radius:999px;border:0;background:@INK@;color:#fff;font-size:19px;font-weight:800;white-space:nowrap">Pick a night</button></div>'+months({0:'yes',1:'yes',9:'yes',11:'soon'})+cap('Dark = a month with a date night'))
    def chk(t,on): return '<span style="display:flex;align-items:center;gap:10px;font-size:22px;font-weight:700"><span style="width:26px;height:26px;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;background:'+('@INK@' if on else '#fff')+'"></span>'+t+'</span>'
    v6='<div style="display:flex;align-items:center;gap:28px"><div style="display:flex;align-items:baseline;gap:10px"><span style="@FD@font-size:104px;font-weight:700;line-height:0.9">11</span><span style="font-size:24px;font-weight:800">sleeps</span></div><div style="display:flex;flex-direction:column;gap:10px">'+chk('Teacher gifts',1)+chk('Decorations up',1)+chk('Wrap presents',0)+'</div></div>'
    grid=('<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));grid-template-rows:repeat(2,minmax(0,1fr));gap:28px">'
      +card('Follow a plan',A('c','C'),'Marathon by March',v1,'3 of 4 runs this week','On track','ok','V2GoalPlan.dc.html')
      +card('Keep a rhythm',A('c','C')+A('h','H'),'Workouts, 3 a week',v2,'1 of 3 this week','On track','ok')
      +card('Reach a number',FAM,'Philip\'s summer camp fund',v3,'5 of 12 months saved','A little behind','push')
      +card('Stay under',FAM,'Eating out',v4,'Under the limit 1 of 12 months','Limit reached','over')
      +card('Make time',A('c','C')+A('h','H'),'Date night, once a month',v5,'3 of 12 months this year','Plan one','push')
      +card('Look forward',FAM,'Christmas',v6,'Friday, December 25','2 of 3 ready','ok')+'</div>')
    right=(pill('Everyone',bg='@INK@',fg='#fff',fs=20,extra='height:52px;box-sizing:border-box;')+''.join(av(l,'@'+k+'@',52,24) for k,l,n,c,h in PEOPLE)
        +linkpill('Sunday reset','V2Reset.dc.html')+linkpill('+ New goal','V2NewGoal.dc.html',bg='@f@'))
    body=topbar(h1('Our goals')+pill('2027 · Year of intentional living',fs=22),right)+grid+dock('goals')
    page('V2Goals.dc.html','Goals',body)

# ---------- Goal detail: plan ----------
def goalplan():
    cols=''
    for i,m in enumerate(MILES):
        bg='@c@' if i<3 else ('@INK@' if i==3 else '#fff')
        wl=('background:@INK@;color:#fff;border-radius:999px;padding:2px 12px;' if i==3 else 'color:@MUTE@;padding:2px 0;')
        cols+=('<div style="flex:1;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;gap:8px"><span style="font-size:20px;font-weight:800">'+('26.2' if i==15 else str(m))+'</span>'
            '<span style="width:100%;height:'+str(m*15)+'px;box-sizing:border-box;border:3px solid @INK@;border-radius:12px;background:'+bg+'"></span><span style="font-size:18px;font-weight:800;'+wl+'">'+str(i+1)+'</span></div>')
    def lg(bg,t): return '<span style="display:flex;align-items:center;gap:8px;font-size:18px;font-weight:700"><span style="width:22px;height:22px;box-sizing:border-box;border:2px solid @INK@;border-radius:6px;background:'+bg+'"></span>'+t+'</span>'
    left=('<div style="grid-column:span 8;@BLK@background:#fff;display:flex;flex-direction:column;gap:20px"><div style="display:flex;align-items:center;justify-content:space-between"><span style="@LABEL@">The plan · long run each week, in miles</span><span style="display:flex;gap:20px">'+lg('@c@','Done')+lg('@INK@','This week')+lg('#fff','To come')+'</span></div>'
        '<div style="flex:1;min-height:0;display:flex;align-items:flex-end;gap:12px">'+cols+'</div>'
        '<div style="display:flex;align-items:center;gap:14px;flex-wrap:wrap"><span style="@LABEL@">Milestones</span>'+pill('Week 6 · first 12-miler',fs=21)+pill('Week 13 · 20 miles, the longest',fs=21)+pill('March 14 · race day',bg='@f@',fs=21)+'</div></div>')
    wkb=('<div style="@BLK@background:@c@;display:flex;flex-direction:column;gap:12px"><div style="@LABEL@">This week · week 4</div>'
        '<sc-for list="{{ rows }}" as="r" hint-placeholder-count="4"><button onClick="{{ r.toggle }}" style="display:flex;align-items:center;gap:16px;height:70px;background:#fff;border:3px solid @INK@;border-radius:20px;padding:0 18px;text-align:left"><span style="{{r.box}}">{{r.mark}}</span><span style="display:flex;flex-direction:column"><span style="font-size:22px;font-weight:800">{{r.title}}</span><span style="font-size:17px;font-weight:700;color:@MUTE@">{{r.note}}</span></span></button></sc-for>'
        '<div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:4px"><span style="@FD@font-size:26px;font-weight:700">{{count}}</span><button style="height:52px;padding:0 22px;border-radius:999px;border:0;background:@INK@;color:#fff;font-size:19px;font-weight:800">Log a run by hand</button></div></div>')
    def ln(a,b): return '<div style="font-size:21px;font-weight:700;line-height:1.25"><strong style="font-weight:800">'+a+'</strong> · '+b+'</div>'
    where=('<div style="@BLK@background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:10px"><div style="@LABEL@">Where this shows up</div>'+ln('Colton\'s dashboard','this week\'s runs')+ln('Today','Saturday\'s long run on the timeline')+ln('Sunday reset','set next week\'s runs')+'<div style="margin-top:auto;font-size:17px;font-weight:700;color:@MUTE@">Runs come in from Strava by themselves.</div></div>')
    tb=topbar(linkpill('← Goals','V2Goals.dc.html')+h1('Marathon by March',60),pill('Follow a plan',bg='@INK@',fg='#fff',fs=20)+av('C','@c@',52,24)+'<span style="font-size:22px;font-weight:800">Colton</span>'+pill('On track',fs=20))
    body=tb+'<div style="'+MAIN+'">'+left+'<div style="grid-column:span 4;display:flex;flex-direction:column;gap:28px;min-height:0">'+wkb+where+'</div></div>'+dock('goals','c')
    js='''class Component extends DCLogic {
state = { done: { r1: true, r2: true, r3: true } };
renderVals() {
const s = this.state;
const runs = [['r1', 'Tuesday · 4 miles'], ['r2', 'Thursday · 4 miles'], ['r3', 'Friday · 3 easy miles'], ['r4', 'Saturday · 10 miles, the long run']];
const n = runs.filter((r) => s.done[r[0]]).length;
return {
rows: runs.map((r) => ({ title: r[1], note: s.done[r[0]] ? (r[0] === 'r4' ? 'Ticked by hand' : 'Came in from Strava') : 'Still to do', mark: s.done[r[0]] ? '✓' : '',
box: 'width:40px;height:40px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:20px;font-weight:800;color:#fff;background:' + (s.done[r[0]] ? '@INK@' : '#fff'),
toggle: () => this.setState({ done: { ...s.done, [r[0]]: !s.done[r[0]] } }) })),
count: n + ' of 4 runs done'
};
}
}'''
    page('V2GoalPlan.dc.html','Goal: follow a plan',body,js)

# ---------- New goal ----------
def newgoal():
    B='box-sizing:border-box;border:3px solid @INK@;'
    glyph=[
     '<span style="display:block;width:130px;height:28px;'+B+'border-radius:14px;overflow:hidden;background:#fff"><span style="display:block;height:100%;width:60%;background:@INK@"></span></span>',
     ''.join('<span style="width:24px;height:24px;'+B+'border-radius:7px;background:'+('@INK@' if x else '#fff')+'"></span>' for x in [1,0,1,1,0]),
     ''.join('<span style="width:26px;height:'+str(hh)+'px;'+B+'border-radius:7px;background:'+('@INK@' if i<2 else '#fff')+'"></span>' for i,hh in enumerate([20,34,48,62])),
     '<span style="display:block;width:104px;height:28px;'+B+'border-radius:14px;overflow:hidden;background:#fff"><span style="display:block;height:100%;width:75%;background:@INK@"></span></span><span style="width:6px;height:56px;border-radius:3px;background:@CORAL@;border:2px solid @INK@;box-sizing:border-box"></span>',
     '<span style="width:52px;height:52px;border-radius:50%;'+B+'background:@c@"></span><span style="width:52px;height:52px;border-radius:50%;'+B+'background:@h@;margin-left:-22px"></span>',
     '<span style="@FD@font-size:60px;font-weight:700;line-height:0.9">11</span><span style="font-size:20px;font-weight:800">sleeps</span>']
    T=[('Reach a number','Get to a total by a date.','Save for camp · Read 20 books · Run 500 miles'),
       ('Keep a rhythm','Do something regularly.','Work out 3 times a week · Read every night'),
       ('Follow a plan','Build up to something, step by step.','Marathon training · Learn to ride a bike · Finish the bathroom'),
       ('Stay under','Keep something below a limit.','Eating out · Screen time'),
       ('Make time','Protect time together.','Date night · Game night · One-on-one with each kid'),
       ('Look forward','Count down to something good.','Christmas · A vacation · Grandma\'s visit')]
    tiles=''
    for i,(n,q,ex) in enumerate(T):
        tiles+=('<button onClick="{{ pick'+str(i)+' }}" style="{{ tile'+str(i)+' }}"><span style="display:flex;align-items:flex-end;gap:7px;height:64px">'+glyph[i]+'</span>'
            '<span style="@FD@font-size:34px;font-weight:700;line-height:1.1;margin-top:6px">'+n+'</span><span style="font-size:22px;font-weight:700;line-height:1.25">'+q+'</span><span style="font-size:18px;font-weight:700;color:@MUTE@;line-height:1.3;margin-top:auto">'+ex+'</span></button>')
    left='<div style="grid-column:span 8;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));grid-template-rows:repeat(2,minmax(0,1fr));gap:28px;min-height:0">'+tiles+'</div>'
    Y='@LABEL@color:@f@;'
    panel=('<div style="grid-column:span 4;@BLK@background:@INK@;color:#fff;display:flex;flex-direction:column;gap:12px;min-height:0"><div style="'+Y+'">Step 1 of 3 · what kind of goal</div>'
        '<div style="@FD@font-size:42px;font-weight:700;line-height:1.05">{{selName}}</div>'
        '<div style="'+Y+'margin-top:12px">Next we\'ll ask</div>'
        '<div style="display:flex;align-items:center;gap:12px;font-size:23px;font-weight:700"><span>Who is it for?</span><span style="display:flex;gap:6px;margin-left:auto">'+''.join(av(l,'@'+k+'@',40,18) for k,l,n,c,h in PEOPLE)+'</span></div>'
        '<div style="font-size:23px;font-weight:700">{{ask1}}</div><div style="font-size:23px;font-weight:700">{{ask2}}</div>'
        '<div style="'+Y+'margin-top:12px">How we keep score</div>'
        '<div style="display:flex;gap:8px;flex-wrap:wrap"><sc-for list="{{ sources }}" as="s" hint-placeholder-count="3"><span style="background:#fff;color:@INK@;border-radius:999px;padding:6px 16px;font-size:19px;font-weight:800">{{s}}</span></sc-for></div>'
        '<div style="'+Y+'margin-top:12px">Every week it gives you</div><div style="font-size:23px;font-weight:700;line-height:1.3">{{weekly}}</div>'
        '<button style="margin-top:auto;height:76px;border-radius:999px;border:0;background:@f@;color:@INK@;font-size:25px;font-weight:800">Next: the details</button></div>')
    body=topbar(linkpill('← Goals','V2Goals.dc.html')+h1('New goal',60),pill('1 · Kind',bg='@INK@',fg='#fff',fs=20)+pill('2 · Details',fs=20)+pill('3 · This week',fs=20))+'<div style="'+MAIN+'">'+left+panel+'</div>'+dock('goals')
    js='''class Component extends DCLogic {
state = { sel: 2 };
renderVals() {
const s = this.state;
const T = [
['Reach a number', 'What is the number?', 'By when?', ['A YNAB category', 'Strava miles', 'Tap to add one'], 'A weekly amount, so you can see if you are on pace.'],
['Keep a rhythm', 'How many times?', 'Each day or each week?', ['Strava workouts', 'A Home Assistant sensor', 'Tap the day'], 'Day boxes to fill in, and a streak to protect.'],
['Follow a plan', 'What is the finish line, and when?', 'What are the steps, week by week?', ['Strava runs', 'Tick each step'], 'This week\\'s steps, on your own dashboard.'],
['Stay under', 'What is the limit?', 'Each week or each month?', ['A YNAB category', 'Tap to count'], 'How much room is left, at a glance.'],
['Make time', 'How often?', 'Who is in?', ['A Google Calendar event', 'Tap when it happens'], 'A nudge to pick the day, then it goes on the calendar.'],
['Look forward', 'What is the day?', 'Anything to get ready first?', ['A Google Calendar date'], 'Sleeps to go, and the get-ready list.']];
const out = { selName: T[s.sel][0], ask1: T[s.sel][1], ask2: T[s.sel][2], sources: T[s.sel][3], weekly: T[s.sel][4] };
T.forEach((t, i) => {
out['pick' + i] = () => this.setState({ sel: i });
out['tile' + i] = 'border:3px solid @INK@;border-radius:32px;box-shadow:8px 8px 0 @INK@;box-sizing:border-box;padding:26px;display:flex;flex-direction:column;gap:8px;text-align:left;min-height:0;background:' + (s.sel === i ? '@f@' : '#fff');
});
return out;
}
}'''
    page('V2NewGoal.dc.html','New goal: pick a kind',body,js)

# ---------- Kid ----------
def kid():
    jobs=('<div style="grid-column:span 7;@BLK@background:@p@;display:flex;flex-direction:column;gap:16px"><div style="@LABEL@">My jobs today</div>'
        '<sc-for list="{{ jobs }}" as="j" hint-placeholder-count="4"><button onClick="{{ j.toggle }}" style="display:flex;align-items:center;gap:22px;height:112px;flex-shrink:0;background:#fff;border:3px solid @INK@;border-radius:28px;padding:0 26px;text-align:left"><span style="{{j.box}}">{{j.mark}}</span><span style="{{j.text}}">{{j.title}}</span><span style="{{j.tag}}">{{j.kind}}</span></button></sc-for>'
        '<div style="margin-top:auto;@FD@font-size:36px;font-weight:700">{{summary}}</div></div>')
    books=''.join('<span style="height:40px;box-sizing:border-box;border:3px solid @INK@;border-radius:8px;background:'+('@p@' if i<12 else '#fff')+'"></span>' for i in range(20))
    dots=''.join('<span style="width:46px;height:46px;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;background:'+('@INK@' if i<5 else '#fff')+'"></span>' for i in range(7))
    right=('<div style="grid-column:span 5;display:flex;flex-direction:column;gap:28px;min-height:0">'
        '<div style="@BLK@background:#fff;display:flex;flex-direction:column;gap:10px"><div style="@LABEL@">My day</div><div style="@FD@font-size:36px;font-weight:700">4:30 · Swim lesson</div><div style="font-size:24px;font-weight:700">6:00 · Dinner is chicken fajitas</div></div>'
        '<div style="@BLK@background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:12px"><div style="display:flex;justify-content:space-between;align-items:center"><span style="@LABEL@">My goal</span>'+pill('Reach a number',bg='@INK@',fg='#fff',fs=16)+'</div><div style="@FD@font-size:36px;font-weight:700">Read 20 books</div>'
        '<div style="display:grid;grid-template-columns:repeat(10,minmax(0,1fr));gap:8px">'+books+'</div><div style="display:flex;align-items:center;justify-content:space-between;margin-top:auto"><span style="font-size:24px;font-weight:800">12 read · 8 to go</span><button style="height:60px;padding:0 26px;border-radius:999px;border:0;background:@INK@;color:#fff;font-size:22px;font-weight:800">I finished a book</button></div></div>'
        '<div style="@BLK@background:@f@;display:flex;flex-direction:column;gap:12px"><div style="@LABEL@">Family reward · movie night</div><div style="display:flex;gap:10px">'+dots+'</div><div style="font-size:24px;font-weight:800">2 more jobs and we all get movie night</div></div></div>')
    tb=topbar(av('P','@p@',92,44)+h1('Hi, Philip',80),linkpill('← Back to everyone','V2Today.dc.html',fs=26))
    body=tb+'<div style="'+MAIN+'">'+jobs+right+'</div>'+dock(None,'p')
    js='''class Component extends DCLogic {
state = { done: { j1: true } };
renderVals() {
const s = this.state;
const J = [['j1', 'Make my bed', 'Weekly'], ['j2', 'Feed the dogs', 'Weekly'], ['j3', 'Set the table', 'Weekly'], ['j4', 'Clean my room', 'Monthly']];
const n = J.filter((j) => s.done[j[0]]).length;
return {
jobs: J.map((j) => ({ title: j[1], kind: j[2], mark: s.done[j[0]] ? '✓' : '',
box: 'width:72px;height:72px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:4px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:38px;font-weight:800;color:#fff;background:' + (s.done[j[0]] ? '@INK@' : '#fff'),
text: 'font-family:Fredoka,sans-serif;font-size:40px;font-weight:700;' + (s.done[j[0]] ? 'text-decoration:line-through;color:@MUTE@' : ''),
tag: 'margin-left:auto;border:2px solid @INK@;border-radius:999px;padding:6px 18px;font-size:19px;font-weight:800;background:' + (j[2] === 'Weekly' ? '@f@' : '@c@'),
toggle: () => this.setState({ done: { ...s.done, [j[0]]: !s.done[j[0]] } }) })),
summary: n === 4 ? 'All done. Nice work!' : n + ' done · ' + (4 - n) + ' to go'
};
}
}'''
    page('V2Kid.dc.html','Philip\'s dashboard',body,js)

# ---------- Sunday reset ----------
def reset():
    def head(n,t): return '<div style="display:flex;align-items:center;gap:14px"><span style="width:48px;height:48px;flex-shrink:0;border-radius:50%;background:@INK@;color:#fff;display:flex;align-items:center;justify-content:center;@FD@font-size:26px;font-weight:700">'+n+'</span><span style="@FD@font-size:32px;font-weight:700">'+t+'</span></div>'
    def pbar(k,l,n,w,c): return '<div style="display:flex;align-items:center;gap:14px">'+av(l,'@'+k+'@',48,22)+'<span style="width:110px;font-size:22px;font-weight:800">'+n+'</span><span style="flex:1;height:24px;box-sizing:border-box;border:3px solid @INK@;border-radius:12px;background:#fff;overflow:hidden;display:block"><span style="display:block;height:100%;width:'+w+';background:@'+k+'@"></span></span><span style="width:44px;text-align:right;font-size:20px;font-weight:800">'+c+'</span></div>'
    c1=('<div style="@BLK@background:#fff;display:flex;flex-direction:column;gap:18px;min-height:0">'+head('1','How did last week go?')
        +'<div style="display:flex;align-items:baseline;gap:14px"><span style="@FD@font-size:76px;font-weight:700;line-height:0.95">19 of 22</span><span style="font-size:26px;font-weight:800">jobs done</span></div>'
        +'<div>'+pill('Movie night earned',bg='@f@',fs=24)+'</div>'
        +'<div style="display:flex;flex-direction:column;gap:14px;margin-top:8px">'+pbar('c','C','Colton','80%','4/5')+pbar('h','H','Haley','100%','5/5')+pbar('p','P','Philip','86%','6/7')+pbar('k','2','[Kid 2]','80%','4/5')+'</div>'
        +'<div style="margin-top:auto;font-size:22px;font-weight:700;line-height:1.3"><strong style="font-weight:800">Best streak:</strong> [Kid 2] made the bed 5 days in a row</div></div>')
    def grow(t,sub,act):
        return '<div style="display:flex;align-items:center;gap:12px;height:84px;flex-shrink:0;box-sizing:border-box;border:3px solid @INK@;border-radius:22px;padding:0 18px"><span style="display:flex;flex-direction:column;min-width:0"><span style="@FD@font-size:25px;font-weight:700;line-height:1.1">'+t+'</span><span style="font-size:18px;font-weight:700;color:@MUTE@">'+sub+'</span></span><span style="margin-left:auto;flex-shrink:0">'+act+'</span></div>'
    def btn(t): return '<button style="height:50px;padding:0 20px;border-radius:999px;border:0;background:@INK@;color:#fff;font-size:19px;font-weight:800;white-space:nowrap">'+t+'</button>'
    c2=('<div style="@BLK@background:#fff;display:flex;flex-direction:column;gap:12px;min-height:0">'+head('2','Check in on goals')
        +grow('Marathon by March','All 4 runs done',pill('On track',fs=18))+grow('Workouts, 3 a week','2 of 3 last week',pill('Needs a push',bg='@f@',fs=18))
        +grow('Summer camp fund','A little behind pace',btn('Add extra'))+grow('Eating out','Limit reached on the 14th',pill('Limit reached',bg='@CORAL@',fs=18))
        +grow('Date night','7 weeks since the last one',btn('Pick a night'))+grow('Christmas','5 sleeps to go',pill('2 of 3 ready',fs=18))+'</div>')
    def nrow(t,sub,act): return grow(t,sub,act).replace('border:3px solid @INK@;border-radius:22px;','border:3px solid @INK@;border-radius:22px;background:#fff;')
    c3=('<div style="@BLK@background:@f@;display:flex;flex-direction:column;gap:12px;min-height:0">'+head('3','Set up next week')
        +nrow('Meals','5 of 7 nights planned',btn('Plan the rest'))+nrow('Colton is away','Wednesday to Friday',pill('Travel mode on',bg='@INK@',fg='#fff',fs=18))
        +nrow('Chore teams swap','Colton + [Kid 2] · Haley + Philip',pill('Swapped',fs=18))
        +'<div style="display:flex;flex-direction:column;gap:10px;margin-top:6px"><span style="@FD@font-size:25px;font-weight:700">Pick this week\'s reward</span><div style="display:flex;gap:8px;flex-wrap:wrap">'+pill('Movie night',bg='@INK@',fg='#fff',fs=21)+pill('Pancake breakfast',fs=21)+pill('Trip to the park',fs=21)+'</div></div>'
        +'<a href="V2Today.dc.html" style="margin-top:auto;height:80px;flex-shrink:0;display:flex;align-items:center;justify-content:center;border-radius:999px;background:@INK@;color:#fff;font-size:27px;font-weight:800">Start the week</a></div>')
    body=topbar(h1('Sunday reset')+pill('About 10 minutes, all together',fs=22),pill('Sunday, December 20',fs=24))+'<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:28px">'+c1+c2+c3+'</div>'+dock(None)
    page('V2Reset.dc.html','Sunday reset',body)

today(); goals(); goalplan(); newgoal(); kid(); reset()
