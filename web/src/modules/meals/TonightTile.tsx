import { useState } from 'react';
import {
  OffBoard,
  useFamily,
  useNow,
  useOpenSheet,
  useShouldShowParentButtons,
} from '@/shared/board';
import { DinnerBlock } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOf, minutesWords } from './planDays';
import { PlanPicker } from './PlanPicker';
import { usePlan } from './usePlan';
import { usePrep } from './usePrep';

/**
Tonight's dinner on a board. A dinner with a recipe opens full screen.
*/
export function TonightTile() {
  const { open } = useOpenSheet();
  const { today } = useNow();
  const { people } = useFamily();
  const plan = usePlan(today);
  const canPlan = useShouldShowParentButtons();
  const prep = usePrep();
  const [isPlanning, setPlanning] = useState(false);
  const picker = (
    <OffBoard>
      <PlanPicker
        date={isPlanning ? today : undefined}
        today={today}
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
                says="Dinner is not planned yet."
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
              says={`Dinner tonight is ${dinner.title}.${dinner.cook ? ` ${dinner.cook.name} is cooking.` : ''}`}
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
