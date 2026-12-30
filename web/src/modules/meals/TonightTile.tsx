import { useState } from 'react';
import {
  OffBoard,
  useFamily,
  useNow,
  useOpenSheet,
  useShouldShowParentButtons,
  type WidgetProperties,
} from '@/shared/board';
import { DinnerBlock } from '@/shared/ds';
import { dayOr } from '@/lib/dates';
import { QueryState } from '@/shared/ui/QueryState';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOf, minutesWords, nightOf } from './planDays';
import { PlanPicker } from './PlanPicker';
import { usePlan } from './usePlan';
import { usePrep } from './usePrep';

/**
Which night the tile shows.
*/
export interface TonightSettings {
  /**
  The day, as 2027-06-14. Empty, tonight.
  */
  day: string;
}

/**
Tonight's dinner on a board, or a set night's. A dinner with a recipe opens full screen.
*/
export function TonightTile({ settings }: WidgetProperties<TonightSettings>) {
  const { open } = useOpenSheet();
  const now = useNow();
  const today = dayOr(settings.day, now.today);
  const night = nightOf(today, now.today);
  const { people } = useFamily();
  const plan = usePlan(today);
  const canPlan = useShouldShowParentButtons();
  const prep = usePrep();
  const [isPlanning, setPlanning] = useState(false);
  const picker = (
    <OffBoard>
      <PlanPicker
        date={isPlanning ? today : undefined}
        today={now.today}
        onClose={() => {
          setPlanning(false);
        }}
      />
    </OffBoard>
  );
  return (
    <>
      <QueryState query={plan} errorTitle="Could not load tonight's dinner">
        {(days) => {
          const tonight = days.find((day) => day.date === today);
          if (!tonight?.planned) {
            return (
              <DinnerBlock
                {...(night && { night })}
                {...(canPlan && {
                  onPlan: () => {
                    setPlanning(true);
                  },
                })}
              />
            );
          }
          const dinner = dinnerOf(tonight, people);
          const minutes = minutesWords(tonight.totalMin);
          return (
            <DinnerBlock
              title={dinner.title}
              {...(night && { night })}
              says={`Dinner ${night ?? 'tonight'} is ${dinner.title}.${dinner.cook ? ` ${dinner.cook.name} is cooking.` : ''}`}
              {...(dinner.photo ? { photo: { src: dinner.photo, alt: '' } } : {})}
              {...(minutes ? { facts: [minutes] } : {})}
              {...(dinner.cook ? { cook: dinner.cook } : {})}
              {...(dinner.serveTime ? { serveTime: dinner.serveTime } : {})}
              prep={dinner.prep}
              onPrepToggle={(index) => {
                const step = dinner.prep[index];
                if (step) prep.toggle(step);
              }}
              {...(dinner.toBuy ? { toBuy: dinner.toBuy } : {})}
              {...(tonight.recipeId === undefined
                ? {}
                : {
                    onRecipe: () => {
                      open(DINNER_SHEET, today);
                    },
                  })}
            />
          );
        }}
      </QueryState>
      {picker}
      {prep.dialogs}
    </>
  );
}
