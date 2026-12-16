# How we use the dashboard

Draft 2, 2026-12-14. This is the usage model the screens are designed around. The designs live at https://claude.ai/artifact/SxarPwm3kwjKsPArxunsjr (page "27-inch wall"). Requirement IDs refer to `requirements.md`.

## 1. Three ways of using it

| Mode | Where | How long | What it must answer |
|---|---|---|---|
| **Glance** | Across the room, no touch | 2 seconds | What time is it, what's next, what's for dinner, are we on track for the reward |
| **Walk up** | At the wall, touch or voice | 5 to 30 seconds | What do I need to do, tick it off, add something, play music |
| **Plan** | Phone, laptop, or the wall with a parent PIN | 5 to 20 minutes | Assign tasks, plan meals, set goals, approve money and movies |

The Today screen is built for the glance. Everything else is one tap away in the dock.

## 2. Rhythm of a day and a week

| When | Who | What happens at the wall |
|---|---|---|
| Morning rush | Everyone | Glance at the timeline and weather. Kids tap their face and tick morning chores. |
| After school | Kids | Tap face, see what's left, tick chores, check dinner. |
| Evening | Everyone | Dinner, music, tomorrow's timeline, bedtime scene. |
| Night | Nobody | Dims, then photos, then off. |
| **Sunday reset** | Everyone, 15 to 20 minutes | 1. How did last week go. 2. Check in on each goal. 3. Set up next week: meals, travel mode, chore teams, the reward. |
| First of the month | Parents | Monthly chores reset, budget month rolls over, monthly reward. |

The Sunday reset is what keeps goals alive. Without a set time to look at them, goals on a wall become wallpaper.

## 3. Screen map

A dock runs along the bottom of every screen, because the bottom of a wall-mounted screen is the part a 5- and 7-year-old can reach.

| Dock item | What's there |
|---|---|
| Today | Timeline of everyone's day, tonight's dinner and what to get ahead on, the week with each night's dinner, and quick tasks plus one goal for each person |
| Calendar | Week and month, travel |
| Chores | Jobs left today, the family star bank, the reward shop, the surprise spin |
| Meals | Week plan, recipes, groceries by store, freezer |
| Goals | All goals, new goal, Sunday reset |
| House | Lights, scenes, speakers, cameras |
| Movies | New releases, search and request, approval queue |
| Money | Budget and approvals, for the parents until they show a part of it to someone |
| Talk to me | Voice, always in the same place |
| Read to me | Turn it on, then tap any words to hear them. For the kids. |
| Faces | Tap yours for your own dashboard. A badge shows how many things are left. |

## 4. Layout rules for the 27-inch wall

- Drawn at 2560 x 1440, which is the 27-inch 4K screen at 1.5x scaling. One layout pixel is 0.23 mm, so a 64 px button is about 15 mm, a comfortable touch target.
- Today holds four areas: everyone's day, dinner, this week, and a card per person. Other screens hold three or four blocks. Blocks should be full: bigger type and charts, not empty space.
- Colour means a person: one colour each, yellow for the whole family, coral only for "needs attention".
- Controls kids use sit in the bottom half. Glance information sits in the top half.
- The home screen never shows dollar amounts. Money appears as words and bars ("week 2 of 5", "spent for December").
- Type is sized for distance: clock and headline numbers 80 px and up, block titles 36 to 52 px, body text 24 px and up.
- Seasonal themes are ready-made presets (Christmas, Valentine's, Easter, Halloween, birthdays). Each swaps the header banner, the colour scheme and the top decoration. Layout and person colours stay put.
- Admin is the opposite: plain forms and tables on a laptop. See `requirements.md`, ADM-5 onward.

## 5. Goals

### Structure

```
2027 word: Intentional (statement + guiding question)
  └─ Pillar: Financial health / Physical health / Relational health
       └─ Goal (one of six kinds; owned by one person, a couple, or the whole family)
            └─ This week's slice (shows on Today, on the owner's dashboard and in the Sunday reset)
```

The word, pillars, guiding question and review rhythm come from the family's own 2027 plan (the Annual Book in Drive). The dashboard is where that plan is lived week to week; the book stays the record.

### Ownership and privacy

- **Every person has their own goals.** The Goals screen shows "Together" goals first, then a column per person.
- **Nobody is handed a goal.** Only the owner creates or changes their goal (parents do it with the kids for theirs). Others can be added as support, with a note of what the support is.
- **Each goal has a visibility:** on the wall, parents only (behind the PIN: debt, savings, estate plan), or just me (shows as "A private goal" on the wall). Health and therapy items default to not on the wall.
- **Calendar entries follow the same rule:** health appointments show on the wall as "Appointment".
- **Each goal has a decision status** matching the plan's decision register: proposed, agreed, deferred, declined. Only agreed goals count toward the wall; until the retreat, everything is a draft.
- **Each goal records** pillar, owner, baseline, target, measure, due date and review dates, so it can feed the monthly check-in, the quarterly review and the year-end scorecard.

Every goal, whatever its kind, must produce a this-week slice. That is what turns "run a marathon by March" into "three runs this week, long run Saturday".

### The six kinds

The kind is chosen by answering one question: how will we know it's going well?

| Kind | The question it answers | How it's drawn | Keeps score from | This week's slice | Examples |
|---|---|---|---|---|---|
| **Reach a number** | Get to a total by a date | Bar with an on-pace marker | YNAB category, Strava totals, tap to add one | The amount that keeps you on pace | Summer camp fund, read 20 books, emergency fund |
| **Keep a rhythm** | Do something regularly | Day boxes plus a streak of weeks | Strava workouts, Home Assistant sensor, tap the day | Day boxes to fill | Workouts 3 a week, reading every night |
| **Follow a plan** | Build up to something step by step | Ladder of weekly steps to a finish line | Strava runs, tick each step | This week's steps | Half marathon training, learn to ride a bike, estate plan |
| **Stay under** | Keep something below a limit | Bar filling toward a cap, months kept | YNAB category, tap to count | How much room is left | Eating out, screen time |
| **Make time** | Protect time together | Time since the last one, months it happened | Google Calendar event, tap when it happens | A nudge to pick the day | Date night, game night, one-on-one with each kid |
| **Look forward** | Count down to something good | Sleeps to go plus a get-ready list | Google Calendar date | Get-ready items | Christmas, a vacation, grandparents visiting |

### Status words

Every goal shows one of three statuses, written out as well as coloured: **On track**, **Needs a push** (yellow), **Limit reached / Behind** (coral). "Make time" goals show an action instead when nothing is planned ("Plan one").

### What the real data already says

Pulled from YNAB for 2026, with no amounts shown on screen:

- **Eating out** stayed under its monthly target in 1 of 12 months, and December's is already spent. Either the target is stale or this is a real goal. Worth deciding at the first reset.
- **Date night** happened in 3 of 12 months (January, February, October), while its budget category has kept filling up. The money is there; the time isn't being scheduled. This is exactly what "Make time" is for.
- **Summer camp fund** is being saved monthly and is slightly behind the pace needed to match last year's cost by July.
- **529 savings** was funded every month.

## 5a. Stars and rewards

- Every job ticked, by a kid or a parent, adds a star to one family bank, shown in the colour of whoever did it. A weekly job earns 1, a monthly job 3 (set in Admin).
- Stars carry over. Nothing resets on Monday except the jobs.
- The reward shop lists rewards with star prices (10 to 30 in the draft). The family spends together, with no PIN. The PIN only guards real money numbers.
- A surprise spin costs 20 and can land on any reward on the wheel, including ones that cost more.
- The Sunday reset shows how many stars the week added.

## 6. Open questions

1. Are these six kinds right, or is one missing (for example a kid's skill ladder as its own kind, separate from "Follow a plan")?
2. Should the Today screen change by time of day (morning: leave times and weather; evening: tomorrow)?
3. Is Sunday the right day for the reset, and does it happen at the wall or on a phone?
4. What are the family's real 2027 goals, to replace the sample ones?
5. Does money get any presence on Today beyond the two lines in "This week together"?
6. What dates should each theme run? The draft dates are guesses.
7. What does an adult's own dashboard show when Colton or Haley taps their face?

## 7. From the 2027 plan (read 2026-12-14)

Used in the designs: the word and statement, three pillars, guiding question, weekly defaults (BJJ Monday and Wednesday at 5:00, Friday family fun and chore reward, Saturday outdoors, Sunday reset), review rhythm (weekly, monthly, quarterly), December dates, 2027 dates to protect, and goal candidates (half marathon in March, 12 family adventures, date-night rhythm, one-on-one time, debt and reserve targets, estate plan in Q1).

Not used: the two individual interview workbooks. The plan says private answers stay out of automated synthesis until both adults approve, so they were not read for content.

Everything in the plan is still a discussion candidate. No goal in the designs should be treated as agreed.
