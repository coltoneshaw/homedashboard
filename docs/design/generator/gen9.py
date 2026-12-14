import re
D='./'
s8=open(D+'gen8.py').read()
i=s8.index("today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); reset(); admin()")
exec(s8[:i])
PEOPLE=[('c','C','Colton','2','#'),('h','H','Haley','2','#'),('p','P','Philip','2','V2Kid.dc.html'),('k','W','Winston','2','#')]
PATCH['V2Kid.dc.html']+=[('height:40px;box-sizing:border-box;border:3px solid @INK@;border-radius:8px','height:96px;box-sizing:border-box;border:3px solid @INK@;border-radius:16px'),
 ('@FD@font-size:36px;font-weight:700">Read 20 books','@FD@font-size:52px;font-weight:700">Read 20 books'),('font-size:24px;font-weight:800">12 read · 8 to go','font-size:32px;font-weight:800">12 read · 8 to go'),
 ('@FD@font-size:36px;font-weight:700">5:00 · BJJ','@FD@font-size:52px;font-weight:700">5:00 · BJJ'),('font-size:24px;font-weight:700">6:00 · Dinner is chicken fajitas','font-size:32px;font-weight:700">6:00 · Dinner is chicken fajitas'),
 ('Family reward · movie night','Our family star bank'),('font-size:24px;font-weight:800">2 more jobs and we all get movie night','font-size:30px;font-weight:800">2 more stars for a surprise spin')]
RE={'V2Kid.dc.html':[(r'<div style="display:flex;gap:10px">(?:<span style="width:46px[^>]*></span>)+</div>',
   '<div style="display:flex;align-items:center;gap:16px"><span style="width:84px;height:84px;background:@INK@;'+STAR+'"></span><span style="@FD@font-size:84px;font-weight:700;line-height:1">18</span><span style="font-size:28px;font-weight:800">stars</span><a href="V2Rewards.dc.html" style="margin-left:auto;display:inline-flex;align-items:center;height:64px;border-radius:999px;background:@INK@;color:#fff;padding:0 28px;font-size:24px;font-weight:800">Reward shop</a></div>')]}
PATCH['V2Reset.dc.html']+=[('height:110px','height:132px'),('@FD@font-size:30px','@FD@font-size:36px'),('font-size:21px;font-weight:700;color:@MUTE@','font-size:24px;font-weight:700;color:@MUTE@'),
 ('height:24px;box-sizing:border-box;border:3px solid @INK@;border-radius:12px','height:44px;box-sizing:border-box;border:3px solid @INK@;border-radius:22px'),('width:110px;font-size:22px;font-weight:800','width:150px;font-size:30px;font-weight:800'),
 ('width:44px;text-align:right;font-size:20px;font-weight:800','width:70px;text-align:right;font-size:28px;font-weight:800'),('gap:14px;margin-top:8px','gap:34px;margin-top:24px'),
 ('@FD@font-size:76px','@FD@font-size:120px'),('font-size:26px;font-weight:800">jobs done','font-size:36px;font-weight:800">jobs done'),('Movie night earned','19 stars added to the bank'),
 ('Pick this week\'s reward','Star bank: 37 stars'),('>Movie night</span>','>19 new this week</span>'),('>Pancake breakfast</span>','>They carry over</span>'),('>Trip to the park</span>','>Spend them in Chores</span>'),
 ('font-size:22px;font-weight:700;line-height:1.3"><strong','font-size:28px;font-weight:700;line-height:1.3"><strong')]
PATCH['V2Year.dc.html']=[('font-size:22px;font-weight:600;line-height:1.35','font-size:30px;font-weight:600;line-height:1.35'),('@FD@font-size:29px','@FD@font-size:40px'),('font-size:19px;font-weight:700;line-height:1.3','font-size:26px;font-weight:700;line-height:1.3'),
 ('@FD@font-size:84px','@FD@font-size:124px'),('@FD@font-size:30px;font-weight:700">','@FD@font-size:44px;font-weight:700">'),('font-size:18px;font-weight:700;line-height:1.3;color:@MUTE@','font-size:26px;font-weight:700;line-height:1.3;color:@MUTE@'),
 ('height:44px;box-sizing:border-box;background:#fff;border:2px solid @INK@;border-radius:999px;padding:0 14px 0 8px;font-size:18px','height:64px;box-sizing:border-box;background:#fff;border:3px solid @INK@;border-radius:999px;padding:0 22px 0 14px;font-size:26px'),
 ('gap:10px;height:62px','gap:10px;height:88px'),('font-size:20px;font-weight:800;line-height:1.15','font-size:27px;font-weight:800;line-height:1.15'),('font-size:16px;font-weight:700;color:@MUTE@">','font-size:21px;font-weight:700;color:@MUTE@">'),
 ('font-size:16px;font-weight:800;white-space:nowrap','font-size:22px;font-weight:800;white-space:nowrap'),('gap:10px;height:40px','gap:10px;height:68px'),('font-size:18px;font-weight:700;white-space:nowrap;overflow:hidden','font-size:25px;font-weight:700;white-space:nowrap;overflow:hidden'),
 ('font-weight:800;width:128px','font-weight:800;width:240px'),('font-size:17px;font-weight:800;color:@MUTE@','font-size:23px;font-weight:800;color:@MUTE@')]
PATCH['V2NewGoal.dc.html']+=[('@FD@font-size:34px;font-weight:700;line-height:1.1;margin-top:6px','@FD@font-size:50px;font-weight:700;line-height:1.1;margin-top:14px'),('font-size:22px;font-weight:700;line-height:1.25','font-size:30px;font-weight:700;line-height:1.25'),
 ('font-size:18px;font-weight:700;color:@MUTE@;line-height:1.3;margin-top:auto','font-size:24px;font-weight:700;color:@MUTE@;line-height:1.3;margin-top:auto'),('gap:7px;height:64px','gap:7px;height:64px;zoom:1.9'),
 ('font-size:23px;font-weight:700','font-size:30px;font-weight:700'),('@FD@font-size:42px','@FD@font-size:58px'),('font-size:19px;font-weight:800">{{s}}','font-size:25px;font-weight:800">{{s}}'),('padding:4px 12px;font-size:16px;font-weight:800','padding:5px 16px;font-size:21px;font-weight:800')]
_p9=page
def page(fname,title,body,script=NOSCRIPT):
    for a,b in RE.get(fname,[]):
        body,n=re.subn(a,b,body); assert n==1,(fname,n)
    _p9(fname,title,body,script)
today(); today('V2Themes.dc.html','Theme overlay'); goals(); year(); goalplan(); newgoal(); reset(); admin()
READ=True
kid(); rewards()
