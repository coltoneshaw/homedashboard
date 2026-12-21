# Money wall board, all states. Layered on gen11 (which draws the over-limit board as V2Money).
# Writes: V2Money (normal), V2MoneyOver (a category over its limit), V2MoneyEmpty (budget not read yet),
# V2MoneyChild (a child signed in, shown only their categories), V2MoneyWall (nobody signed in), V2MoneyPhone (390 x 844).
exec(open('./gen11.py').read())
import re
def keybtn(parent):
    t='Parent here · PIN runs out in 4 min' if parent else 'Parent key'
    bg='@f@' if parent else '#fff'
    return ('<span style="display:inline-flex;align-items:center;gap:10px;height:60px;box-sizing:border-box;background:'+bg+';border:3px solid @INK@;border-radius:999px;padding:0 24px;font-size:22px;font-weight:800;white-space:nowrap">'
            +svg(ICON['money'] if False else '<rect x="5" y="11" width="14" height="9" rx="2"></rect><path d="M8 11V8a4 4 0 0 1 8 0v3"></path>',28)+t+'</span>')
def dockfor(show_money,active='money',me=None):
    global NAV
    keep=NAV
    NAV=[n for n in keep if show_money or n[0]!='money']
    d=dock(active if show_money else None,me)
    NAV=keep
    return d
def rowsfor(att):
    return ''.join('<div style="display:grid;grid-template-columns:200px 1fr 190px 170px;align-items:center;gap:16px;height:52px;flex-shrink:0"><span style="@FD@font-size:30px;font-weight:600">'+n+'</span>'+bar(p,28,over=(w=='Over'))+'<span style="font-size:24px;font-weight:800;text-align:right">'+str(p)+'% used</span><span style="display:flex;justify-content:flex-end">'+word(w)+'</span></div>' for n,w,p in att)
def potsrows(pots):
    return ''.join('<div style="display:grid;grid-template-columns:260px 1fr 100px;align-items:center;gap:16px;height:72px;flex-shrink:0"><span style="display:flex;align-items:center;gap:12px;min-width:0"><span style="width:26px;height:26px;flex-shrink:0;border-radius:8px;border:3px solid @INK@;background:@'+c+'@"></span><span style="display:flex;flex-direction:column;gap:2px;min-width:0"><span style="@FD@font-size:29px;font-weight:600;line-height:1.05;white-space:nowrap">'+n+'</span><span style="font-size:19px;font-weight:700;color:@MUTE@">'+k+'</span></span></span>'+bar(p,30,fill='@'+c+'@')+'<span style="font-size:26px;font-weight:800;text-align:right">'+str(p)+'%</span></div>' for n,k,c,p in pots)
def billrows(bills):
    return ''.join('<div style="display:grid;grid-template-columns:120px 1fr auto;align-items:center;gap:14px;height:72px;flex-shrink:0"><span style="@FD@font-size:28px;font-weight:700;box-sizing:border-box;border:3px solid @INK@;border-radius:16px;background:@BG@;text-align:center;padding:8px 0">'+d+'</span><span style="@FD@font-size:30px;font-weight:600">'+n+'</span><span style="font-size:22px;font-weight:800;color:@MUTE@">'+w+'</span></div>' for d,w,n in bills)
POTS=[('Holidays','Sinking fund','f',72),('Car fund','Sinking fund','f',45),("Jo's course",'Building up','h',58),("Finn's camp",'Building up','p',31),("Wren's birthday",'Sinking fund','k',88)]
BILLS=[('Tue','in 2 days','Lights'),('Fri','in 5 days','Mobile'),('Mon 28','in a week','Car cover'),('Thu 31','in 10 days','Broadband'),('Fri 1','in 11 days','Home loan')]
def yearT(over,label='Pantry'):
    months=['J','F','M','A','M','J','J','A','S','O','N','D']
    cells=''.join('<span style="height:92px;box-sizing:border-box;border:3px solid @INK@;border-radius:18px;display:flex;align-items:center;justify-content:center;font-size:24px;font-weight:800;background:'+('@CORAL@' if i in over else ('#fff' if i<11 else '@BG@;border-style:dashed'))+'">'+m+'</span>' for i,m in enumerate(months))
    n=len([o for o in over if o<11])
    return tile('Year so far',label,'<div style="display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px;flex-shrink:0">'+cells+'</div><div style="margin-top:auto;display:flex;flex-direction:column;gap:6px"><span style="@FD@font-size:46px;font-weight:700;line-height:1.05">'+('Never over this year' if n==0 else 'Over in '+str(n)+' of 11 months')+'</span><span style="font-size:22px;font-weight:700;color:@MUTE@">'+('December is still going.' if n==0 else 'Coral months went over. December is still going.')+'</span></div>',3)
def leftT(used,mark,flags,note):
    return tile('Left to spend','Whole budget',
        '<div style="display:flex;align-items:baseline;gap:16px;flex-shrink:0"><span style="@FD@font-size:150px;font-weight:700;line-height:1">'+str(100-used)+'%</span><span style="font-size:34px;font-weight:800">left</span></div>'
        +'<div style="padding:8px 0 6px;flex-shrink:0">'+bar(used,44,mark=mark)+'</div>'
        +'<div style="display:flex;justify-content:space-between;font-size:22px;font-weight:700;color:@MUTE@;flex-shrink:0"><span>'+str(used)+'% used</span><span>Line shows where the month says we should be</span></div>'
        +'<div style="display:flex;align-items:center;gap:14px;margin-top:auto;flex-shrink:0"><span style="@FD@font-size:56px;font-weight:700;line-height:1">11</span><span style="font-size:28px;font-weight:800">days left in December</span></div>'
        +'<div style="display:flex;gap:12px;flex-shrink:0">'+flags+pill(note,bg='#fff',fs=24)+'</div>',4,bg='@f@')
def reviewT(a,b):
    box=lambda n,t:'<div style="flex:1;box-sizing:border-box;border:3px solid @INK@;border-radius:22px;background:@BG@;padding:12px 22px;display:flex;align-items:center;gap:20px"><span style="@FD@font-size:96px;font-weight:700;line-height:1">'+n+'</span><span style="font-size:28px;font-weight:800;line-height:1.15">'+t+'</span></div>'
    return tile('To review','Waiting for you','<div style="flex:1;display:flex;flex-direction:column;gap:16px;min-height:0">'+box(a,'to approve')+box(b,'with no category')+'</div>',3)
def overviewT(stats,att,head='Needs a look'):
    return tile('Budget overview','December','<div style="display:flex;gap:18px;flex-shrink:0">'+stats+'</div><div style="@LABEL@font-size:20px;color:@MUTE@;flex-shrink:0">'+head+'</div><div style="display:flex;flex-direction:column;gap:8px">'+rowsfor(att)+'</div>',5)
def wrap(fname,title,tiles,right,parent=True,left=None,dockhtml=None):
    body=topbar(h1('Money',68)+(left if left is not None else pill('December · week 3 of 5',bg='@f@',fs=22)),right)+'<div style="'+MAIN+';grid-template-rows:repeat(2,minmax(0,1fr))">'+tiles+'</div>'+(dockhtml or dockfor(True))
    page(fname,title,body)
RIGHT=pill('Parents only until you show a part of it',fs=22)+pill('Updated 8 minutes ago',bg='@f@',fs=22)+keybtn(True)
# 1 normal: nothing over
att=[('Takeaway','On track',71),('Pantry','Going fast',88),('Wardrobe','On track',46),('Commuting','On track',62)]
wrap('V2Money.dc.html','Money',
  overviewT(stat('0','categories over')+stat('1','going fast')+stat('11','on track'),att)+leftT(54,55,pill('On the line',bg='#fff',fs=24)+pill('1 going fast',fs=24),'Right on the month')+reviewT('7','3')
  +tile('Pots','Building up toward a goal','<div style="display:flex;flex-direction:column;gap:8px">'+potsrows(POTS)+'</div>',5)
  +tile('Coming up','Bills this fortnight','<div style="display:flex;flex-direction:column;gap:8px">'+billrows(BILLS)+'</div>',4)+yearT({2,6},'Pantry'),RIGHT)
# 2 over (coral)
att=[('Pantry','Over',112),('Takeaway','Over',104),('Commuting','Used up',100),('Wardrobe','Going fast',86)]
wrap('V2MoneyOver.dc.html','Money, over',
  overviewT(stat('2','categories over',True)+stat('1','used up')+stat('9','on track'),att)+leftT(62,55,pill('2 over',bg='@CORAL@',fs=24)+pill('1 used up',fs=24),'A little ahead of the month')+reviewT('7','3')
  +tile('Pots','Building up toward a goal','<div style="display:flex;flex-direction:column;gap:8px">'+potsrows(POTS)+'</div>',5)
  +tile('Coming up','Bills this fortnight','<div style="display:flex;flex-direction:column;gap:8px">'+billrows(BILLS)+'</div>',4)+yearT({2,6,10},'Pantry'),RIGHT)
# 3 empty: budget not read yet
def empty(label,sub,span,msg):
    return ('<div style="grid-column:span '+str(span)+';@BLK@padding:26px 30px;background:@BG@;border-style:dashed;box-shadow:none;display:flex;flex-direction:column;gap:16px;min-height:0;overflow:hidden">'
      '<div style="display:flex;align-items:baseline;justify-content:space-between"><span style="@LABEL@font-size:22px">'+label+'</span><span style="font-size:20px;font-weight:700;color:@MUTE@">'+sub+'</span></div>'
      '<div style="flex:1;display:flex;flex-direction:column;justify-content:center;gap:12px"><span style="@FD@font-size:44px;font-weight:700;line-height:1.1">'+msg[0]+'</span><span style="font-size:24px;font-weight:700;color:@MUTE@;line-height:1.3">'+msg[1]+'</span></div></div>')
wrap('V2MoneyEmpty.dc.html','Money, not read yet',
  empty('Budget overview','December',5,('Budget not read yet','The first read from the budget is on its way. This page fills in by itself, usually within the hour.'))
  +empty('Left to spend','Whole budget',4,('Nothing to show yet','No percentages until the budget has been read once.'))
  +empty('To review','Waiting for you',3,('Nothing waiting','Approvals appear here once the budget is read.'))
  +empty('Pots','Building up toward a goal',5,('No pots yet','Pots come with the budget.'))
  +empty('Coming up','Bills this fortnight',4,('No bills yet','Bills come with the budget.'))
  +empty('Year so far','Per category',3,('No history yet','A month shows once it has been read.')),
  pill('Parents only until you show a part of it',fs=22)+pill('Not read yet',bg='#fff',fs=22,extra='border-style:dashed;')+keybtn(True))
# 4 a child signed in: only the categories they were given
att=[('Takeaway','On track',71),('Wardrobe','Going fast',86)]
wrap('V2MoneyChild.dc.html','Money, child',
  tile('Jo, your categories','December',
    '<div style="display:flex;gap:18px;flex-shrink:0">'+stat('0','over')+stat('1','going fast')+stat('1','on track')+'</div><div style="display:flex;flex-direction:column;gap:8px;margin-top:8px">'+rowsfor(att)+'</div>',7)
  +tile('Jo, your pot','Building up',"<div style=\"display:flex;flex-direction:column;gap:8px\">"+potsrows([("Jo's course",'Building up','h',58)])+'</div><div style="margin-top:auto;font-size:24px;font-weight:700;color:@MUTE@">Only what a parent showed you is here.</div>',5)
  +tile('Left in your categories','December','<div style="display:flex;align-items:baseline;gap:20px;flex-shrink:0"><span style="@FD@font-size:170px;font-weight:700;line-height:1">29%</span><span style="font-size:40px;font-weight:800">left</span></div><div style="padding:8px 0;flex-shrink:0">'+bar(71,48,mark=55)+'</div><div style="display:flex;justify-content:space-between;font-size:24px;font-weight:700;color:@MUTE@"><span>71% used</span><span>11 days left in December</span></div>',12,bg='@f@')
  ,pill('Shown to you by a parent',fs=22)+pill('Updated 8 minutes ago',bg='@f@',fs=22),
  left=pill('December · week 3 of 5',bg='@f@',fs=22),dockhtml=dockfor(True,me='h'))
# 5 nobody signed in: no Money in the dock, address answers like any missing page
nf=('<div style="flex:1;display:flex;align-items:center;justify-content:center"><div style="@BLK@background:#fff;width:1100px;display:flex;flex-direction:column;align-items:center;gap:22px;padding:60px"><span style="@FD@font-size:180px;font-weight:700;line-height:1">404</span><span style="@FD@font-size:64px;font-weight:700">Page not found</span><span style="font-size:28px;font-weight:700;color:@MUTE@;text-align:center">The same answer as any address that is not a page. Nothing says there is more.</span>'
    +linkpill('Back to Today','V2Today.dc.html',bg='@f@',fs=26)+'</div></div>')
body=topbar('',keybtn(False))+nf+dockfor(False)
page('V2MoneyWall.dc.html','Money, nobody signed in',body)
# 6 phone
def pt(label,sub,inner,bg='#fff'):
    return ('<div style="border:3px solid @INK@;border-radius:24px;box-shadow:5px 5px 0 @INK@;box-sizing:border-box;padding:16px 18px;background:'+bg+';display:flex;flex-direction:column;gap:12px;flex-shrink:0">'
      '<div style="display:flex;align-items:baseline;justify-content:space-between"><span style="@LABEL@font-size:15px">'+label+'</span><span style="font-size:14px;font-weight:700;color:@MUTE@">'+sub+'</span></div>'+inner+'</div>')
def pstat(n,t,coral=False):
    return '<div style="flex:1;box-sizing:border-box;border:3px solid @INK@;border-radius:16px;padding:8px 10px;display:flex;align-items:center;gap:8px;background:'+('@CORAL@' if coral else '@BG@')+'"><span style="@FD@font-size:40px;font-weight:700;line-height:1">'+n+'</span><span style="font-size:14px;font-weight:800;line-height:1.1">'+t+'</span></div>'
prow=''.join('<div style="display:grid;grid-template-columns:92px 1fr 60px;align-items:center;gap:10px"><span style="@FD@font-size:18px;font-weight:600">'+n+'</span>'+bar(p,20,over=(w=='Over'))+'<span style="font-size:15px;font-weight:800;text-align:right">'+str(p)+'%</span></div>' for n,w,p in [('Pantry','Over',112),('Takeaway','Over',104),('Commuting','Used up',100),('Wardrobe','Going fast',86)])
pbar=''.join('<div style="display:grid;grid-template-columns:110px 1fr 48px;align-items:center;gap:10px"><span style="@FD@font-size:17px;font-weight:600;line-height:1.05">'+n+'</span>'+bar(p,18,fill='@'+c+'@')+'<span style="font-size:15px;font-weight:800;text-align:right">'+str(p)+'%</span></div>' for n,k,c,p in POTS[:3])
cu=''.join('<div style="display:flex;justify-content:space-between;align-items:center"><span style="display:flex;gap:10px;align-items:center"><span style="@FD@font-size:16px;font-weight:700;border:2px solid @INK@;border-radius:10px;background:@BG@;padding:3px 8px">'+d+'</span><span style="@FD@font-size:18px;font-weight:600">'+n+'</span></span><span style="font-size:14px;font-weight:800;color:@MUTE@">'+w+'</span></div>' for d,w,n in BILLS[:3])
tabs=''.join('<span style="flex:1;display:flex;flex-direction:column;align-items:center;gap:2px;font-size:11px;font-weight:800;height:52px;justify-content:center;border-radius:16px;'+('background:@INK@;color:#fff' if k=='money' else '')+'">'+svg(ICON[k],22)+l+'</span>' for k,l in [('today','Today'),('calendar','Calendar'),('chores','Chores'),('meals','Meals'),('money','Money')])
pbody=('<div style="display:flex;align-items:center;justify-content:space-between;flex-shrink:0"><span style="display:flex;align-items:center;gap:10px"><span style="@FD@font-size:36px;font-weight:700">Money</span></span>'+pill('Updated 8 min ago',bg='@f@',fs=13)+'</div>'
  +pt('Left to spend','December · week 3 of 5','<div style="display:flex;align-items:baseline;gap:10px"><span style="@FD@font-size:84px;font-weight:700;line-height:1">38%</span><span style="font-size:22px;font-weight:800">left</span></div>'+bar(62,28,mark=55)+'<div style="display:flex;justify-content:space-between;font-size:14px;font-weight:700;color:@MUTE@"><span>62% used</span><span>11 days left</span></div>',bg='@f@')
  +'<div style="display:flex;gap:10px;flex-shrink:0">'+pstat('2','over',True)+pstat('1','used up')+pstat('9','on track')+'</div>'
  +pt('Needs a look','4 of 12','<div style="display:flex;flex-direction:column;gap:10px">'+prow+'</div>')
  +pt('Pots','Building up','<div style="display:flex;flex-direction:column;gap:10px">'+pbar+'</div>')
)
ph=(HEAD.replace('[[TITLE]]','Money, phone')+'<div style="width:390px;height:844px;box-sizing:border-box;background:@BG@;color:@INK@;font-family:Nunito,system-ui,sans-serif;padding:16px 14px 0;display:flex;flex-direction:column;gap:12px;overflow:hidden;position:relative">\n'
  +pbody+'<div style="position:absolute;left:10px;right:10px;bottom:10px;height:64px;box-sizing:border-box;background:#fff;border:3px solid @INK@;border-radius:24px;box-shadow:4px 4px 0 @INK@;display:flex;align-items:center;padding:0 6px">'+tabs+'</div>\n</div>\n</x-dc>\n<script type="text/x-dc" data-dc-script data-props=\'{"$preview":{"width":390,"height":844}}\'>\n'+NOSCRIPT+'\n</script>\n</body>\n</html>\n')
for a,b in TOK.items(): ph=ph.replace(a,b)
open(OUT+'V2MoneyPhone.dc.html','w').write(ph); print('phone',len(ph))
