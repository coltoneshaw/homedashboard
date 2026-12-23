import { useLocation, useNavigate } from 'react-router';
import { useState } from 'react';
import {
  OffBoard,
  useFamily,
  useNow,
  useOpenSheet,
  useShouldShowParentButtons,
} from '@/shared/board';
import type { Day } from '@/lib/dates';
import { weekdayShortDay } from '@/lib/dates';
import { QueryState } from '@/shared/ui/QueryState';
import { DayCards, GroceryList, MealCard, StockList, Tile } from '@/shared/ds';
import { useHave } from './haveStore';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOf } from './planDays';
import { PlanPicker } from './PlanPicker';
import { groceryItems } from './sheetMeal';
import { usePlan } from './usePlan';
import { useStock } from './stockStore';

/**
The week's dinners as a row of cards: a dinner with a recipe opens full screen,
and a day with nothing planned says so.
*/
export function DinnerCardsTile() {
  const { open } = useOpenSheet();
  const { today } = useNow();
  const { people } = useFamily();
  const plan = usePlan(today);
  const canPlan = useShouldShowParentButtons();
  const [planning, setPlanning] = useState<Day>();
  // The buttons are for the days still to come; the server judges who may.
  const change = (date: Day) =>
    canPlan && date >= today
      ? () => {
          setPlanning(date);
        }
      : undefined;
  return (
    <>
      <Tile tone="group" name="The week's dinners" isGrowing>
        <QueryState query={plan} errorTitle="Could not load the week's dinners">
          {(days) => (
            <DayCards>
              {days.map((day) => {
                const words = weekdayShortDay(day.date);
                const onChange = change(day.date);
                if (!day.planned) {
                  return (
                    <MealCard key={day.date} day={words} {...(onChange && { onPick: onChange })} />
                  );
                }
                const meal = dinnerOf(day, people);
                return (
                  <MealCard
                    key={day.date}
                    day={words}
                    isToday={day.date === today}
                    meal={meal}
                    {...(onChange && { onChange })}
                    {...(day.recipeId === undefined
                      ? {}
                      : {
                          onOpen: () => {
                            open(DINNER_SHEET, day.date);
                          },
                        })}
                  />
                );
              })}
            </DayCards>
          )}
        </QueryState>
      </Tile>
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
  const { stock, take, add } = useStock();
  const navigate = useNavigate();
  const isHere = useLocation().pathname === '/meals';
  return (
    <StockList
      items={stock.filter((item) => item.isMeal)}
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
