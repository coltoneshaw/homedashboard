exec(open('./gen2_base.py').read())
def today():
    g='<div style="display:grid;grid-template-columns:260px repeat(14,minmax(0,1fr));grid-template-rows:28px repeat(4,100px);row-gap:10px;align-items:center">'
    for i,hh in enumerate(['7','8','9','10','11','12','1','2','3','4','5','6','7','8']):
        g+=f('<span style="grid-row:1;grid-column:[[c]];font-size:19px;font-weight:800;color:@MUTE@;padding-left:8px;border-left:2px solid @LINE@">[[h]]</span>',c=i+2,h=hh)
    rows=[('c','C','Colton','Home today','#'),('h','H','Haley','Run day','#'),('p','P','Philip','School, then BJJ','V2Kid.dc.html'),('k','W','Winston','School, then BJJ','#')]
    for r,(k,l,n,sub,href) in enumerate(rows):
        g+=f('<a href="[[href]]" style="grid-row:[[r]];grid-column:1;display:flex;align-items:center;gap:14px;height:100px">[[av]]<span style="display:flex;flex-direction:column;gap:2px"><span style="@FD@font-size:30px;font-weight:700;line-height:1.1">[[n]]</span><span style="font-size:19px;font-weight:700;color:@MUTE@">[[sub]]</span></span></a>',href=href,r=r+2,av=av(l,'@'+k+'@',68),n=n,sub=sub)
        g+=f('<span style="grid-row:[[r]];grid-column:2 / span 14;height:100px;border-radius:22px;background:@BG@"></span>',r=r+2)
    EV='<span style="grid-row:[[r]];grid-column:[[c]] / span [[sp]];height:78px;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;justify-content:center;padding:0 12px;border:[[bw]] solid @INK@;border-radius:16px;background:[[bg]];line-height:1.15;overflow:hidden;white-space:nowrap"><span style="font-size:21px;font-weight:800">[[t]]</span><span style="font-size:18px;font-weight:700">[[tm]]</span></span>'
    for r,c,sp,t,tm,bg,bw in [(0,10,2,'Pickup','3:00','@c@','3px'),(0,15,1,'Bulls','8:00','@c@','3px'),(1,3,2,'Drop-off','8:15','@h@','3px'),(1,7,2,'Run · 3 miles','12:00','@h@','3px'),
                              (2,3,7,'School','8:00 to 3:00','#fff','2px'),(2,12,1,'BJJ','5:00','@p@','3px'),(3,3,7,'School','8:00 to 3:00','#fff','2px'),(3,12,1,'BJJ','5:00','@k@','3px')]:
        g+=f(EV,r=r+2,c=c,sp=sp,t=t,tm=tm,bg=bg,bw=bw)
    g+='<span style="grid-row:2 / span 4;grid-column:13 / span 2;align-self:stretch;box-sizing:border-box;z-index:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;border:3px solid @INK@;border-radius:22px;background:@f@"><span style="@FD@font-size:32px;font-weight:700">Dinner</span><span style="font-size:20px;font-weight:800">at 6:00</span></span>'
    g+='<span style="grid-row:1 / span 5;grid-column:5;align-self:stretch;justify-self:start;width:5px;border-radius:3px;background:#e03131;z-index:2"></span></div>'
    tl=('<div style="@BLK@padding:22px 28px;background:#fff;height:560px;flex-shrink:0;display:flex;flex-direction:column;gap:14px">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:28px"><span style="@LABEL@">Everyone\'s day</span><span style="font-size:19px;font-weight:700;color:@MUTE@">Red line is now · tap a face for your own day</span></div>'+g+'</div>')
    DAYS=[('Mon','14',[('BJJ 5:00','pk')],'Chicken fajitas','30 minutes',0,1),('Tue','15',[('Appointment 4:30','p')],'Crock pot pulled pork','Start by 9 am',1,0),('Wed','16',[('Colton away','c'),('BJJ 5:00','pk')],'Pasta bake','45 minutes',0,0),
          ('Thu','17',[('Colton away','c')],'Leftovers','Nothing to cook',0,0),('Fri','18',[('Early dismissal','pk'),('Colton home','c'),('Family fun night','f')],'Pizza and a movie','Order by 5:30',0,0),
          ('Sat','19',[('Garcias overnight','f')],'Burgers with the Garcias','Buy buns',1,0),('Sun','20',[('Cookies 12:00','f'),('Weekly reset','f')],'Not planned yet','Pick at reset',1,0)]
    cols=''
    for d,n,items,din,prep,flag,on in DAYS:
        its=''.join('<span style="display:flex;align-items:center;gap:6px;height:32px;flex-shrink:0;font-size:17px;font-weight:800;white-space:nowrap;overflow:hidden">'+dots(ks,14)+t+'</span>' for t,ks in items)
        cols+=('<div style="display:flex;flex-direction:column;gap:6px;min-width:0;box-sizing:border-box;border-radius:22px;padding:12px;border:3px solid '+('@INK@;background:@f@' if on else '@BG@;background:@BG@')+'">'
            '<span style="display:flex;align-items:baseline;gap:8px;height:36px"><span style="@FD@font-size:30px;font-weight:700">'+d+'</span><span style="font-size:22px;font-weight:800">'+n+'</span>'+('<span style="margin-left:auto;font-size:15px;font-weight:800;text-transform:uppercase;letter-spacing:1px">Today</span>' if on else '')+'</span>'+its+
            '<span style="margin-top:auto;display:flex;flex-direction:column;gap:6px;background:#fff;border:2px solid @INK@;border-radius:16px;padding:10px 12px"><span style="font-size:15px;font-weight:800;text-transform:uppercase;letter-spacing:1px;color:@MUTE@">Dinner</span><span style="@FD@font-size:22px;font-weight:700;line-height:1.15">'+din+'</span>'
            '<span style="align-self:flex-start;font-size:16px;font-weight:800;border-radius:8px;padding:3px 8px;white-space:nowrap;'+('background:@CORAL@' if flag else 'background:@BG@;color:@MUTE@')+'">'+prep+'</span></span></div>')
    strip=('<div style="@BLK@padding:20px 28px;background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:12px">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:28px"><span style="@LABEL@">This week</span><span style="display:flex;align-items:center;gap:18px;font-size:18px;font-weight:700;color:@MUTE@"><span style="display:flex;align-items:center;gap:6px"><span style="width:16px;height:16px;border-radius:5px;background:@CORAL@"></span>needs doing ahead</span><span style="display:flex;align-items:center;gap:6px">'+dots('f',14)+'everyone</span><span>Dec 23 · Seven Fishes</span><span>Dec 25 · Christmas</span></span></div>'
        '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:14px">'+cols+'</div></div>')
    dinner=('<div style="@BLK@padding:22px 24px;background:@INK@;color:#fff;height:300px;flex-shrink:0;display:flex;gap:20px">'
        '<div style="flex:1;min-width:0;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@color:@f@">Dinner tonight · 6:00</div><div style="@FD@font-size:40px;font-weight:700;line-height:1.08">Sheet-pan chicken fajitas</div><div style="font-size:21px;font-weight:700">30 minutes · quick for BJJ night</div>'
        '<div style="margin-top:auto;display:flex;gap:10px"><button style="height:50px;padding:0 22px;border-radius:999px;border:0;background:#fff;color:@INK@;font-size:20px;font-weight:800">Recipe</button><button style="height:50px;padding:0 22px;border-radius:999px;border:2px solid #fff;background:none;color:#fff;font-size:20px;font-weight:800">Send to phone</button></div></div>'
        '<div style="width:290px;flex-shrink:0;box-sizing:border-box;background:@f@;color:@INK@;border-radius:22px;padding:16px 18px;display:flex;flex-direction:column;gap:8px"><span style="font-size:16px;font-weight:800;text-transform:uppercase;letter-spacing:1px">Get ahead for tomorrow</span><span style="@FD@font-size:26px;font-weight:700;line-height:1.15">Tonight: move the pork from freezer to fridge</span><span style="margin-top:auto;font-size:18px;font-weight:700">For Tuesday\'s crock pot</span></div></div>')
    PPL=[('c','C','Colton','#',[('c1','Pack for Wednesday'),('c2','Thaw the pork tonight')],'Move 3 a week · 1 of 3',boxes(3,1,'@INK@',24)),
         ('h','H','Haley','#',[('h1','Run 3 miles'),('h2','Sign the school form')],'Half marathon · week 2 of 13',boxes(13,1,'@INK@',24,5)),
         ('p','P','Philip','V2Kid.dc.html',[('p1','Make my bed'),('p2','Feed the dogs'),('p3','Set the table')],'Read 20 books · 12 done',boxes(20,12,'@INK@',24,5)),
         ('k','W','Winston','#',[('k1','Make my bed'),('k2','Tidy my toys'),('k3','Shoes away')],'Ride a bike · step 2 of 4',boxes(4,1,'@INK@',24))]
    cards=''
    for k,l,n,href,tasks,glabel,gviz in PPL:
        sz='25px' if k in 'pk' else '21px'
        rws=''.join('<button onClick="{{ tg_'+i+' }}" style="display:flex;align-items:center;gap:12px;height:52px;flex-shrink:0;background:#fff;border:2px solid @INK@;border-radius:16px;padding:0 12px;text-align:left;white-space:nowrap;overflow:hidden"><span style="{{ bx_'+i+' }}">{{ mk_'+i+' }}</span><span style="font-size:'+sz+';{{ tx_'+i+' }}">'+t+'</span></button>' for i,t in tasks)
        cards+=('<div style="@BLK@padding:18px 20px;background:@'+k+'@;display:flex;flex-direction:column;gap:10px;min-width:0;min-height:0">'
          '<a href="'+href+'" style="display:flex;align-items:center;gap:12px;height:54px">'+av(l,'#fff',52,24)+'<span style="@FD@font-size:30px;font-weight:700">'+n+'</span><span style="margin-left:auto;background:@INK@;color:#fff;border-radius:999px;padding:4px 14px;font-size:18px;font-weight:800;white-space:nowrap">{{ left_'+k+' }}</span></a>'+rws+
          '<a href="V2Goals.dc.html" style="margin-top:auto;display:flex;flex-direction:column;gap:6px"><span style="font-size:19px;font-weight:800;white-space:nowrap">'+glabel+'</span><span style="display:flex">'+gviz+'</span></a></div>')
    ppl=('<div style="flex:1;min-height:0;display:flex;flex-direction:column;gap:12px"><div style="display:flex;align-items:center;justify-content:space-between;height:28px"><span style="@LABEL@">To do today, and one goal each</span><span style="font-size:18px;font-weight:700;color:@MUTE@">Tap to tick</span></div>'
        '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(2,minmax(0,1fr));gap:24px">'+cards+'</div></div>')
    left='<h1 style="margin:0;@FD@font-size:84px;font-weight:700;line-height:1">10:05</h1><span style="@FD@font-size:36px;font-weight:500">Monday, December 14</span>'
    right=(pill('34° and cloudy · high of 41°',fs=23)+pill('Movie night · 5 of 7 jobs done',bg='@f@',fs=23)
        +'<a href="V2Year.dc.html" style="display:inline-flex;align-items:center;height:52px;box-sizing:border-box;background:@INK@;color:#fff;border-radius:999px;padding:0 22px;font-size:22px;font-weight:800">2027 · Intentional</a>')
    main=('<div style="flex:1;min-height:0;display:flex;gap:28px"><div style="flex:1;min-width:0;display:flex;flex-direction:column;gap:28px">'+tl+strip+'</div>'
        '<div style="width:804px;flex-shrink:0;display:flex;flex-direction:column;gap:28px">'+dinner+ppl+'</div></div>')
    body=topbar2(left,right,96)+main+dock('today')
    js='''class Component extends DCLogic {
state = { done: { p1: true, k2: true } };
renderVals() {
const s = this.state;
const ids = ['c1', 'c2', 'h1', 'h2', 'p1', 'p2', 'p3', 'k1', 'k2', 'k3'];
const out = {};
ids.forEach((id) => {
const on = !!s.done[id];
out['tg_' + id] = () => this.setState({ done: { ...s.done, [id]: !on } });
out['mk_' + id] = on ? '✓' : '';
out['bx_' + id] = 'width:34px;height:34px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:3px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:18px;font-weight:800;color:#fff;background:' + (on ? '@INK@' : '#fff');
out['tx_' + id] = 'font-weight:800;' + (on ? 'text-decoration:line-through;color:@MUTE@' : '');
});
['c', 'h', 'p', 'k'].forEach((k) => {
const n = ids.filter((id) => id[0] === k && !s.done[id]).length;
out['left_' + k] = n === 0 ? 'All done' : n + ' left';
});
return out;
}
}'''
    page('V2Today.dc.html','Today',body,js)
    p=OUT+'V2Today.dc.html'; h=open(p).read()
    for a,b in [('width:1920px;height:1080px','width:2560px;height:1440px'),('"width":1920,"height":1080','"width":2560,"height":1440'),('padding:36px 40px','padding:44px')]:
        assert h.count(a)==1,a
        h=h.replace(a,b)
    open(p,'w').write(h)
today()
