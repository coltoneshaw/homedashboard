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
import {
  Callout,
  ConfirmDialog,
  DayCards,
  GroceryList,
  MealCard,
  StockList,
  Tile,
} from '@/shared/ds';
import { GroceryAdder } from './GroceryAdder';
import { groceryDetail } from './groceryWords';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOf } from './planDays';
import { PlanPicker } from './PlanPicker';
import {
  useClearGroceries,
  useGroceries,
  useRemoveGrocery,
  useTickGrocery,
  useUntickGrocery,
} from './useGroceries';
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
What to buy: the household's list, ticked off in the trolley. Anyone at the
screen adds and ticks; the server says who may remove, and a parent clears
what is ticked.
*/
export function GroceriesTile() {
  const groceries = useGroceries();
  const { today } = useNow();
  const navigate = useNavigate();
  const isParent = useShouldShowParentButtons();
  const tick = useTickGrocery();
  const untick = useUntickGrocery();
  const remove = useRemoveGrocery();
  const clear = useClearGroceries();
  const [isAdding, setAdding] = useState(false);
  const [isClearing, setClearing] = useState(false);
  // On the Meals screen the list scrolls in its tile; elsewhere it leads there.
  const isHere = useLocation().pathname === '/meals';
  // Only the latest tap's failure shows: starting one clears the others'.
  const change = (mutation: typeof tick | typeof untick | typeof remove, id: string) => {
    tick.reset();
    untick.reset();
    remove.reset();
    mutation.mutate(Number(id));
  };
  const failure = tick.error ?? untick.error ?? remove.error;
  return (
    <>
      <QueryState query={groceries} errorTitle="Could not load the grocery list">
        {(items) => (
          <GroceryList
            items={items.map((item) => ({
              id: String(item.id),
              name: item.name,
              detail: groceryDetail(item, today),
              store: item.store,
              isGot: item.isGot,
              canRemove: item.canRemove,
            }))}
            isScrolling={isHere}
            onOpen={() => {
              void navigate('/meals#groceries');
            }}
            onToggle={(id, isGot) => {
              change(isGot ? tick : untick, id);
            }}
            onRemove={(id) => {
              change(remove, id);
            }}
            onAdd={() => {
              setAdding(true);
            }}
            {...(isParent && {
              onClear: () => {
                setClearing(true);
              },
            })}
          />
        )}
      </QueryState>
      {failure ? <Callout kind="error" title={failure.message} /> : null}
      <OffBoard>
        <GroceryAdder
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
        />
        <ConfirmDialog
          opened={isClearing}
          onClose={() => {
            setClearing(false);
          }}
          title="Clear everything that is ticked?"
          confirmLabel="Clear ticked"
          cancelLabel="Keep them"
          onConfirm={() => clear.mutateAsync()}
        >
          <>The ticked items come off the list.</>
        </ConfirmDialog>
      </OffBoard>
    </>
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
