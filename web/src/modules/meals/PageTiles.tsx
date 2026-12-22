import { SimpleGrid } from '@mantine/core';
import { useNavigate } from 'react-router';
import { OffBoard, useNow, useOpenSheet } from '@/shared/board';
import { DinnerPicker, GroceryList, MealCard, StockList, Tile } from '@/shared/ds';
import { useHave } from './haveStore';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOptions, mealWeekFor } from './mealsFixtures';
import { groceryItems, toBuyCount } from './sheetMeal';
import { useStock } from './stockStore';
import { useDinnerPlan } from './useDinnerPlan';

/**
The week's dinners as a row of cards: each opens full screen with its
recipe and what it needs, and a day with nothing planned asks for a pick.
*/
export function DinnerCardsTile() {
  const { have: done, tick: toggle } = useHave();
  const { open } = useOpenSheet();
  const plan = useDinnerPlan();
  const { today } = useNow();
  const week = mealWeekFor(today);
  return (
    <>
      <Tile tone="group" name="The week's dinners">
        <SimpleGrid cols={{ base: 1, xs: 2, md: 4, xl: 7 }} spacing="md">
          {week.map((slot) => {
            if (!('meal' in slot)) {
              const picked = plan.planned[slot.date];
              const change = () => {
                plan.open(slot.date);
              };
              return picked === undefined ? (
                <MealCard key={slot.date} day={slot.day} onPick={change} />
              ) : (
                <MealCard
                  key={slot.date}
                  day={slot.day}
                  meal={{
                    title: picked.title,
                    ...(picked.isFromStock && { note: 'From what we have' }),
                  }}
                  onChange={change}
                />
              );
            }
            const { meal } = slot;
            const aheadId = `ahead-${slot.date}`;
            return (
              <MealCard
                key={slot.date}
                day={slot.day}
                isToday={slot.isToday}
                meal={{
                  title: meal.title,
                  note: meal.note,
                  toBuy: toBuyCount(today, slot.date, done),
                  ...('photo' in meal && { photo: meal.photo }),
                  ...('sides' in meal && { sides: meal.sides }),
                  ...('cook' in meal && { cook: meal.cook }),
                  ...('ahead' in meal && {
                    ahead: { note: meal.ahead, isDone: done[aheadId] ?? false },
                  }),
                }}
                onOpen={() => {
                  open(DINNER_SHEET, slot.date);
                }}
                onAheadToggle={(isDone) => {
                  toggle(aheadId, isDone);
                }}
              />
            );
          })}
        </SimpleGrid>
      </Tile>
      <OffBoard>
        <DinnerPicker
          {...(plan.planning === undefined
            ? {}
            : {
                day: week.find((slot) => slot.date === plan.planning)?.day ?? 'that day',
              })}
          options={dinnerOptions}
          stock={plan.stock}
          onAddStock={plan.addStock}
          {...(plan.current === undefined ? {} : { current: plan.current, onClear: plan.clear })}
          onPick={plan.pick}
          onClose={plan.close}
        />
      </OffBoard>
    </>
  );
}

/**
What to buy for the week's dinners, by store.
*/
export function GroceriesTile() {
  const { have: done, tick: toggle } = useHave();
  return (
    <GroceryList
      items={groceryItems(done)}
      onToggle={toggle}
      onAdd={() => undefined}
      onSend={() => undefined}
    />
  );
}

/**
Meals ready to heat. It opens everything in the house.
*/
export function StockTile() {
  const plan = useDinnerPlan();
  const { take, add } = useStock();
  const navigate = useNavigate();
  return (
    <StockList
      items={plan.stock}
      hint="Ready to heat"
      onUse={take}
      onAdd={add}
      onOpen={() => {
        void navigate('/stock');
      }}
    />
  );
}
