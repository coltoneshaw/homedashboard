import { Button, Grid, SimpleGrid } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Screen, useOpenSheet } from '@/shared/board';
import { DinnerPicker, GroceryList, MealCard, PageBar, SchemeToggle, StockList } from '@/shared/ds';
import { useHave } from './haveStore';
import { DINNER_SHEET } from './mealsBoard';
import { dinnerOptions, sampleMeals } from './mealsFixtures';
import { groceryItems, toBuyCount } from './sheetMeal';
import { useStock } from './stockStore';
import { useDinnerPlan } from './useDinnerPlan';

/**
The Meals screen, drafted on sample data to judge the layout: the week's
dinners across the top as cards that open full screen with the recipe and what each needs, then the
grocery list and the freezer. Ticks last while the app is open until the Meals
endpoints exist.
*/
export function MealsPage() {
  const { have: done, tick: toggle } = useHave();
  const { open } = useOpenSheet();
  const plan = useDinnerPlan();
  const { take, add } = useStock();
  const navigate = useNavigate();

  return (
    <Screen
      active="/meals"
      header={
        <PageBar
          title="Meals · December 14 to 20"
          actions={
            <>
              <Button color="sun">Plan next week</Button>
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <SimpleGrid cols={{ base: 1, xs: 2, md: 4, xl: 7 }} spacing="md">
        {sampleMeals.map((slot) => {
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
              isToday={'isToday' in slot}
              meal={{
                title: meal.title,
                note: meal.note,
                toBuy: toBuyCount(slot.date, done),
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

      <Grid gap="md" align="stretch" flex={1}>
        <Grid.Col span={{ base: 12, lg: 9 }}>
          <GroceryList
            items={groceryItems(done)}
            onToggle={toggle}
            onAdd={() => undefined}
            onSend={() => undefined}
          />
        </Grid.Col>
        <Grid.Col span={{ base: 12, lg: 3 }}>
          <StockList
            items={plan.stock}
            hint="Ready to heat"
            onUse={take}
            onAdd={add}
            onOpen={() => {
              void navigate('/stock');
            }}
          />
        </Grid.Col>
      </Grid>

      <DinnerPicker
        {...(plan.planning === undefined
          ? {}
          : { day: sampleMeals.find((slot) => slot.date === plan.planning)?.day ?? 'that day' })}
        options={dinnerOptions}
        stock={plan.stock}
        onAddStock={plan.addStock}
        {...(plan.current === undefined ? {} : { current: plan.current, onClear: plan.clear })}
        onPick={plan.pick}
        onClose={plan.close}
      />
    </Screen>
  );
}
