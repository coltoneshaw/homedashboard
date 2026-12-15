import { useOpenSheet } from '@/shared/board';
import { DinnerBlock } from '@/shared/ds';
import { useHave } from './haveStore';
import { DINNER_SHEET, sampleToday } from './mealsBoard';
import { sheetMeal, toBuyCount } from './sheetMeal';

/**
Tonight's dinner on a board. Recipe opens the dinner full screen.
*/
export function TonightTile() {
  const { have } = useHave();
  const { open } = useOpenSheet();
  const meal = sheetMeal(sampleToday, have);
  if (!meal) return <DinnerBlock />;
  return (
    <DinnerBlock
      title={meal.title}
      {...(meal.photo ? { photo: { src: meal.photo, alt: meal.title } } : {})}
      {...(meal.sides ? { sides: meal.sides } : {})}
      facts={meal.facts.slice(0, 2)}
      {...(meal.cook ? { cook: meal.cook } : {})}
      toBuy={toBuyCount(sampleToday, have)}
      onRecipe={() => {
        open(DINNER_SHEET, sampleToday);
      }}
    />
  );
}
