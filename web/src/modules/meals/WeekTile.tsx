import { useState } from 'react';
import type { Day } from '@/lib/dates';
import { OffBoard, useNow, useOpenSheet, useShouldShowParentButtons } from '@/shared/board';
import { MealWeek } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { WEEK_SHEET } from './mealsBoard';
import { dayWords } from './planDays';
import { PlanPicker } from './PlanPicker';
import { useComingPlan } from './usePlan';

/**
The next seven dinners on a board, from tonight into next week; a day with
none says Not planned. The tile and its "+N more" open the whole week in a sheet.
*/
export function WeekTile() {
  const { open } = useOpenSheet();
  const { today } = useNow();
  const plan = useComingPlan(today);
  const canPlan = useShouldShowParentButtons();
  const [planning, setPlanning] = useState<Day>();
  return (
    <>
      <QueryState query={plan} errorTitle="Could not load the next dinners">
        {(days) => (
          <MealWeek
            days={days.map((day) => ({
              date: day.date,
              weekday: dayWords(day.date, today),
              isToday: day.date === today,
              ...(day.planned && { dinner: { title: day.title ?? '' }, canChange: true }),
            }))}
            {...(canPlan && {
              onPlanDay: (date: Day) => {
                setPlanning(date);
              },
            })}
            onOpen={() => {
              open(WEEK_SHEET, today);
            }}
          />
        )}
      </QueryState>
      <OffBoard>
        <PlanPicker
          date={planning}
          today={today}
          onClose={() => {
            setPlanning(undefined);
          }}
        />
      </OffBoard>
    </>
  );
}
