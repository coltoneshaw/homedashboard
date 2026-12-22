import { useLocation, useNavigate } from 'react-router';
import { OffBoard, useNow, useOpenSheet } from '@/shared/board';
import {
  DinnerPicker,
  FitGrid,
  GroceryList,
  MealCard,
  MoreLine,
  StockList,
  Tile,
  useFitting,
} from '@/shared/ds';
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
  // Pictures first; a tile too short for them gets cards of words, then as many as fit.
  const { ref, level, shown } = useFitting<HTMLDivElement>(
    2,
    week
      .map(
        (slot) =>
          `${slot.date}${'meal' in slot ? slot.meal.title : (plan.planned[slot.date]?.title ?? '')}`,
      )
      .join('|'),
  );
  const isCompact = level > 0;
  const count = shown ?? week.length;
  return (
    <>
      <Tile tone="group" name="The week's dinners">
        <FitGrid ref={ref} isCompact={isCompact}>
          {week.slice(0, count).map((slot) => {
            if (!('meal' in slot)) {
              const picked = plan.planned[slot.date];
              const change = () => {
                plan.open(slot.date);
              };
              return picked === undefined ? (
                <MealCard key={slot.date} day={slot.day} isCompact={isCompact} onPick={change} />
              ) : (
                <MealCard
                  key={slot.date}
                  day={slot.day}
                  isCompact={isCompact}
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
                isCompact={isCompact}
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
          {count < week.length ? (
            <MoreLine
              count={week.length - count}
              onOpen={() => {
                open(DINNER_SHEET, week[count]?.date ?? '');
              }}
            />
          ) : null}
        </FitGrid>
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
  const navigate = useNavigate();
  // On the Meals screen the list scrolls in its tile; elsewhere it leads there.
  const isHere = useLocation().pathname === '/meals';
  return (
    <GroceryList
      items={groceryItems(done)}
      isScrolling={isHere}
      onOpen={() => {
        void navigate('/meals#groceries');
      }}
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
  const isHere = useLocation().pathname === '/meals';
  return (
    <StockList
      items={plan.stock}
      isScrolling={isHere}
      hint="Ready to heat"
      onUse={take}
      onAdd={add}
      onOpen={() => {
        void navigate('/stock');
      }}
    />
  );
}
