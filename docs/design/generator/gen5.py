D='./'
src=open(D+'gen4.py').read()
i=src.index("    p=OUT+'V2Today.dc.html'; h=open(p).read()")
src=src[:i]
a="def today():"; assert src.count(a)==1
src=src.replace(a,"def today(fname='V2Today.dc.html',title='Today'):")
a="page('V2Today.dc.html','Today',body,js)"; assert src.count(a)==1
src=src.replace(a,"page(fname,title,body,js)")
base=open(D+'gen2_base.py').read()
a="str(int(m*26))"; assert base.count(a)==1
base2=base.replace(a,"str(int(m*50))")
open(D+'gen2_big.py','w').write(base2)
src=src.replace("gen2_base.py","gen2_big.py")
exec(src)
PATCH['V2Goals.dc.html']=[('height:204px','height:300px'),('@FD@font-size:25px','@FD@font-size:31px'),('font-size:16px;font-weight:700;white-space:nowrap','font-size:19px;font-weight:700;white-space:nowrap'),
  ('padding:3px 12px;font-size:14px;font-weight:800;white-space:nowrap','padding:4px 14px;font-size:17px;font-weight:800;white-space:nowrap'),('font-size:14px;font-weight:800;text-transform:uppercase','font-size:16px;font-weight:800;text-transform:uppercase')]
PATCH['V2Kid.dc.html']+=[('height:112px','height:150px')]
PATCH['V2Reset.dc.html']+=[('height:84px','height:110px'),('@FD@font-size:25px','@FD@font-size:30px'),('font-size:18px;font-weight:700;color:@MUTE@','font-size:21px;font-weight:700;color:@MUTE@')]
SPATCH={'V2Kid.dc.html':[('font-size:40px','font-size:50px'),('width:72px;height:72px','width:88px;height:88px')]}
DIMS=[('width:1920px;height:1080px','width:2560px;height:1440px'),('"width":1920,"height":1080','"width":2560,"height":1440'),('padding:36px 40px','padding:44px')]
ROOT='width:2560px;height:1440px;box-sizing:border-box;background:#f2f0fa;color:#1d1d27;font-family:Nunito,system-ui,sans-serif;padding:44px;display:flex;flex-direction:column;gap:28px'
def strip(inner): return '<svg aria-hidden="true" width="2560" height="44" viewBox="0 0 2560 44" style="position:absolute;top:0;left:0;pointer-events:none">'+inner+'</svg>'
def deco():
    S=' stroke="#1d1d27" stroke-width="2"'
    wire='<path d="M0 10'+''.join(' Q %d 34 %d 10'%(i*80+40,(i+1)*80) for i in range(32))+'" fill="none"'+S+'></path>'
    x=wire+''.join('<ellipse cx="%d" cy="27" rx="7" ry="10" fill="%s"%s></ellipse>'%(i*80+40,['#e03131','#2f9e44','#f5b700','#1c7ed6'][i%4],S) for i in range(32))
    v=''.join('<path transform="translate(%d %d) scale(%s)" d="M0 6 C-10 -6 -22 4 0 20 C22 4 10 -6 0 6Z" fill="%s"%s></path>'%(i*128+64,[8,14][i%2],['1.2','0.9'][i%2],['#ff6b9d','#ffb3d4'][i%2],S) for i in range(20))
    e=''.join('<ellipse cx="%d" cy="22" rx="11" ry="15" transform="rotate(%d %d 22)" fill="%s"%s></ellipse>'%(i*128+64,[-12,10,0][i%3],i*128+64,['#ffd6e7','#c9f2d8','#cbb8ff','#ffe37a','#9ec9ff'][i%5],S) for i in range(20))
    def bunt(cols): return '<path d="M0 6 H2560" fill="none"'+S+'></path>'+''.join('<path d="M%d 6 L%d 6 L%d 38 Z" fill="%s"%s></path>'%(i*80+10,i*80+70,i*80+40,cols[i%len(cols)],S) for i in range(32))
    out=''
    for k,inner in [('xmas',x),('val',v),('easter',e),('hall',bunt(['#ff922b','#1d1d27'])),('bday',bunt(['#9ec9ff','#ffb3d4','#9be7b8','#cbb8ff','#ffe37a']))]:
        out+='<sc-if value="{{ is_'+k+' }}" hint-placeholder-val="'+('true' if k=='xmas' else 'false')+'">'+strip(inner)+'</sc-if>'
    names=[('none','Everyday'),('xmas','Christmas'),('val','Valentine\'s'),('easter','Easter'),('hall','Halloween'),('bday','Birthday')]
    out+=('<div style="position:absolute;left:700px;top:48px;width:720px;display:flex;flex-direction:column;align-items:center;gap:6px;border:2px dashed #4a4a5a;border-radius:20px;padding:8px 0 10px"><span style="font-size:15px;font-weight:800;text-transform:uppercase;letter-spacing:1px;color:#4a4a5a">Design preview only · pick a theme</span><div style="display:flex;gap:6px">'
        +''.join('<button onClick="{{ pick_'+k+' }}" style="{{ chip_'+k+' }}">'+n+'</button>' for k,n in names)+'</div></div>')
    return out
THJS='''const TH = {
none: ['#f2f0fa', '#1d1d27', 'Movie night · 5 of 7 jobs done'],
xmas: ['#edf6ee', '#c92a2a', '11 sleeps to Christmas'],
val: ['#fdeef3', '#d6336c', 'Happy Valentine\\'s Day'],
easter: ['#f4f8e8', '#7b5cd6', 'Egg hunt on Sunday at 10:00'],
hall: ['#fff1e0', '#e8590c', 'Trick or treat at 6:00'],
bday: ['#f2f0fa', '#7b5cd6', 'Happy birthday, Winston!'] };
const t = TH[s.theme];
const out = { greet: t[2], root: 'position:relative;' + ROOTSTYLE + ';--sh:' + t[1] + ';background:' + t[0] };
Object.keys(TH).forEach((k) => {
out['is_' + k] = s.theme === k;
out['pick_' + k] = () => this.setState({ done: s.done, theme: k });
out['chip_' + k] = 'height:42px;padding:0 14px;border-radius:999px;border:2px solid #1d1d27;font-size:17px;font-weight:800;white-space:nowrap;' + (s.theme === k ? 'background:#1d1d27;color:#fff' : 'background:#fff;color:#1d1d27');
});'''.replace('ROOTSTYLE',"'"+ROOT.replace('background:#f2f0fa;','')+"'")
_p2=page
def page(fname,title,body,script=NOSCRIPT):
    for a,b in SPATCH.get(fname,[]):
        assert a in script,(fname,a); script=script.replace(a,b)
    _p2(fname,title,body,script)
    p=OUT+fname; h=open(p).read()
    for a,b in DIMS:
        assert h.count(a)==1,(fname,a); h=h.replace(a,b)
    if fname=='V2Themes.dc.html':
        R=[('<div style="'+ROOT+'">','<div style="{{ root }}">'+deco()),('Movie night · 5 of 7 jobs done','{{ greet }}'),('const out = {};',THJS),
           ("state = { done: { p1: true, k2: true } };","state = { done: { p1: true, k2: true }, theme: 'xmas' };"),('this.setState({ done: { ...s.done, [id]: !on } })','this.setState({ done: { ...s.done, [id]: !on }, theme: s.theme })')]
        for a,b in R:
            assert h.count(a)==1,(fname,a[:40]); h=h.replace(a,b)
        assert 'box-shadow:8px 8px 0 #1d1d27' in h
        h=h.replace('box-shadow:8px 8px 0 #1d1d27','box-shadow:8px 8px 0 var(--sh)')
        c=Chk(); c.feed(h.split('<script type="text/x-dc"')[0]+'</body></html>')
        if c.err: print('TAG PROBLEM themes',c.err[:3])
    open(p,'w').write(h)
today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); kid(); reset()
