"""Shared pieces for the V3 boards (COL-78). Plain HTML, no canvas runtime. Same Blocks style as the V2 boards."""
FONTS='<link href="https://fonts.googleapis.com/css2?family=Fredoka:wght@500;600;700&family=Nunito:wght@600;700;800&display=swap" rel="stylesheet">'
PEOPLE={'Colton':'#9ec9ff','Haley':'#ffb3d4','Philip':'#9be7b8','Winston':'#cbb8ff'}
CSS='''*{box-sizing:border-box}body{margin:0;background:#f2f0fa;color:#1d1d27;font-family:Nunito,system-ui,sans-serif}
.page{width:2560px;height:1440px;padding:44px;display:flex;flex-direction:column;gap:28px}
.hd{height:92px;display:flex;align-items:center;justify-content:space-between;gap:24px;flex-shrink:0}
.hd .l,.hd .r{display:flex;align-items:center;gap:18px}
h1{margin:0;font-family:Fredoka,sans-serif;font-size:60px;line-height:1}
.btn,.pill{display:inline-flex;align-items:center;border:2px solid #1d1d27;border-radius:999px;background:#fff;font-weight:800;white-space:nowrap}
.btn{height:60px;padding:0 26px;font-size:22px}.btn.y{background:#ffe37a}.btn.dk{background:#1d1d27;color:#fff}
.pill{border-width:2px;padding:6px 16px;font-size:20px}.pill.dk{background:#1d1d27;color:#fff}.pill.y{background:#ffe37a}.pill.g{background:#9be7b8}.pill.c{background:#ff8a70}
.crumb{font-size:20px;font-weight:700;color:#4a4a5a}
.av{width:52px;height:52px;border-radius:50%;border:2px solid #1d1d27;display:inline-flex;align-items:center;justify-content:center;font-family:Fredoka;font-size:24px;font-weight:700;flex-shrink:0}
.av.s{width:40px;height:40px;font-size:18px}
.grid{flex:1;min-height:0;display:grid;grid-template-columns:repeat(6,1fr);grid-template-rows:repeat(3,1fr);gap:28px}
.t{position:relative;border:2px solid #1d1d27;border-radius:32px;box-shadow:5px 5px 0 #1d1d27;background:#fff;padding:26px 28px;display:flex;flex-direction:column;gap:14px;min-height:0}
.t h2{margin:0;font-size:18px;font-weight:800;text-transform:uppercase;letter-spacing:1.2px;display:flex;justify-content:space-between;flex-shrink:0}
.c1{grid-column:span 1}.c2{grid-column:span 2}.c3{grid-column:span 3}.c4{grid-column:span 4}.c6{grid-column:span 6}.r2{grid-row:span 2}.r3{grid-row:span 3}
.big{font-family:Fredoka;font-size:150px;line-height:1;font-weight:700}.big small{font-size:44px;font-weight:600}
.m{font-size:24px;font-weight:700}.q{font-size:20px;font-weight:700;color:#4a4a5a}
.push{margin-top:auto}.cta{align-self:flex-start;height:72px;font-size:26px}.btn.sm{height:44px;font-size:18px}
.bar{display:flex;gap:6px;height:80px;flex-shrink:0}.seg{flex:1;border:2px solid #1d1d27;border-radius:10px;background:#fff}.seg.on{background:var(--p)}
.line{position:relative;height:56px;border:2px solid #1d1d27;border-radius:999px;background:#fff;overflow:hidden;flex-shrink:0}.line b{position:absolute;left:0;top:0;bottom:0;background:var(--p)}
.cap{position:absolute;top:-8px;bottom:-8px;width:0;border-left:5px dashed #ff8a70}
.cols{display:flex;align-items:flex-end;gap:12px;flex:1;min-height:0;padding-top:8px;position:relative}
.col{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;gap:8px;height:100%}
.col b{width:100%;background:var(--p);border:2px solid #1d1d27;border-radius:10px;display:block;min-height:4px}.col b.no{background:#fff;border-style:dashed}.col b.bad{background:#ff8a70}
.col span{font-weight:800;font-size:18px}
.capl{position:absolute;left:0;right:0;border-top:4px dashed #ff8a70}
.row{display:flex;align-items:center;gap:16px;font-size:24px;padding:9px 0;border-bottom:2px solid #e6e3f2}.row:last-child{border:0}.row div{flex:1}.row small{display:block;font-size:18px;color:#4a4a5a}.row em{font-style:normal;font-weight:800;font-size:20px}
.kv{display:grid;grid-template-columns:auto 1fr;gap:10px 22px;font-size:24px}.kv b{color:#4a4a5a;font-weight:800}
.x{border:2px dashed #4a4a5a;box-shadow:none;background:transparent;align-items:center;justify-content:center;text-align:center}
.n{position:absolute;top:-14px;left:-14px;width:44px;height:44px;border-radius:50%;background:#ff8a70;border:2px solid #1d1d27;font:700 22px Fredoka;display:flex;align-items:center;justify-content:center;z-index:2}
.dots{display:flex;gap:14px}.dot{width:64px;height:64px;border-radius:50%;border:2px solid #1d1d27;background:#fff}.dot.on{background:var(--p)}
.step{display:flex;align-items:center;gap:16px;font-size:26px;font-weight:700;padding:10px 0;border-bottom:2px solid #e6e3f2}.step:last-child{border:0}.step i{width:34px;height:34px;border-radius:10px;border:2px solid #1d1d27;background:#fff;flex-shrink:0}.step i.on{background:var(--p)}.step em{margin-left:auto;font-style:normal;font-size:20px;color:#4a4a5a}
@media (max-width:700px){.t,.page>*{min-width:0;max-width:100%}.pill,.btn{white-space:normal}.page{width:390px;height:auto;padding:16px;gap:16px}.hd{height:auto;flex-direction:column;align-items:flex-start;gap:10px}h1{font-size:32px}.hd .r{flex-wrap:wrap;gap:8px}.btn{height:44px;font-size:16px;padding:0 16px}
.grid{display:flex;flex-direction:column;gap:20px}.t{padding:18px;min-height:150px}.big{font-size:80px}.bar{height:52px;gap:3px}.cols{min-height:170px}.n{display:none}.row,.step{font-size:18px}.kv{font-size:18px}.dot{width:44px;height:44px}.cols{gap:4px}.col{min-width:0}.col span{font-size:12px}.big small{font-size:26px}.hd .r .pill,.hd .r .btn{flex-shrink:1}.capl{display:none}.x{min-height:90px}.t,.btn,.av,.seg,.line,.col b,.dot,.step i,.in,.opt,.sent,.mini,.panel,.n{border-width:1.5px}.t,.panel{box-shadow:2px 2px 0 #1d1d27}.pill{border-width:1px}.opt.sel{box-shadow:none}.lh,.ln.h{border-bottom-width:1.5px}.stp i{border-top-width:1.5px}}'''

PHONE='@media (max-width:700px){body{font-size:16px}h1{font-size:28px!important}.crumb{font-size:14px!important}.btn{height:38px!important;font-size:14px!important;padding:0 14px!important;border-width:1.5px!important}.btn.cta{height:42px!important;font-size:15px!important;padding:0 18px!important}.btn.sm{height:34px!important;font-size:13px!important}.pill{font-size:13px!important;padding:3px 10px!important}.t h2{font-size:12px!important;letter-spacing:1px!important}.big{font-size:64px!important}.big small{font-size:20px!important}.m,.sent,.row,.step,.kv,.row b,.ln,.ln b,.opt,.in{font-size:16px!important}.q,.row small,.ln small,.row em,.step em,.lab,.col span,.stp .pill,.hd .r span:not(.pill):not(.av){font-size:13px!important}.col span{font-size:11px!important}.ti,.gt .ti{font-size:20px!important}.lh{font-size:20px!important}.lh span{font-size:14px!important}.in{height:44px!important}.opt{padding:5px 12px!important}.rng .opt{font-size:14px!important}.t.x b,.t b[style*="font-size:2"]{font-size:16px!important}.t .m[style]{font-size:16px!important}.av{width:40px!important;height:40px!important;font-size:18px!important}.av.s{width:30px!important;height:30px!important;font-size:14px!important}.dot{width:36px!important;height:36px!important}.mini{height:24px!important}.ln.h{display:none!important}.panel h3{font-size:24px!important}}'
def av(name,small=False):
    return '<span class="av%s" style="background:%s">%s</span>'%(' s' if small else '',PEOPLE[name],name[0])
def page(title,header,body,extra_css=''):
    return '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title>%s<style>%s%s%s</style></head><body><div class="page">%s%s</div></body></html>'%(title,FONTS,CSS,extra_css,PHONE,header,body)
def tile(num,cls,h,inner,right=''):
    return '<div class="t %s"><span class="n">%d</span><h2>%s<span>%s</span></h2>%s</div>'%(cls,num,h,right,inner)
def rows(items,who):
    return ''.join('<div class="row">%s<div><b>%s</b><small>%s</small></div><em>%s</em></div>'%(av(who,True),a,b,c) for a,b,c in items)
FORM_CSS='''.lab{font-size:20px;font-weight:800;color:#4a4a5a;text-transform:uppercase;letter-spacing:1px}
.in{border:2px solid #1d1d27;border-radius:18px;background:#fff;height:64px;padding:0 20px;font-size:26px;font-weight:700;display:flex;align-items:center}
.pills{display:flex;gap:10px;flex-wrap:wrap}.opt{border:2px solid #1d1d27;border-radius:999px;padding:8px 20px;font-size:24px;font-weight:800;background:#fff}.opt.sel{background:#ffe37a;box-shadow:2px 2px 0 #1d1d27}
.fld{display:flex;flex-direction:column;gap:8px}.sent{border:2px dashed #1d1d27;border-radius:20px;padding:14px 18px;font-size:24px;font-weight:700;background:#fffbe6}
.stp{display:flex;gap:12px;align-items:center}.stp .pill{font-size:20px}.stp .pill.done{background:#9be7b8}.stp .pill.now{background:#1d1d27;color:#fff}.stp i{width:26px;border-top:2px solid #1d1d27}
.fr{display:flex;gap:20px}.fr>.fld{flex:1}
@media (max-width:700px){.in{height:52px;font-size:20px}.opt{font-size:18px;padding:6px 14px}.sent{font-size:18px}.fr{flex-direction:column}.stp{flex-wrap:wrap}.stp .pill,.opt{white-space:normal}.hd .r{max-width:100%}.hd>div{max-width:100%}.stp i{display:none}}'''
