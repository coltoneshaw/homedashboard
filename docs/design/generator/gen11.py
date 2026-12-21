# Money wall screen (draft). Layered on gen10; only adds V2Money.dc.html.
exec(open('./gen10.py').read())
PEOPLE=[('c','A','Alex','2','#'),('h','J','Jo','2','#'),('p','F','Finn','2','#'),('k','W','Wren','2','#')]
CORALCHIP='background:@CORAL@;'
def word(w):
    if w=='Over': return pill('Over',bg='@CORAL@',fs=24)
    if w=='Going fast': return pill('Going fast',bg='@BG@',fs=24)
    if w=='Used up': return pill('Used up',fs=24)
    return pill(w,bg='#fff',fs=24)
def bar(pct,h=30,fill='@INK@',mark=None,over=False):
    m=('<span style="position:absolute;top:-10px;bottom:-10px;left:'+str(mark)+'%;width:6px;background:#fff;border:2px solid @INK@;box-sizing:border-box;border-radius:3px;z-index:2"></span>' if mark is not None else '')
    return ('<span style="position:relative;display:block;height:'+str(h)+'px;box-sizing:border-box;border:3px solid @INK@;border-radius:'+str(h//2)+'px;background:#fff;overflow:visible">'
            '<span style="position:absolute;left:0;top:0;bottom:0;width:'+str(min(pct,100))+'%;border-radius:'+str(h//2)+'px;background:'+('@CORAL@' if over else fill)+'"></span>'+m+'</span>')
def tile(label,sub,inner,span,bg='#fff',extra=''):
    return ('<div style="grid-column:span '+str(span)+';@BLK@padding:26px 30px;background:'+bg+';display:flex;flex-direction:column;gap:16px;min-height:0;overflow:hidden;'+extra+'">'
            '<div style="display:flex;align-items:baseline;justify-content:space-between;gap:12px;flex-shrink:0"><span style="@LABEL@font-size:22px">'+label+'</span><span style="font-size:20px;font-weight:700;color:@MUTE@;white-space:nowrap">'+sub+'</span></div>'+inner+'</div>')
def stat(n,t,coral=False):
    return ('<div style="flex:1;box-sizing:border-box;border:3px solid @INK@;border-radius:22px;padding:14px 20px;display:flex;align-items:center;gap:16px;background:'+('@CORAL@' if coral else '@BG@')+'">'
            '<span style="@FD@font-size:84px;font-weight:700;line-height:1">'+n+'</span><span style="font-size:26px;font-weight:800;line-height:1.1">'+t+'</span></div>')
def money():
    # Budget overview
    att=[('Groceries','Over',112),('Eating out','Over',104),('Fuel','Used up',100),('Clothes','Going fast',86)]
    rows=''.join('<div style="display:grid;grid-template-columns:200px 1fr 190px 170px;align-items:center;gap:16px;height:52px;flex-shrink:0"><span style="@FD@font-size:30px;font-weight:600">'+n+'</span>'+bar(p,28,over=(w=='Over'))+'<span style="font-size:24px;font-weight:800;text-align:right">'+str(p)+'% used</span><span style="display:flex;justify-content:flex-end">'+word(w)+'</span></div>' for n,w,p in att)
    overview=tile('Budget overview','December',
        '<div style="display:flex;gap:18px;flex-shrink:0">'+stat('2','categories over',True)+stat('1','used up')+stat('9','on track')+'</div>'
        '<div style="@LABEL@font-size:20px;color:@MUTE@;flex-shrink:0">Needs a look</div><div style="display:flex;flex-direction:column;gap:8px">'+rows+'</div>',5)
    # Left to spend
    left=tile('Left to spend','Whole budget',
        '<div style="display:flex;align-items:baseline;gap:16px;flex-shrink:0"><span style="@FD@font-size:150px;font-weight:700;line-height:1">38%</span><span style="font-size:34px;font-weight:800">left</span></div>'
        +'<div style="padding:8px 0 6px;flex-shrink:0">'+bar(62,44,mark=55)+'</div>'
        +'<div style="display:flex;justify-content:space-between;font-size:22px;font-weight:700;color:@MUTE@;flex-shrink:0"><span>62% used</span><span>Line shows where the month says we should be</span></div>'
        +'<div style="display:flex;align-items:center;gap:14px;margin-top:auto;flex-shrink:0"><span style="@FD@font-size:56px;font-weight:700;line-height:1">11</span><span style="font-size:28px;font-weight:800">days left in December</span></div>'
        +'<div style="display:flex;gap:12px;flex-shrink:0">'+pill('2 over',bg='@CORAL@',fs=24)+pill('1 used up',fs=24)+pill('A little ahead of the month',bg='#fff',fs=24)+'</div>',4,bg='@f@')
    # To review
    rev=tile('To review','Waiting for you',
        '<div style="flex:1;display:flex;flex-direction:column;gap:16px;min-height:0">'
        '<div style="flex:1;box-sizing:border-box;border:3px solid @INK@;border-radius:22px;background:@BG@;padding:12px 22px;display:flex;align-items:center;gap:20px"><span style="@FD@font-size:96px;font-weight:700;line-height:1">7</span><span style="font-size:28px;font-weight:800;line-height:1.15">to approve</span></div>'
        '<div style="flex:1;box-sizing:border-box;border:3px solid @INK@;border-radius:22px;background:@BG@;padding:12px 22px;display:flex;align-items:center;gap:20px"><span style="@FD@font-size:96px;font-weight:700;line-height:1">3</span><span style="font-size:28px;font-weight:800;line-height:1.15">with no category</span></div></div>',3)
    # Pots
    pots=[('Holidays','Sinking fund','f',72),('Car repairs','Sinking fund','f',45),('Jo\'s course','Building up','h',58),('Finn\'s camp','Building up','p',31),('Wren\'s birthday','Sinking fund','k',88)]
    prow=''.join('<div style="display:grid;grid-template-columns:260px 1fr 100px;align-items:center;gap:16px;height:72px;flex-shrink:0"><span style="display:flex;align-items:center;gap:12px;min-width:0"><span style="width:26px;height:26px;flex-shrink:0;border-radius:8px;border:3px solid @INK@;background:@'+c+'@"></span><span style="display:flex;flex-direction:column;gap:2px;min-width:0"><span style="@FD@font-size:29px;font-weight:600;line-height:1.05;white-space:nowrap">'+n+'</span><span style="font-size:19px;font-weight:700;color:@MUTE@">'+k+'</span></span></span>'+bar(p,30,fill='@'+c+'@')+'<span style="font-size:26px;font-weight:800;text-align:right">'+str(p)+'%</span></div>' for n,k,c,p in pots)
    potsT=tile('Pots','Building up toward a goal','<div style="display:flex;flex-direction:column;gap:8px">'+prow+'</div>',5)
    # Coming up
    bills=[('Tue','in 2 days','Power'),('Fri','in 5 days','Phone'),('Mon 28','in a week','Car insurance'),('Thu 31','in 10 days','Internet'),('Fri 1','in 11 days','Rent')]
    brow=''.join('<div style="display:grid;grid-template-columns:120px 1fr auto;align-items:center;gap:14px;height:72px;flex-shrink:0"><span style="@FD@font-size:28px;font-weight:700;box-sizing:border-box;border:3px solid @INK@;border-radius:16px;background:@BG@;text-align:center;padding:8px 0">'+d+'</span><span style="@FD@font-size:30px;font-weight:600">'+n+'</span><span style="font-size:22px;font-weight:800;color:@MUTE@">'+w+'</span></div>' for d,w,n in bills)
    coming=tile('Coming up','Bills this fortnight','<div style="display:flex;flex-direction:column;gap:8px">'+brow+'</div>',4)
    # Year so far
    months=['J','F','M','A','M','J','J','A','S','O','N','D']
    over={2,6,10}
    cells=''.join('<span style="height:92px;box-sizing:border-box;border:3px solid @INK@;border-radius:18px;display:flex;flex-direction:column;align-items:center;justify-content:center;font-size:24px;font-weight:800;background:'+('@CORAL@' if i in over else ('#fff' if i<11 else '@BG@;border-style:dashed'))+'"><span>'+m+'</span></span>' for i,m in enumerate(months))
    year=tile('Year so far','Groceries',
        '<div style="display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px;flex-shrink:0">'+cells+'</div>'
        '<div style="margin-top:auto;display:flex;flex-direction:column;gap:6px"><span style="@FD@font-size:46px;font-weight:700;line-height:1.05">Over in 3 of 11 months</span><span style="font-size:22px;font-weight:700;color:@MUTE@">Coral months went over. December is still going.</span></div>',3)
    right=pill('Parents only until you show a part of it',fs=22)+pill('Updated 8 minutes ago',bg='@f@',fs=22)
    body=topbar(h1('Money',68)+pill('December · week 3 of 5',bg='@f@',fs=22),right)+'<div style="'+MAIN+';grid-template-rows:repeat(2,minmax(0,1fr))">'+overview+left+rev+potsT+coming+year+'</div>'+dock('money')
    page('V2Money.dc.html','Money',body)
money()
