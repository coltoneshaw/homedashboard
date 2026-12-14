exec(open('./gen2_base.py').read())
def today():
    PPL=[('c','C','Colton','#','Next · Pickup at 3:00',[('c1','Pack for trip'),('c2','Thaw the pork')],'Move 3 a week · 1 of 3',boxes(3,1,'@INK@',24)),
         ('h','H','Haley','#','Next · Run at 12:00',[('h1','Run 3 miles'),('h2','School form')],'Half marathon · week 2',boxes(13,1,'@INK@',24,5)),
         ('p','P','Philip','V2Kid.dc.html','Next · BJJ at 5:00',[('p1','Make my bed'),('p2','Feed the dogs'),('p3','Set the table')],'Read 20 books · 12 done',boxes(20,12,'@INK@',24,5)),
         ('k','W','Winston','#','Next · BJJ at 5:00',[('k1','Make my bed'),('k2','Tidy my toys'),('k3','Shoes away')],'Ride a bike · step 2 of 4',boxes(4,1,'@INK@',24))]
    cards=''
    for k,l,n,href,nxt,tasks,glabel,gviz in PPL:
        kidsz='24px' if k in 'pk' else '21px'
        rows=''.join('<button onClick="{{ tg_'+i+' }}" style="display:flex;align-items:center;gap:12px;height:52px;flex-shrink:0;background:#fff;border:2px solid @INK@;border-radius:16px;padding:0 12px;text-align:left;white-space:nowrap;overflow:hidden"><span style="{{ bx_'+i+' }}">{{ mk_'+i+' }}</span><span style="font-size:'+kidsz+';{{ tx_'+i+' }}">'+t+'</span></button>' for i,t in tasks)
        cards+=('<div style="@BLK@padding:18px 20px;background:@'+k+'@;display:flex;flex-direction:column;gap:10px;min-width:0;min-height:0">'
          '<a href="'+href+'" style="display:flex;align-items:center;gap:12px;height:56px">'+av(l,'#fff',56,26)+'<span style="@FD@font-size:32px;font-weight:700">'+n+'</span><span style="margin-left:auto;background:@INK@;color:#fff;border-radius:999px;padding:4px 14px;font-size:18px;font-weight:800;white-space:nowrap">{{ left_'+k+' }}</span></a>'
          '<div style="font-size:21px;font-weight:800;height:28px;white-space:nowrap">'+nxt+'</div>'+rows+
          '<a href="V2Goals.dc.html" style="margin-top:auto;display:flex;flex-direction:column;gap:6px"><span style="font-size:19px;font-weight:800;white-space:nowrap">'+glabel+'</span><span style="display:flex">'+gviz+'</span></a></div>')
    dinner=('<div style="@BLK@padding:18px 20px;background:@INK@;color:#fff;display:flex;flex-direction:column;gap:8px;min-width:0;min-height:0"><div style="@LABEL@color:@f@">Dinner tonight · 6:00</div>'
        '<div style="@FD@font-size:34px;font-weight:700;line-height:1.1">Sheet-pan chicken fajitas</div><div style="font-size:20px;font-weight:700">30 minutes · quick for BJJ night</div>'
        '<div style="margin-top:auto;background:@f@;color:@INK@;border-radius:18px;padding:12px 14px;display:flex;flex-direction:column;gap:4px"><span style="font-size:16px;font-weight:800;text-transform:uppercase;letter-spacing:1px">Get ahead for tomorrow</span><span style="font-size:21px;font-weight:800;line-height:1.2">Tonight: move the pork from freezer to fridge</span></div>'
        '<div style="display:flex;gap:10px"><button style="height:48px;padding:0 20px;border-radius:999px;border:0;background:#fff;color:@INK@;font-size:19px;font-weight:800">Recipe</button><button style="height:48px;padding:0 20px;border-radius:999px;border:2px solid #fff;background:none;color:#fff;font-size:19px;font-weight:800">Send to phone</button></div></div>')
    DAYS=[('Mon','14',[('BJJ 5:00','pk')],'Chicken fajitas','30 minutes',0,1),('Tue','15',[('Appointment 4:30','p')],'Crock pot pulled pork','Start it by 9:00 am',1,0),('Wed','16',[('Colton away','c'),('BJJ 5:00','pk')],'Pasta bake','45 minutes',0,0),
          ('Thu','17',[('Colton away','c')],'Leftovers','Nothing to cook',0,0),('Fri','18',[('Early dismissal','pk'),('Colton home','c'),('Family fun night','f')],'Pizza and a movie','Order by 5:30',0,0),
          ('Sat','19',[('Garcias overnight','f')],'Burgers with the Garcias','Buy buns Saturday',1,0),('Sun','20',[('Cookie baking 12:00','f'),('Weekly reset','f')],'Not planned yet','Pick at the reset',1,0)]
    cols=''
    for d,n,items,din,prep,flag,on in DAYS:
        its=''.join('<span style="display:flex;align-items:center;gap:6px;height:30px;flex-shrink:0;font-size:18px;font-weight:800;white-space:nowrap;overflow:hidden">'+dots(ks,14)+t+'</span>' for t,ks in items)
        cols+=('<div style="display:flex;flex-direction:column;gap:4px;min-width:0;box-sizing:border-box;border-radius:20px;padding:10px;border:3px solid '+('@INK@;background:@f@' if on else '@BG@;background:@BG@')+'">'
            '<span style="display:flex;align-items:baseline;gap:8px;height:32px"><span style="@FD@font-size:26px;font-weight:700">'+d+'</span><span style="font-size:20px;font-weight:800">'+n+'</span>'+('<span style="margin-left:auto;font-size:15px;font-weight:800;text-transform:uppercase;letter-spacing:1px">Today</span>' if on else '')+'</span>'+its+
            '<span style="margin-top:auto;display:flex;flex-direction:column;gap:4px;background:#fff;border:2px solid @INK@;border-radius:14px;padding:8px 10px"><span style="font-size:19px;font-weight:800;line-height:1.15">'+din+'</span>'
            '<span style="align-self:flex-start;font-size:16px;font-weight:800;border-radius:8px;padding:2px 8px;white-space:nowrap;'+('background:@CORAL@' if flag else 'background:@BG@;color:@MUTE@')+'">'+prep+'</span></span></div>')
    strip=('<div style="@BLK@padding:16px 20px;background:#fff;display:flex;flex-direction:column;gap:10px;min-height:0">'
        '<div style="display:flex;align-items:center;justify-content:space-between;height:26px"><span style="@LABEL@">This week · plans on top, dinner underneath</span><span style="display:flex;align-items:center;gap:16px;font-size:17px;font-weight:700;color:@MUTE@"><span style="display:flex;align-items:center;gap:6px"><span style="width:16px;height:16px;border-radius:5px;background:@CORAL@"></span>needs doing ahead</span><span style="display:flex;align-items:center;gap:6px">'+dots('f',14)+'everyone</span></span></div>'
        '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:12px">'+cols+'</div></div>')
    left='<h1 style="margin:0;@FD@font-size:64px;font-weight:700;line-height:1">10:05</h1><span style="@FD@font-size:30px;font-weight:500">Monday, December 14</span>'
    right=(pill('34° and cloudy',fs=22)+pill('Movie night · 5 of 7 jobs done',bg='@f@',fs=22)
        +'<a href="V2Year.dc.html" style="display:inline-flex;align-items:center;height:48px;box-sizing:border-box;background:@INK@;color:#fff;border-radius:999px;padding:0 20px;font-size:21px;font-weight:800">2027 · Intentional</a>')
    main=('<div style="flex:1;min-height:0;display:grid;grid-template-rows:410px minmax(0,1fr);gap:24px">'
        '<div style="display:grid;grid-template-columns:1fr 1fr 1.25fr 1.25fr 1.3fr;gap:20px;min-height:0">'+cards+dinner+'</div>'+strip+'</div>')
    body=topbar2(left,right,72)+main+dock('today')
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
today()
