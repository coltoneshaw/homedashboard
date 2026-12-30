import { useMediaQuery } from '@mantine/hooks';
import { useLocation, useNavigate } from 'react-router';
import { useState } from 'react';
import {
  OffBoard,
  useCanOpen,
  useFamily,
  useNow,
  useOpenSheet,
  useShouldShowParentButtons,
} from '@/shared/board';
import type { Day } from '@/lib/dates';
import { isDay, weekdayName, weekdayShortDay } from '@/lib/dates';
import { QueryState } from '@/shared/ui/QueryState';
import {
  FailCallout,
  ConfirmDialog,
  Dialog,
  DayCards,
  GroceryList,
  MealCard,
  StockList,
  Text,
  Tile,
} from '@/shared/ds';
import { GroceryAdder } from './GroceryAdder';
import { PhoneDialog } from './PhoneDialog';
import { usePhoneAddress } from './phoneAddress';
import { MealStockAdder } from './MealStockAdder';
import { groceryDetail } from './groceryWords';
import { DINNER_SHEET, WEEK_SHEET } from './mealsBoard';
import { useShownWeek } from './useShownWeek';
import { weekName } from './weekName';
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
import { usePrep } from './usePrep';
import { useStock, useStockActions } from './useStock';

/**
The week's dinners as a row of cards: a dinner with a recipe opens full screen,
and a day with nothing planned says so.
*/
export function DinnerCardsTile() {
  const { open } = useOpenSheet();
  const { today } = useNow();
  const { people } = useFamily();
  // The week the page shows: this one, or one it was stepped to.
  const shown = useShownWeek();
  const plan = usePlan(shown.monday);
  const canPlan = useShouldShowParentButtons();
  const prep = usePrep();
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
        {/* The week the cards show, beside the dates on each card. */}
        <Text component="h2" kind="label" px="sm">
          {weekName(shown.monday, shown.thisMonday)}
        </Text>
        <QueryState query={plan} errorTitle="Could not load the week's dinners">
          {(days) => (
            <DayCards
              label="The week's dinners"
              keep={Math.max(
                0,
                days.findIndex((day) => day.date === today),
              )}
              onMore={() => {
                open(WEEK_SHEET, shown.monday);
              }}
            >
              {days.map((day) => {
                const words = weekdayShortDay(day.date);
                const dayName = isDay(day.date) ? weekdayName(day.date) : words;
                const onChange = change(day.date);
                if (!day.planned) {
                  return (
                    <MealCard
                      key={day.date}
                      day={words}
                      isPast={day.date < today}
                      says={`${dayName}: nothing is planned${day.date < today ? '' : ' yet'}.`}
                      {...(onChange && { onPick: onChange })}
                    />
                  );
                }
                const meal = dinnerOf(day, people);
                return (
                  <MealCard
                    key={day.date}
                    day={words}
                    isToday={day.date === today}
                    meal={meal}
                    says={`On ${dayName}, dinner is ${meal.title}.`}
                    {...(onChange && { onChange })}
                    onPrepToggle={(index) => {
                      const step = meal.prep[index];
                      if (step) prep.toggle(step);
                    }}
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
      {prep.dialogs}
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
  const isHere = useLocation().pathname === '/meals';
  const canOpen = useCanOpen('/meals');
  const isParent = useShouldShowParentButtons();
  const tick = useTickGrocery();
  const untick = useUntickGrocery();
  const remove = useRemoveGrocery();
  const clear = useClearGroceries();
  const [isAdding, setAdding] = useState(false);
  const [isSending, setSending] = useState(false);
  const address = usePhoneAddress();
  const [isClearing, setClearing] = useState(false);
  const [isAll, setAll] = useState(false);
  // A phone scrolls the page as a whole: the list grows to show every row.
  const isPhone = useMediaQuery('(max-width: 62em)', false, { getInitialValueInEffect: false });
  // Only the latest tap's failure shows: starting one clears the others'.
  const change = (mutation: typeof tick | typeof untick | typeof remove, id: string) => {
    // A second tap before the first is answered sends nothing.
    if (tick.isPending || untick.isPending || remove.isPending) return;
    tick.reset();
    untick.reset();
    remove.reset();
    mutation.mutate(Number(id));
  };
  const failure = tick.error ?? untick.error ?? remove.error;
  return (
    <>
      <QueryState query={groceries} errorTitle="Could not load the grocery list">
        {(items) => {
          // A parent hid the list from this reader: the tile shows nothing.
          if (items === null) return null;
          const list = (isInside: boolean) => (
            <GroceryList
              items={items.map((item) => ({
                id: String(item.id),
                name: item.name,
                detail: groceryDetail(item, today),
                store: item.label ?? '',
                isGot: item.isDone,
                canRemove: item.canRemove,
              }))}
              isGrowing={isPhone || isInside}
              isWhole={isInside}
              {...(!isInside &&
                (isHere || canOpen) && {
                  onOpen: () => {
                    if (isHere) setAll(true);
                    else void navigate('/meals#groceries');
                  },
                })}
              onToggle={(id, isGot) => {
                change(isGot ? tick : untick, id);
              }}
              onRemove={(id) => {
                change(remove, id);
              }}
              onAdd={() => {
                setAdding(true);
              }}
              {...(address !== '' &&
                !isPhone && {
                  onSendToPhone: () => {
                    setSending(true);
                  },
                })}
              {...(isParent && {
                onClear: () => {
                  setClearing(true);
                },
              })}
            />
          );
          return (
            <>
              {list(false)}
              <OffBoard>
                <Dialog
                  opened={isAll}
                  onClose={() => {
                    setAll(false);
                  }}
                  title="Groceries"
                >
                  {list(true)}
                </Dialog>
              </OffBoard>
            </>
          );
        }}
      </QueryState>
      <FailCallout error={failure} />
      <OffBoard>
        <GroceryAdder
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
        />
        <PhoneDialog
          opened={isSending}
          address={address}
          onClose={() => {
            setSending(false);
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
  const stock = useStock();
  const { add, use, failure } = useStockActions();
  const navigate = useNavigate();
  const canOpen = useCanOpen('/stock');
  const [isAdding, setAdding] = useState(false);
  const isPhone = useMediaQuery('(max-width: 62em)', false, { getInitialValueInEffect: false });
  return (
    <>
      <QueryState query={stock} errorTitle="Could not load what is in the house">
        {(items) => (
          <StockList
            items={items
              .filter((item) => item.isMeal)
              .map((item) => ({ id: String(item.id), name: item.name, count: item.count }))}
            hint="Ready to heat"
            isGrowing={isPhone}
            onUse={use}
            onAdd={() => {
              setAdding(true);
            }}
            {...(canOpen && {
              onOpen: () => {
                void navigate('/stock');
              },
            })}
          />
        )}
      </QueryState>
      <FailCallout error={failure} />
      <OffBoard>
        <MealStockAdder
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
          onAdd={(name) => {
            add({ name, isMeal: true });
          }}
        />
      </OffBoard>
    </>
  );
}
