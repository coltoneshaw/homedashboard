"""New goal, steps 2 and 3 plus the extra steps (COL-78, G7). Run: python3 gen_v3_newgoal.py
Writes ../boards/V3NewGoal-steps.html and V3NewGoal-heading.html"""
from gen_v3_common import *
def stepper(now):
    names=['1 Kind','2 What and how much','3 Who and who sees it','4 Check']
    o=[]
    for i,n in enumerate(names):
        o.append('<span class="pill %s">%s%s</span>'%('done' if i<now else ('now' if i==now else ''),'&#10003; ' if i<now else '',n))
    return '<div class="stp">%s</div>'%'<i></i>'.join(o)
def hd(title,now):
    return '<div class="hd"><div class="l"><a class="btn">&larr; Back</a><div><h1>%s</h1><div class="crumb">Making a goal needs a parent</div></div></div><div class="r">%s<a class="btn">Cancel</a></div></div>'%(title,stepper(now))
def pills(opts,sel): return '<div class="pills">%s</div>'%''.join('<span class="opt%s">%s</span>'%(' sel' if o==sel else '',o) for o in opts)
def fld(l,inner): return '<div class="fld"><span class="lab">%s</span>%s</div>'%(l,inner)
def inp(t): return '<div class="in">%s</div>'%t
# Steps board
s2=tile(1,'c3 r3','Step 2 of 4 &middot; What and how much',
 fld('Name',inp('Read 20 books'))
 +'<div class="fr">'+fld('How many',inp('20'))+fld('Of what',inp('books'))+'</div>'
 +fld('Every',pills(['Day','Week','Month','Year','By a date'],'Year'))
 +fld('Counted by',pills(['Tap when one is done','Minutes by hand','A parent logs it'],'Tap when one is done'))
 +fld('Starts',inp('Jan 1, 2027'))
 +'<div class="sent push">Read 20 books in a year, counted when you tap.</div>','')
s3=tile(2,'c3 r2','Step 3 of 4 &middot; Who and who sees it',
 fld('Whose',pills(['Philip','Haley','Colton','Winston','The whole family'],'Philip')+'<span class="q">Pick more than one and each gets their own number.</span>')
 +fld('Keep pace by',pills(['Week','Month','Quarter',"Don't pace it"],'Month')+'<span class="q">20 a year, kept pace by the month: 1 comes due each month.</span>')
 +fld('Who sees it',pills(['Same as the page it is on','Everyone','Parents only','Some of the kids'],'Everyone'))
 +'<span class="q">Everyone who sees this goal sees its amounts.</span>','')
s4=tile(3,'c3','Step 4 of 4 &middot; Check',
 '<div class="m">Philip: read 20 books in 2027, paced by the month, everyone sees it.</div><div style="display:flex;gap:16px;align-items:center"><span class="pill">&#9745; Show on the main Goals page</span><a class="btn y push" style="margin-left:auto;height:72px;font-size:26px">Make the goal</a></div>','')
open('../boards/V3NewGoal-steps.html','w').write(page('New goal',hd('New goal',1),'<div class="grid">%s%s%s</div>'%(s2,s3,s4),FORM_CSS))
# Heading board
h1=tile(1,'c3 r3','A heading with one goal for each',
 fld('Heading',inp('Summer reading'))
 +fld('One goal for each',pills(['Philip','Haley','Colton','Winston'],'Philip')+'<span class="q">Or type the rows yourself, one a line.</span>')
 +'<div class="fr">'+fld('How many',inp('20'))+fld('Of what',inp('books'))+'</div>'
 +fld('Every',pills(['Day','Week','Month','Year','By a date'],'Year'))
 +fld('Who sees it',pills(['Same as the page it is on','Everyone','Parents only'],'Everyone')),'')
h2=tile(2,'c3 r3','What one save makes',
 '<div class="m">A heading, <b>Summer reading</b>, and a goal in it for each person:</div>'+''.join('<div class="row">%s<div><b>Read 20 books</b><small>%s, a year, by the month</small></div><em>0 of 20</em></div>'%(av(p,True),p) for p in ['Philip']) +'<div class="row"><span class="q">Pick more people on the left and each gets a row here.</span></div><a class="btn y push" style="align-self:flex-start;height:72px;font-size:26px">Make the heading and its goals</a>','')
open('../boards/V3NewGoal-heading.html','w').write(page('New goal, heading',hd('A heading with one goal for each',1),'<div class="grid">%s%s</div>'%(h1,h2),FORM_CSS))
