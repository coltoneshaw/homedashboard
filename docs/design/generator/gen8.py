D='./'
s7=open(D+'gen7.py').read()
a="today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); kid(); reset(); rewards()"
assert s7.count(a)==1
exec(s7.replace(a,''))
ICON['speak']='<path d="M4 9v6h4l5 4V5L8 9z"></path><path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11"></path>'
READ=False
RSTY='display:flex;align-items:center;gap:12px;height:76px;padding:0 30px;border-radius:999px;border:3px solid #1d1d27;font-size:23px;font-weight:800;'
SAY="const say = (t) => { try { window.speechSynthesis.cancel(); window.speechSynthesis.speak(new SpeechSynthesisUtterance(t)); } catch (e) { /* no voice here */ } };\nconst readStyle = '"+RSTY+"' + (s.read ? 'background:#1d1d27;color:#fff' : 'background:#fff;color:#1d1d27');\n"
_dock=dock
def dock(active=None,me=None):
    h=_dock(active,me)
    btn=('<button onClick="{{ readToggle }}" style="{{ readStyle }}">' if READ else '<button style="'+RSTY+'background:#fff;color:#1d1d27">')+svg(ICON['speak'],30)+'Read to me</button>'
    a='<button style="display:flex;align-items:center;gap:12px;height:76px;padding:0 30px;border-radius:999px;border:3px solid @INK@;background:@f@;font-size:23px;font-weight:800">'
    assert h.count(a)==1
    return h.replace(a,'<div style="display:flex;gap:16px">'+a,1).replace('Talk to me</button>','Talk to me</button>'+btn+'</div>',1)
SPATCH['V2Kid.dc.html']+=[("state = { done: { j1: true } };","state = { done: { j1: true }, read: false };"),
 ("toggle: () => this.setState({ done: { ...s.done, [j[0]]: !s.done[j[0]] } }) })),","toggle: () => { if (s.read) { say(j[1]); } else { this.setState({ done: { ...s.done, [j[0]]: !s.done[j[0]] }, read: false }); } } })),"),
 ("return {\njobs: J.map",SAY+"return {\nreadToggle: () => this.setState({ done: s.done, read: !s.read }),\nreadStyle: readStyle,\njobs: J.map")]
RW=[('Pillow fort',10),('Stay up late',10),('Pick dinner',15),('Ice cream run',15),('Pancake breakfast',20),('Game night',20),('Movie night',20),('Trip to the park',30)]
def mini(sz=22,col='@INK@'): return '<span style="width:'+str(sz)+'px;height:'+str(sz)+'px;flex-shrink:0;background:'+col+';'+STAR+'"></span>'
def rewards():
    stars=('<div style="@BLK@background:#fff;height:440px;flex-shrink:0;display:flex;flex-direction:column;gap:12px"><div style="@LABEL@font-size:21px;">Our stars · every job adds one</div>'
      '<div style="@FD@font-size:52px;font-weight:700;line-height:1.05">{{ headline }}</div>'
      '<div style="display:flex;align-items:center;gap:28px"><div style="width:1068px;flex-shrink:0;display:flex;flex-wrap:wrap;gap:12px"><sc-for list="{{ stars }}" as="s" hint-placeholder-count="20"><span style="width:96px;height:96px;flex-shrink:0;display:flex;align-items:center;justify-content:center;background:@INK@;'+STAR+'"><span style="{{ s.fill }}"></span></span></sc-for></div>'
      '<div style="flex:1;height:204px;box-sizing:border-box;border:3px solid @INK@;border-radius:26px;background:@f@;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:2px"><span style="@FD@font-size:84px;font-weight:700;line-height:1">{{ count }}</span><span style="font-size:24px;font-weight:800">stars to spend</span></div></div>'
      '<div style="margin-top:auto;font-size:24px;font-weight:800">{{ gotLine }}</div></div>')
    jobs=('<div style="@BLK@background:@f@;width:560px;flex-shrink:0;display:flex;flex-direction:column;gap:14px;min-height:0"><div style="@LABEL@font-size:21px;">Jobs left today</div>'
      '<sc-for list="{{ jobs }}" as="j" hint-placeholder-count="3"><button onClick="{{ j.toggle }}" style="display:flex;align-items:center;gap:18px;height:112px;flex-shrink:0;background:#fff;border:3px solid @INK@;border-radius:26px;padding:0 20px;text-align:left"><span style="{{ j.box }}">{{ j.mark }}</span><span style="display:flex;flex-direction:column"><span style="{{ j.text }}">{{ j.title }}</span><span style="font-size:21px;font-weight:700;color:@MUTE@">{{ j.who }}</span></span></button></sc-for>'
      '<div style="margin-top:auto;font-size:24px;font-weight:800;line-height:1.25">Tick a job and a star lights up in your colour.</div></div>')
    tiles=''.join('<button onClick="{{ pick_'+str(i)+' }}" style="{{ rw_'+str(i)+' }}"><span style="display:flex;align-items:center;justify-content:space-between;gap:10px"><span style="@FD@font-size:32px;font-weight:700;line-height:1.1">'+n+'</span><span style="display:flex;align-items:center;gap:6px;background:#fff;color:@INK@;border:2px solid @INK@;border-radius:999px;padding:3px 14px;font-size:24px;font-weight:800">'+mini()+str(p)+'</span></span><span style="font-size:21px;font-weight:700">{{ st_'+str(i)+' }}</span></button>' for i,(n,p) in enumerate(RW))
    menu=('<div style="@BLK@background:#fff;flex:1;min-width:0;display:flex;flex-direction:column;gap:14px;min-height:0"><div style="display:flex;align-items:center;justify-content:space-between"><span style="@LABEL@font-size:21px;">Reward shop · each one costs stars</span><span style="font-size:20px;font-weight:700;color:@MUTE@">Parents set these in Admin</span></div>'
      '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(4,minmax(0,1fr));gap:14px">'+tiles+'</div></div>')
    grad='conic-gradient('+','.join('%s %ddeg %ddeg'%(c,i*45,(i+1)*45) for i,c in enumerate(SEG))+')'
    labels=''.join('<span style="position:absolute;left:50%;top:50%;width:0;height:0;transform:rotate('+str(i*45+22.5)+'deg)"><span style="position:absolute;left:-85px;top:-285px;width:170px;text-align:center;@FD@font-size:26px;font-weight:700;line-height:1.1">'+n+'</span></span>' for i,(n,p) in enumerate(RW))
    WHEEL='width:660px;height:660px;box-sizing:border-box;border-radius:50%;border:6px solid @INK@;position:relative;background:'+grad+';transition:transform 4s cubic-bezier(0.15,0.7,0.1,1);'
    wheel=('<div style="@BLK@background:@BG@;width:944px;flex-shrink:0;display:flex;flex-direction:column;align-items:center;gap:16px;min-height:0"><div style="align-self:flex-start;@LABEL@font-size:21px;">Surprise spin · costs 20 stars</div>'
      '<div style="@FD@font-size:46px;font-weight:700;line-height:1.1;text-align:center;height:52px">{{ wheelMsg }}</div>'
      '<div style="position:relative;width:660px;height:700px;flex-shrink:0;padding-top:40px;box-sizing:border-box"><div style="{{ wheel }}">'+labels+'<span style="position:absolute;left:50%;top:50%;width:96px;height:96px;margin:-48px 0 0 -48px;border-radius:50%;background:@INK@"></span></div>'
      '<span style="position:absolute;left:50%;top:0;margin-left:-34px;width:0;height:0;border-left:34px solid transparent;border-right:34px solid transparent;border-top:64px solid @INK@"></span></div>'
      '<button onClick="{{ spin }}" style="{{ spinStyle }}">{{ spinLabel }}</button>'
      '<div style="font-size:24px;font-weight:800;text-align:center">A spin can land on anything, even the 30-star one.</div></div>')
    main='<div style="flex:1;min-height:0;display:flex;gap:28px"><div style="flex:1;min-width:0;display:flex;flex-direction:column;gap:28px">'+stars+'<div style="flex:1;min-height:0;display:flex;gap:28px">'+jobs+menu+'</div></div>'+wheel+'</div>'
    body=topbar(h1('Chores and rewards',68)+'<span style="{{ hintStyle }}">{{ hint }}</span>',pill('Monthly jobs · 3 of 8 done',bg='@c@',fs=22)+linkpill('Sunday reset','V2Reset.dc.html',fs=23))+main+dock('chores')
    js='''class Component extends DCLogic {
state = { done: {}, spent: 0, rot: 0, result: -1, spinning: false, got: '', read: false };
renderVals() {
const s = this.state;
const set = (p) => this.setState({ ...s, ...p });
@SAY@const COL = { c: '@c@', h: '@h@', p: '@p@', k: '@k@' };
const R = @RW@;
const J = [['j1', 'Feed the dogs', 'Philip', 'p'], ['j2', 'Set the table', 'Philip', 'p'], ['j3', 'Shoes away', 'Winston', 'k']];
const earned = 'chpkpkhcpkpkchpkpk'.split('').concat(J.filter((j) => s.done[j[0]]).map((j) => j[3]));
const bank = Math.max(0, earned.length - s.spent);
const out = { readStyle: readStyle, readToggle: () => set({ read: !s.read }) };
out.stars = Array.from({ length: 20 }, (_, i) => ({ fill: 'width:76px;height:76px;' + '@STAR@' + 'background:' + (i < bank ? COL[earned[i % earned.length]] : '#fff') }));
out.count = String(bank);
out.headline = bank + (bank === 1 ? ' star' : ' stars') + ' in the bank. Spend some, or save up.';
out.gotLine = s.got ? 'You got: ' + s.got + '. It goes on Friday family fun.' : 'Stars you do not spend stay in the bank for next week.';
out.hint = s.read ? 'Read to me is on · tap anything to hear it' : 'Weekly jobs reset on Monday';
out.hintStyle = 'display:inline-flex;align-items:center;border:2px solid #1d1d27;border-radius:999px;padding:6px 16px;font-size:22px;font-weight:800;white-space:nowrap;' + (s.read ? 'background:#1d1d27;color:#fff' : 'background:@f@;color:#1d1d27');
out.jobs = J.map((j) => { const on = !!s.done[j[0]]; return { title: j[1], who: j[2], mark: on ? '✓' : '',
box: 'width:64px;height:64px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:4px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:32px;font-weight:800;color:#fff;background:' + (on ? '@INK@' : COL[j[3]]),
text: 'font-family:Fredoka,sans-serif;font-size:36px;font-weight:700;line-height:1.1;' + (on ? 'text-decoration:line-through;color:@MUTE@' : ''),
toggle: () => { if (s.read) { say(j[1] + '. For ' + j[2]); } else { set({ done: { ...s.done, [j[0]]: !on } }); } } }; });
R.forEach((r, i) => {
const can = bank >= r[1];
out['st_' + i] = can ? 'Tap to get it' : (r[1] - bank) + ' more stars';
out['pick_' + i] = () => { if (s.read) { say(r[0] + '. ' + r[1] + ' stars. ' + (can ? 'You have enough.' : 'You need ' + (r[1] - bank) + ' more.')); } else if (can && !s.spinning) { set({ spent: s.spent + r[1], got: r[0], result: -1 }); } };
out['rw_' + i] = 'display:flex;flex-direction:column;justify-content:center;gap:6px;text-align:left;padding:0 22px;border-radius:24px;border:3px solid @INK@;min-height:0;color:@INK@;' + (can ? 'background:@f@' : 'background:@BG@');
});
const canSpin = bank >= 20 && !s.spinning;
out.wheel = '@WHEEL@' + 'transform:rotate(' + s.rot + 'deg)';
out.spin = () => {
if (s.read) { say('Surprise spin. It costs 20 stars.'); return; }
if (!canSpin) return;
const i = Math.floor(Math.random() * 8);
const rot = Math.ceil(s.rot / 360) * 360 + 1800 + (360 - (i * 45 + 22.5));
const next = { ...s, spent: s.spent + 20, rot: rot, spinning: true, result: -1, got: '' };
this.setState(next);
setTimeout(() => this.setState({ ...next, spinning: false, result: i, got: R[i][0] }), 4200);
};
out.spinStyle = 'height:96px;padding:0 64px;border-radius:999px;border:4px solid @INK@;font-family:Fredoka,sans-serif;font-size:40px;font-weight:700;' + (canSpin ? 'background:@f@;color:@INK@;box-shadow:6px 6px 0 @INK@' : 'background:#fff;color:@MUTE@');
out.spinLabel = s.spinning ? 'Spinning...' : (bank >= 20 ? 'Spin for 20 stars' : (20 - bank) + ' more stars to spin');
out.wheelMsg = s.spinning ? 'Here we go...' : (s.result >= 0 ? R[s.result][0] + '!' : 'Feeling lucky?');
return out;
}
}'''.replace('@STAR@',STAR).replace('@WHEEL@',WHEEL).replace('@SAY@',SAY).replace('@RW@',repr([[n,p] for n,p in RW]))
    page('V2Rewards.dc.html','Chores and rewards',body,js)

def admin():
    tabs=''.join('<span style="height:48px;display:inline-flex;align-items:center;padding:0 20px;border-radius:999px;border:2px solid @INK@;font-size:18px;font-weight:800;'+('background:@INK@;color:#fff' if t=='Rewards' else 'background:#fff')+'">'+t+'</span>' for t in ['People','Chores','Rewards','Themes','Integrations','Devices'])
    SB2='width:44px;height:44px;border-radius:50%;border:2px solid @INK@;background:#fff;font-size:24px;font-weight:800;line-height:1'
    rows=('<sc-for list="{{ rows }}" as="r" hint-placeholder-count="8"><div style="display:flex;align-items:center;gap:14px;height:58px;flex-shrink:0"><span style="flex:1;height:54px;box-sizing:border-box;display:flex;align-items:center;border:2px solid @INK@;border-radius:14px;padding:0 16px;font-size:21px;font-weight:800;background:#fff">{{ r.name }}</span>'
      '<button aria-label="Fewer stars" onClick="{{ r.minus }}" style="'+SB2+'">−</button><span style="width:92px;display:flex;align-items:center;justify-content:center;gap:6px;@FD@font-size:28px;font-weight:700">'+mini(22)+'{{ r.stars }}</span><button aria-label="More stars" onClick="{{ r.plus }}" style="'+SB2+'">+</button>'
      '<button onClick="{{ r.tog }}" style="{{ r.togStyle }}">{{ r.togLabel }}</button></div></sc-for>')
    left=('<div style="flex:1;min-width:0;@BLK@background:#fff;display:flex;flex-direction:column;gap:8px;min-height:0"><div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:6px"><span style="@LABEL@">Reward shop</span><span style="font-size:17px;font-weight:700;color:@MUTE@">Name · star price · on the surprise wheel</span></div>'+rows+
      '<button style="margin-top:auto;height:56px;border-radius:16px;border:3px dashed @INK@;background:none;font-size:20px;font-weight:800">+ Add a reward</button></div>')
    def setrow(t,sub,ctl): return '<div style="display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:60px"><span style="display:flex;flex-direction:column"><span style="font-size:20px;font-weight:800">'+t+'</span><span style="font-size:16px;font-weight:700;color:@MUTE@">'+sub+'</span></span>'+ctl+'</div>'
    def val(v): return '<span style="display:inline-flex;align-items:center;gap:6px;height:44px;border:2px solid @INK@;border-radius:999px;padding:0 16px;font-size:19px;font-weight:800;background:#fff;white-space:nowrap">'+v+'</span>'
    right=('<div style="width:470px;flex-shrink:0;display:flex;flex-direction:column;gap:24px;min-height:0"><div style="@BLK@padding:24px;background:@f@;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@">Star rules</div>'
      +setrow('A weekly job earns','Yellow jobs',val(mini(18)+'1'))+setrow('A monthly job earns','Blue jobs',val(mini(18)+'3'))+setrow('A surprise spin costs','Wheel',val(mini(18)+'20'))
      +setrow('Unspent stars','At Monday reset',val('Stay in the bank'))+setrow('Who spends them','',val('The family, together'))+'</div>'
      '<div style="@BLK@padding:24px;background:#fff;flex:1;min-height:0;display:flex;flex-direction:column;gap:8px"><div style="@LABEL@">What this means</div><div style="font-size:19px;font-weight:700;line-height:1.35">{{ summary }}</div></div></div>')
    body=('<div style="display:flex;align-items:center;justify-content:space-between;height:64px;flex-shrink:0">'+h1('Admin',48)+'<div style="display:flex;gap:8px">'+tabs+'</div></div><div style="flex:1;min-height:0;display:flex;gap:24px">'+left+right+'</div>')
    js='''class Component extends DCLogic {
state = { stars: @P@, wheel: [true, true, true, true, true, true, true, true] };
renderVals() {
const s = this.state;
const N = @N@;
const upd = (i, d) => this.setState({ wheel: s.wheel, stars: s.stars.map((v, k) => (k === i ? Math.max(5, Math.min(100, v + d)) : v)) });
const cheap = Math.min.apply(null, s.stars);
const dear = Math.max.apply(null, s.stars);
return {
rows: N.map((n, i) => ({ name: n, stars: String(s.stars[i]), minus: () => upd(i, -5), plus: () => upd(i, 5),
tog: () => this.setState({ stars: s.stars, wheel: s.wheel.map((v, k) => (k === i ? !v : v)) }),
togLabel: s.wheel[i] ? 'On wheel' : 'Off wheel',
togStyle: 'width:124px;height:44px;border-radius:999px;border:2px solid @INK@;font-size:17px;font-weight:800;' + (s.wheel[i] ? 'background:@INK@;color:#fff' : 'background:#fff;color:@MUTE@') })),
summary: 'With about 22 weekly jobs between the four of you, the family earns roughly 22 stars a week. The cheapest reward (' + cheap + ' stars) is reachable by midweek. The biggest (' + dear + ' stars) takes about ' + Math.ceil(dear / 22) + (Math.ceil(dear / 22) === 1 ? ' week' : ' weeks') + ' of saving. ' + s.wheel.filter(Boolean).length + ' of 8 rewards are on the wheel.'
};
}
}'''.replace('@P@',repr([p for n,p in RW])).replace('@N@',repr([n for n,p in RW]))
    page('V2AdminRewards.dc.html','Admin: rewards',body,js)
    p=OUT+'V2AdminRewards.dc.html'; h=open(p).read()
    for a,b in [('width:2560px;height:1440px','width:1440px;height:900px'),('"width":2560,"height":1440','"width":1440,"height":900'),('padding:44px','padding:36px 40px'),('gap:28px">','gap:24px">')]:
        assert h.count(a)>=1,a; h=h.replace(a,b,1)
    open(p,'w').write(h)
today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); reset(); admin()
READ=True
kid(); rewards()
