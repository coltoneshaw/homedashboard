# Themes as presets (banner + colour scheme + decoration), admin Themes tab, parents earn stars.
import json
D='./'
s9=open(D+'gen9.py').read()
i=s9.rindex("today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); reset(); admin()")
exec(s9[:i])
PATCH.setdefault('V2Rewards.dc.html',[]).append(('Tick a job and a star lights up in your colour.','Everyone\'s jobs count, parents too. Each one lights a star in your colour.'))
SPATCH.setdefault('V2Rewards.dc.html',[]).append(("['j2', 'Set the table', 'Philip', 'p']","['j2', 'Take out the bins', 'Colton', 'c']"))
# name: ground, shadow, accent, dark, banner bg, banner text, greeting, runs
TH10=[('none','Everyday','#f2f0fa','#1d1d27','#ffe37a','#1d1d27','','#1d1d27','Movie night · 5 of 7 jobs done','All year'),
 ('xmas','Christmas','#edf6ee','#c92a2a','#ffc9c9','#14532d','#c92a2a','#ffffff','11 sleeps to Christmas','Dec 1 to Dec 26'),
 ('val','Valentine\\\'s','#fdeef3','#d6336c','#ffe3e3','#a61e4d','#e64980','#ffffff','Happy Valentine\\\'s Day','Feb 7 to Feb 14'),
 ('easter','Easter','#f4f8e8','#7b5cd6','#fff3a0','#5f3dc4','#d8f5a2','#1d1d27','Egg hunt on Sunday at 10:00','Week before Easter'),
 ('hall','Halloween','#fff1e0','#e8590c','#ffc078','#2b2140','#2b2140','#ffc078','Trick or treat at 6:00','Oct 24 to Oct 31'),
 ('bday','Birthday','#f2f0fa','#7b5cd6','#ffe37a','#1d1d27','#cbb8ff','#1d1d27','Happy birthday, Winston!','On each birthday')]
HDR='height:96px;flex-shrink:0;display:flex;align-items:center;justify-content:space-between;gap:24px'
PILL='display:inline-flex;align-items:center;gap:8px;background:#ffe37a;color:#1d1d27;border:2px solid #1d1d27;border-radius:999px;padding:6px 16px;font-size:23px;font-weight:800;white-space:nowrap;'
THJS10='const TH = {\n'+',\n'.join("%s: ['%s', '%s', '%s', '%s', '%s', '%s', '%s']"%(k,g,sh,ac,dk,bb,bf,gr) for k,n,g,sh,ac,dk,bb,bf,gr,runs in TH10)+''' };
const t = TH[s.theme];
const out = { greet: t[6], root: 'position:relative;' + ROOTSTYLE + ';--sh:' + t[1] + ';--acc:' + t[2] + ';--dk:' + t[3] + ';background:' + t[0] };
out.banner = 'HDR' + (t[4] ? ';background:' + t[4] + ';color:' + t[5] + ';border:3px solid #1d1d27;border-radius:28px;padding:0 28px;box-sizing:border-box;box-shadow:8px 8px 0 ' + t[1] : '');
out.greetStyle = t[4] ? 'font-family:Fredoka,sans-serif;font-size:38px;font-weight:700;white-space:nowrap;color:' + t[5] : 'PILL';
Object.keys(TH).forEach((k) => {
out['is_' + k] = s.theme === k;
out['pick_' + k] = () => this.setState({ done: s.done, theme: k });
out['chip_' + k] = 'height:42px;padding:0 14px;border-radius:999px;border:2px solid #1d1d27;font-size:17px;font-weight:800;white-space:nowrap;' + (s.theme === k ? 'background:#1d1d27;color:#fff' : 'background:#fff;color:#1d1d27');
});'''.replace('ROOTSTYLE',"'"+ROOT.replace('background:#f2f0fa;','')+"'").replace('HDR',HDR).replace('PILL',PILL)
_p10=page
def page(fname,title,body,script=NOSCRIPT):
    _p10(fname,title,body,script)
    if fname!='V2Themes.dc.html': return
    p=OUT+fname; h=open(p).read()
    a=h.index('const TH = {'); b=h.index('});',h.index("out['chip_' + k]"))+3
    h=h[:a]+THJS10+h[b:]
    for x,y in [('<div style="'+HDR+'">','<div style="{{ banner }}">'),('<span style="'+PILL+'">{{ greet }}</span>','<span style="{{ greetStyle }}">{{ greet }}</span>'),
                ('border:2px dashed #4a4a5a;border-radius:20px;padding:8px 0 10px','border:2px dashed #4a4a5a;border-radius:20px;padding:8px 0 10px;background:#fff;color:#1d1d27')]:
        assert h.count(x)==1,x[:50]; h=h.replace(x,y)
    a=h.index('<script type="text/x-dc"')
    top=h[:a].replace('background:#ffe37a','background:var(--acc)').replace('background:#1d1d27','background:var(--dk)')
    h=top+h[a:]
    c=Chk(); c.feed(top+'</body></html>')
    if c.err: print('TAG PROBLEM themes',c.err[:3])
    open(p,'w').write(h)
def adminthemes():
    tabs=''.join('<span style="height:48px;display:inline-flex;align-items:center;padding:0 20px;border-radius:999px;border:2px solid @INK@;font-size:18px;font-weight:800;'+('background:@INK@;color:#fff' if t=='Themes' else 'background:#fff')+'">'+t+'</span>' for t in ['People','Chores','Rewards','Themes','Integrations','Devices'])
    sw='<span style="width:26px;height:26px;border-radius:8px;border:2px solid @INK@;background:{{ %s }}"></span>'
    rows=('<sc-for list="{{ rows }}" as="r" hint-placeholder-count="6"><div onClick="{{ r.pick }}" style="{{ r.style }}"><span style="display:flex;gap:4px">'+sw%'r.c1'+sw%'r.c2'+sw%'r.c3'+'</span>'
      '<span style="flex:1;display:flex;flex-direction:column"><span style="font-size:21px;font-weight:800">{{ r.name }}</span><span style="font-size:16px;font-weight:700;color:@MUTE@">{{ r.runs }}</span></span>'
      '<button onClick="{{ r.tog }}" style="{{ r.togStyle }}">{{ r.togLabel }}</button></div></sc-for>')
    left=('<div style="flex:1;min-width:0;@BLK@background:#fff;display:flex;flex-direction:column;gap:8px;min-height:0"><div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:6px"><span style="@LABEL@">Ready-made themes</span><span style="font-size:17px;font-weight:700;color:@MUTE@">Turns on by itself on its dates</span></div>'+rows+
      '<button style="margin-top:auto;height:56px;border-radius:16px;border:3px dashed @INK@;background:none;font-size:20px;font-weight:800">+ Copy one to make your own</button></div>')
    def row(t,ctl): return '<div style="display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:54px"><span style="font-size:20px;font-weight:800">'+t+'</span>'+ctl+'</div>'
    def val(v): return '<span style="display:inline-flex;align-items:center;gap:8px;height:44px;border:2px solid @INK@;border-radius:999px;padding:0 16px;font-size:18px;font-weight:800;background:#fff;white-space:nowrap">'+v+'</span>'
    big='<span style="width:40px;height:40px;border-radius:10px;border:2px solid @INK@;background:{{ %s }}"></span>'
    right=('<div style="width:600px;flex-shrink:0;display:flex;flex-direction:column;gap:24px;min-height:0"><div style="@BLK@padding:24px;background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@">{{ selName }} swaps these</div>'
      '<div style="{{ selBanner }}">{{ selGreet }}</div>'
      +row('Banner','<span style="display:flex;gap:8px">'+val('{{ selBannerText }}')+'</span>')
      +row('Colour scheme','<span style="display:flex;gap:8px;align-items:center">'+big%'d1'+big%'d2'+big%'d3'+big%'d4'+'</span>')
      +row('Top decoration',val('{{ selDeco }}'))
      +row('Runs',val('{{ selRuns }}'))
      +row('Right now','<span style="display:flex;gap:8px"><button onClick="{{ force }}" style="{{ forceStyle }}">{{ forceLabel }}</button></span>')
      +'<div style="margin-top:auto;display:flex;align-items:center;justify-content:space-between;gap:12px"><span style="font-size:16px;font-weight:700;color:@MUTE@;line-height:1.3">Layout and each person\'s colour never change.</span><a href="V2Themes.dc.html" style="display:inline-flex;align-items:center;height:48px;border-radius:999px;background:@INK@;color:#fff;padding:0 22px;font-size:18px;font-weight:800;white-space:nowrap">See it on the wall</a></div></div></div>')
    body=('<div style="display:flex;align-items:center;justify-content:space-between;height:64px;flex-shrink:0">'+h1('Admin',48)+'<div style="display:flex;gap:8px">'+tabs+'</div></div><div style="flex:1;min-height:0;display:flex;gap:24px">'+left+right+'</div>')
    deco={'none':'None','xmas':'String of lights','val':'Hearts','easter':'Eggs','hall':'Orange and black bunting','bday':'Bunting in family colours'}
    T=[[n.replace("\\\\'","'").replace("\\'","'"),g,sh,ac,dk,bb,bf,gr.replace("\\'","'"),runs,deco[k]] for k,n,g,sh,ac,dk,bb,bf,gr,runs in TH10]
    js='''class Component extends DCLogic {
state = { sel: 1, on: [true, true, true, true, true, true], forced: -1 };
renderVals() {
const s = this.state;
const T = @T@;
const set = (o) => this.setState({ sel: s.sel, on: s.on, forced: s.forced, ...o });
const t = T[s.sel];
return {
rows: T.map((r, i) => ({ name: r[0], runs: r[8], c1: r[1], c2: r[3], c3: r[5] || r[4], pick: () => set({ sel: i }),
style: 'display:flex;align-items:center;gap:16px;height:72px;flex-shrink:0;box-sizing:border-box;border:2px solid @INK@;border-radius:16px;padding:0 16px;cursor:pointer;background:' + (s.sel === i ? '#ffe37a' : '#fff'),
tog: (e) => { if (e && e.stopPropagation) e.stopPropagation(); if (i > 0) set({ on: s.on.map((v, k) => (k === i ? !v : v)) }); },
togLabel: i === 0 ? 'Default' : s.on[i] ? 'On' : 'Off',
togStyle: 'width:104px;height:44px;border-radius:999px;border:2px solid @INK@;font-size:17px;font-weight:800;' + (s.on[i] ? 'background:@INK@;color:#fff' : 'background:#fff;color:@MUTE@') })),
selName: t[0], selGreet: t[7], selBannerText: t[5] ? 'Coloured banner with greeting' : 'Plain header', selDeco: t[9], selRuns: t[8],
selBanner: 'height:84px;flex-shrink:0;display:flex;align-items:center;justify-content:center;border:3px solid @INK@;border-radius:20px;font-family:Fredoka,sans-serif;font-size:30px;font-weight:700;margin:6px 0 8px;background:' + (t[5] || t[1]) + ';color:' + t[6] + ';box-shadow:6px 6px 0 ' + t[2],
d1: t[1], d2: t[3], d3: t[4], d4: t[2],
force: () => set({ forced: s.forced === s.sel ? -1 : s.sel }),
forceLabel: s.forced === s.sel ? 'Showing now · tap to stop' : 'Show it now',
forceStyle: 'height:44px;border-radius:999px;border:2px solid @INK@;padding:0 18px;font-size:18px;font-weight:800;' + (s.forced === s.sel ? 'background:#ffe37a' : 'background:#fff')
};
}
}'''.replace('@T@',json.dumps(T))
    page('V2AdminThemes.dc.html','Admin: themes',body,js)
    p=OUT+'V2AdminThemes.dc.html'; h=open(p).read()
    for a,b in [('width:2560px;height:1440px','width:1440px;height:900px'),('"width":2560,"height":1440','"width":1440,"height":900'),('padding:44px','padding:36px 40px'),('gap:28px">','gap:24px">')]:
        assert h.count(a)>=1,a; h=h.replace(a,b,1)
    open(p,'w').write(h)
today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); reset(); admin(); adminthemes()
READ=True
kid(); rewards()
cj=json.load(open(OUT+'canvas.json'))
cj['boards']['V2AdminThemes.dc.html']={"title":"Admin (laptop): themes","page":"wall27","is_interactive":True,"x":1520,"y":4680,"w":1440,"h":900}
cj['boards']['V2Themes.dc.html']['title']='Themes: banner, colours, decoration (tap one)'
json.dump(cj,open(OUT+'canvas.json','w'))
