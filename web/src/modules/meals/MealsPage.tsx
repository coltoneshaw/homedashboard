import { Box, Button, Grid, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import {
  DinnerPicker,
  Dock,
  everyday,
  GroceryList,
  MealCard,
  MealSheet,
  PageBar,
  samplePeople,
  SchemeToggle,
  StockList,
  ThemedMantine,
} from '@/shared/ds';
import { useRegistry } from '@/shared/board';
import { groceryItems, sheetMeal, toBuyCount } from './sheetMeal';
import { dinnerOptions, sampleHave, sampleMeals } from './mealsFixtures';
import { useStock } from './stockStore';
import { useDinnerPlan } from './useDinnerPlan';

/**
The Meals screen, drafted on sample data to judge the layout: the week's
dinners across the top as cards that open full screen with the recipe and what each needs, then the
grocery list and the freezer. Ticks work but are kept only on this screen until the Meals
endpoints exist.
*/
export function MealsPage() {
  const { nav } = useRegistry();
  const [done, setDone] = useState<Readonly<Record<string, boolean>>>(sampleHave);
  const [isReading, setIsReading] = useState(false);
  const [open, setOpen] = useState<string>();
  const plan = useDinnerPlan();
  const { take, add } = useStock();
  const navigate = useNavigate();

  const toggle = (id: string, isDone: boolean) => {
    setDone((previous) => ({ ...previous, [id]: isDone }));
  };

  const sheet = sheetMeal(open, done);

  return (
    <ThemedMantine surface={everyday}>
      <Stack p="xl" pt="lg" pb={0} gap="md" mih="100vh">
        <PageBar
          title="Meals · December 14 to 20"
          actions={
            <>
              <Button color="sun">Plan next week</Button>
              <SchemeToggle />
            </>
          }
        />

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
                  setOpen(slot.date);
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

        <Box
          pos={{ base: 'static', sm: 'sticky' }}
          style={{ zIndex: 'var(--mantine-z-index-app)' }}
          bottom={0}
          pt="xs"
          pb="md"
          mt="auto"
          bg="var(--mantine-color-body)"
        >
          <Dock
            items={nav}
            active="/meals"
            people={samplePeople.map((person) => ({ ...person, left: 2 }))}
            isReading={isReading}
            onToggleReading={() => {
              setIsReading((previous) => !previous);
            }}
            onTalk={() => undefined}
          />
        </Box>
      </Stack>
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

      <MealSheet
        {...(sheet ? { meal: sheet } : {})}
        onClose={() => {
          setOpen(undefined);
        }}
        onHave={toggle}
        onAheadToggle={(isDone) => {
          if (open !== undefined) toggle(`ahead-${open}`, isDone);
        }}
        onSend={() => undefined}
      />
    </ThemedMantine>
  );
}
