D='./'
s6=open(D+'gen6.py').read()
assert s6.rstrip().endswith('goals()')
exec(s6.rstrip()[:-len('goals()')])
NAV[2]=('chores','Chores','V2Rewards.dc.html')
RW=[('Movie night','Kids pick the film'),('Pancake breakfast','Saturday morning'),('Trip to the park','You choose which park'),('Pick dinner','One night next week'),
    ('Stay up late','30 extra minutes'),('Ice cream run','After dinner on Friday'),('Game night','You choose the game'),('Pillow fort','Living room, all evening')]
SEG=['#ffe37a','#9ec9ff','#ffb3d4','#9be7b8','#cbb8ff','#ff8a70','#c9f2d8','#ffffff']
STAR='clip-path:polygon(50% 0%,61% 35%,98% 35%,68% 57%,79% 91%,50% 70%,21% 91%,32% 57%,2% 35%,39% 35%);'
def rewards():
    stars=('<div style="@BLK@background:#fff;height:440px;flex-shrink:0;display:flex;flex-direction:column;gap:12px"><div style="@LABEL@font-size:21px;">This week\'s stars · every job adds one</div>'
      '<div style="@FD@font-size:52px;font-weight:700;line-height:1.05">{{ headline }}</div>'
      '<div style="display:flex;align-items:center;gap:28px"><div style="width:1068px;flex-shrink:0;display:flex;flex-wrap:wrap;gap:12px"><sc-for list="{{ stars }}" as="s" hint-placeholder-count="20"><span style="width:96px;height:96px;flex-shrink:0;display:flex;align-items:center;justify-content:center;background:@INK@;'+STAR+'"><span style="{{ s.fill }}"></span></span></sc-for></div>'
      '<div style="flex:1;height:204px;box-sizing:border-box;border:3px solid @INK@;border-radius:26px;background:@f@;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:2px"><span style="@FD@font-size:84px;font-weight:700;line-height:1">{{ count }}</span><span style="font-size:24px;font-weight:800">of 20 stars</span></div></div>'
      '<div style="margin-top:auto;display:flex;align-items:center;gap:28px"><span style="font-size:22px;font-weight:800">Who earned them</span>'
      +''.join('<span style="display:flex;align-items:center;gap:10px;font-size:24px;font-weight:800">'+av(l,'@'+k+'@',48,22)+'{{ n_'+k+' }}</span>' for k,l,n,c,h in PEOPLE)+'</div></div>')
    jobs=('<div style="@BLK@background:@f@;width:560px;flex-shrink:0;display:flex;flex-direction:column;gap:14px;min-height:0"><div style="@LABEL@font-size:21px;">Jobs left today</div>'
      '<sc-for list="{{ jobs }}" as="j" hint-placeholder-count="3"><button onClick="{{ j.toggle }}" style="display:flex;align-items:center;gap:18px;height:112px;flex-shrink:0;background:#fff;border:3px solid @INK@;border-radius:26px;padding:0 20px;text-align:left"><span style="{{ j.box }}">{{ j.mark }}</span><span style="display:flex;flex-direction:column"><span style="{{ j.text }}">{{ j.title }}</span><span style="font-size:21px;font-weight:700;color:@MUTE@">{{ j.who }}</span></span></button></sc-for>'
      '<div style="margin-top:auto;font-size:24px;font-weight:800;line-height:1.25">Tick a job and watch a star light up in your colour.</div></div>')
    tiles=''.join('<button onClick="{{ pick_'+str(i)+' }}" style="{{ rw_'+str(i)+' }}"><span style="@FD@font-size:32px;font-weight:700;line-height:1.1">'+n+'</span><span style="font-size:21px;font-weight:700">'+s+'</span></button>' for i,(n,s) in enumerate(RW))
    menu=('<div style="@BLK@background:#fff;flex:1;min-width:0;display:flex;flex-direction:column;gap:14px;min-height:0"><div style="display:flex;align-items:center;justify-content:space-between"><span style="@LABEL@font-size:21px;">Reward menu · pick one, or spin for a surprise</span><span style="font-size:20px;font-weight:700;color:@MUTE@">Parents edit this list in Admin</span></div>'
      '<div style="flex:1;min-height:0;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(4,minmax(0,1fr));gap:14px">'+tiles+'</div></div>')
    grad='conic-gradient('+','.join('%s %ddeg %ddeg'%(c,i*45,(i+1)*45) for i,c in enumerate(SEG))+')'
    labels=''.join('<span style="position:absolute;left:50%;top:50%;width:0;height:0;transform:rotate('+str(i*45+22.5)+'deg)"><span style="position:absolute;left:-85px;top:-285px;width:170px;text-align:center;@FD@font-size:26px;font-weight:700;line-height:1.1">'+n+'</span></span>' for i,(n,s) in enumerate(RW))
    WHEEL='width:660px;height:660px;box-sizing:border-box;border-radius:50%;border:6px solid @INK@;position:relative;background:'+grad+';transition:transform 4s cubic-bezier(0.15,0.7,0.1,1);'
    wheel=('<div style="@BLK@background:@BG@;width:944px;flex-shrink:0;display:flex;flex-direction:column;align-items:center;gap:16px;min-height:0"><div style="align-self:flex-start;@LABEL@font-size:21px;">Spin for this week\'s reward</div>'
      '<div style="@FD@font-size:46px;font-weight:700;line-height:1.1;text-align:center;height:52px">{{ wheelMsg }}</div>'
      '<div style="position:relative;width:660px;height:700px;flex-shrink:0;padding-top:40px;box-sizing:border-box"><div style="{{ wheel }}">'+labels+'<span style="position:absolute;left:50%;top:50%;width:96px;height:96px;margin:-48px 0 0 -48px;border-radius:50%;background:@INK@"></span></div>'
      '<span style="position:absolute;left:50%;top:0;margin-left:-34px;width:0;height:0;border-left:34px solid transparent;border-right:34px solid transparent;border-top:64px solid @INK@"></span></div>'
      '<button onClick="{{ spin }}" style="{{ spinStyle }}">{{ spinLabel }}</button>'
      '<div style="font-size:24px;font-weight:800;text-align:center">{{ resultSub }}</div></div>')
    main='<div style="flex:1;min-height:0;display:flex;gap:28px"><div style="flex:1;min-width:0;display:flex;flex-direction:column;gap:28px">'+stars+'<div style="flex:1;min-height:0;display:flex;gap:28px">'+jobs+menu+'</div></div>'+wheel+'</div>'
    body=topbar(h1('Chores and rewards',68)+pill('Weekly jobs reset on Monday',bg='@f@',fs=22),pill('Monthly jobs · 3 of 8 done',bg='@c@',fs=22)+linkpill('Sunday reset','V2Reset.dc.html',fs=23))+main+dock('chores')
    js='''class Component extends DCLogic {
state = { done: {}, rot: 0, result: -1, spinning: false, pick: -1 };
renderVals() {
const s = this.state;
const set = (p) => this.setState({ ...s, ...p });
const COL = { c: '@c@', h: '@h@', p: '@p@', k: '@k@' };
const NAMES = ['Movie night', 'Pancake breakfast', 'Trip to the park', 'Pick dinner', 'Stay up late', 'Ice cream run', 'Game night', 'Pillow fort'];
const J = [['j1', 'Feed the dogs', 'Philip', 'p'], ['j2', 'Set the table', 'Philip', 'p'], ['j3', 'Shoes away', 'Winston', 'k']];
const earned = 'chpkpkhcpkpkchpkpk'.split('').concat(J.filter((j) => s.done[j[0]]).map((j) => j[3])).slice(0, 20);
const n = earned.length;
const open = n >= 20;
const out = {};
out.stars = Array.from({ length: 20 }, (_, i) => ({ fill: 'width:76px;height:76px;' + '@STAR@' + 'background:' + (i < n ? COL[earned[i]] : '#fff') }));
out.count = String(n);
out.headline = open ? 'All 20 stars! Spin the wheel or pick a reward.' : (20 - n) + ' more ' + (20 - n === 1 ? 'star' : 'stars') + ' to spin the wheel';
['c', 'h', 'p', 'k'].forEach((k) => { out['n_' + k] = String(earned.filter((e) => e === k).length); });
out.jobs = J.map((j) => { const on = !!s.done[j[0]]; return { title: j[1], who: j[2], mark: on ? '✓' : '',
box: 'width:64px;height:64px;flex-shrink:0;border-radius:50%;box-sizing:border-box;border:4px solid @INK@;display:flex;align-items:center;justify-content:center;font-size:32px;font-weight:800;color:#fff;background:' + (on ? '@INK@' : COL[j[3]]),
text: 'font-family:Fredoka,sans-serif;font-size:36px;font-weight:700;line-height:1.1;' + (on ? 'text-decoration:line-through;color:@MUTE@' : ''),
toggle: () => set({ done: { ...s.done, [j[0]]: !on } }) }; });
const chosen = s.pick >= 0 ? s.pick : s.result;
NAMES.forEach((nm, i) => {
out['pick_' + i] = () => { if (open && !s.spinning) set({ pick: i, result: -1 }); };
out['rw_' + i] = 'display:flex;flex-direction:column;justify-content:center;gap:4px;text-align:left;padding:0 24px;border-radius:24px;border:3px solid @INK@;min-height:0;' + (chosen === i ? 'background:@INK@;color:#fff' : 'background:@BG@;color:@INK@') + (open ? '' : ';opacity:0.55');
});
out.wheel = '@WHEEL@' + 'transform:rotate(' + s.rot + 'deg)';
out.spin = () => {
if (!open || s.spinning) return;
const i = Math.floor(Math.random() * 8);
const rot = Math.ceil(s.rot / 360) * 360 + 1800 + (360 - (i * 45 + 22.5));
set({ rot: rot, spinning: true, result: -1, pick: -1 });
setTimeout(() => this.setState({ done: s.done, rot: rot, spinning: false, result: i, pick: -1 }), 4200);
};
out.spinStyle = 'height:96px;padding:0 64px;border-radius:999px;border:4px solid @INK@;font-family:Fredoka,sans-serif;font-size:40px;font-weight:700;' + (open && !s.spinning ? 'background:@f@;color:@INK@;box-shadow:6px 6px 0 @INK@' : 'background:#fff;color:@MUTE@');
out.spinLabel = s.spinning ? 'Spinning...' : (open ? (chosen >= 0 ? 'Spin again' : 'Spin!') : 'Locked');
out.wheelMsg = s.spinning ? 'Here we go...' : (chosen >= 0 ? NAMES[chosen] + '!' : (open ? 'Ready when you are' : 'Earn 20 stars to unlock'));
out.resultSub = chosen >= 0 && !s.spinning ? 'This week\\'s reward is set. It goes on Friday family fun.' : 'One spin a week. A parent can swap the result.';
return out;
}
}'''.replace('@STAR@',STAR).replace('@WHEEL@',WHEEL)
    page('V2Rewards.dc.html','Chores and rewards',body,js)
today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); kid(); reset(); rewards()
