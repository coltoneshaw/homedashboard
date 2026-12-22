import { useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { MealSheet } from '@/shared/ds';
import { useHave } from './haveStore';
import { sheetMeal } from './sheetMeal';

/**
One day's dinner, full screen: the recipe and what it needs. Its subject is the date.
*/
export function DinnerSheet({ subject, onClose }: SheetProperties) {
  const { have, tick } = useHave();
  const { today } = useNow();
  const meal = sheetMeal(today, subject, have);
  return (
    <MealSheet
      {...(meal ? { meal } : {})}
      onClose={onClose}
      onHave={tick}
      onAheadToggle={(isDone) => {
        if (subject !== undefined) tick(`ahead-${subject}`, isDone);
      }}
      onSend={() => undefined}
    />
  );
}
