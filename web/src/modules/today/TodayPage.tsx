import { Box, Grid, Modal, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import sampleDinner from '@/modules/design/pictures/fajitas.svg';
import {
  sampleAheadDays,
  sampleNow,
  sampleSpans,
  sampleTimeline,
  sampleWeek,
} from '@/modules/design/designFixtures';
import {
  Tile,
  DaySchedule,
  DinnerPicker,
  DinnerBlock,
  Dock,
  everyday,
  FacePicker,
  MealSheet,
  MealWeek,
  PersonCard,
  samplePeople,
  SchemeToggle,
  Sheet,
  Segments,
  TaskListBlock,
  ThemedMantine,
  WeekAhead,
  WallHeader,
} from '@/shared/ds';
import { useRegistry } from '@/shared/board';
import { CalendarSheet } from '@/modules/calendar/CalendarSheet';
import { dinnerOptions, sampleHave } from '@/modules/meals/mealsFixtures';
import { sheetMeal, toBuyCount } from '@/modules/meals/sheetMeal';
import { useDinnerPlan } from '@/modules/meals/useDinnerPlan';
import { sampleCards, sampleDone, sampleGrabs } from './todayFixtures';

const [, haley] = samplePeople;

/**
The dinner a day shows in the week list: the planned one, or one picked on this screen.
*/
function dinnerFor(
  day: (typeof sampleWeek)[number],
  planned: Readonly<Record<string, { title: string }>>,
): { dinner?: { title: string }; canChange?: boolean } {
  if ('dinner' in day) return { dinner: { title: day.dinner.title } };
  const picked = planned[day.date];
  return picked === undefined ? {} : { dinner: { title: picked.title }, canChange: true };
}

/**
How many tasks a person's card lists on Today; the rest are behind their name.
*/
const cardLimit = 3;

/**
The Today screen, drafted on sample data to judge the layout: what matters
most is biggest and darkest, the day runs down the left; meals, people and the week each get a row. Ticks work
but are kept only on this screen until the Today endpoint exists.
*/
export function TodayPage() {
  const { nav } = useRegistry();
  const [done, setDone] = useState<Readonly<Record<string, boolean>>>({
    ...sampleHave,
    ...sampleDone,
  });
  const [doneBy, setDoneBy] = useState<Readonly<Record<string, string>>>({});
  const [asking, setAsking] = useState<string>();
  const [isReading, setIsReading] = useState(false);
  const [isDinnerOpen, setIsDinnerOpen] = useState(false);
  const [openPerson, setOpenPerson] = useState<number>();
  const [isCalendarOpen, setIsCalendarOpen] = useState(false);
  const [isGrabsOpen, setIsGrabsOpen] = useState(false);
  const plan = useDinnerPlan();
  const navigate = useNavigate();
  const grabs = sampleGrabs.map((task) => {
    const by = doneBy[task.id];
    return {
      ...task,
      isDone: done[task.id] ?? false,
      ...(by && done[task.id] && { detail: `${by} did it` }),
    };
  });
  const openCard = sampleCards.find((card) => card.id === openPerson);
  const dinner = sheetMeal('2026-12-14', done);

  const toggle = (id: string, isDone: boolean) => {
    setDone((previous) => ({ ...previous, [id]: isDone }));
  };
  const toggleGrab = (id: string, isDone: boolean) => {
    if (isDone) setAsking(id);
    else toggle(id, false);
  };
  const credit = (personId: number) => {
    const person = samplePeople.find((candidate) => candidate.id === personId);
    if (asking === undefined || !person) return;
    toggle(asking, true);
    setDoneBy((previous) => ({ ...previous, [asking]: person.name }));
    setAsking(undefined);
  };

  const people = sampleCards.map((card) => ({
    id: card.id,
    name: card.name,
    color: card.color,
    left: card.todos.filter((todo) => done[todo.id] !== true).length,
  }));

  return (
    <ThemedMantine surface={everyday}>
      <Stack p="xl" pt="lg" pb={0} gap="md" mih="100vh">
        <WallHeader time="10:05" date="Monday, December 14" pills={[]} aside={<SchemeToggle />} />

        <Grid columns={24} gap="md" align="stretch" flex={1}>
          <Grid.Col span={{ base: 24, lg: 7 }}>
            <Tile
              label="Everyone's day"
              isRaised
              onOpen={() => {
                setIsCalendarOpen(true);
              }}
            >
              <DaySchedule
                date="2026-12-14"
                people={sampleTimeline}
                fromHour={7}
                toHour={21}
                now={10 * 60 + 5}
              />
            </Tile>
          </Grid.Col>
          <Grid.Col span={{ base: 24, lg: 17 }}>
            <Stack gap="md" h="100%">
              <Grid columns={17} gap="md" align="stretch">
                <Grid.Col span={{ base: 17, sm: 7 }}>
                  <DinnerBlock
                    title="Chicken fajitas"
                    photo={{ src: sampleDinner, alt: 'Chicken fajitas' }}
                    sides={['rice', 'guacamole', 'warm tortillas']}
                    facts={['30 minutes', 'Start at 5:30']}
                    cook={haley}
                    toBuy={toBuyCount('2026-12-14', done)}
                    onRecipe={() => {
                      setIsDinnerOpen(true);
                    }}
                  />
                </Grid.Col>
                <Grid.Col span={{ base: 17, sm: 5 }}>
                  <MealWeek
                    days={sampleWeek.slice(1).map((day) => ({
                      date: day.date,
                      weekday: day.weekday,
                      ...dinnerFor(day, plan.planned),
                    }))}
                    onPlanDay={plan.open}
                    onOpen={() => {
                      void navigate('/meals');
                    }}
                  />
                </Grid.Col>
                <Grid.Col span={{ base: 17, sm: 5 }}>
                  <TaskListBlock
                    kind="grabs"
                    tasks={grabs}
                    onToggle={toggleGrab}
                    onOpen={() => {
                      setIsGrabsOpen(true);
                    }}
                  />
                </Grid.Col>
              </Grid>
              <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md" flex={1}>
                {sampleCards.map((card) => (
                  <PersonCard
                    key={card.id}
                    name={card.name}
                    color={card.color}
                    todos={card.todos.map((todo) => ({ ...todo, isDone: done[todo.id] ?? false }))}
                    onToggle={toggle}
                    limit={cardLimit}
                    onOpen={() => {
                      setOpenPerson(card.id);
                    }}
                    goal={card.goal.text}
                    goalDrawing={
                      <Segments
                        total={card.goal.total}
                        filled={card.goal.filled}
                        label={card.goal.text}
                        size="sm"
                      />
                    }
                  />
                ))}
              </SimpleGrid>
              <WeekAhead
                now={sampleNow}
                days={sampleAheadDays}
                spans={sampleSpans}
                onOpen={() => {
                  setIsCalendarOpen(true);
                }}
              />
            </Stack>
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
            active="/today"
            people={people}
            isReading={isReading}
            onToggleReading={() => {
              setIsReading((previous) => !previous);
            }}
            onTalk={() => undefined}
          />
        </Box>
      </Stack>

      <CalendarSheet
        isOpen={isCalendarOpen}
        onClose={() => {
          setIsCalendarOpen(false);
        }}
      />

      <Sheet
        isOpen={isGrabsOpen}
        onClose={() => {
          setIsGrabsOpen(false);
        }}
        title="Up for grabs"
        aside="Anyone can do these"
      >
        <TaskListBlock kind="grabs" tasks={grabs} onToggle={toggleGrab} />
      </Sheet>

      <DinnerPicker
        {...(plan.planning === undefined
          ? {}
          : { day: sampleWeek.find((day) => day.date === plan.planning)?.weekday ?? 'that day' })}
        options={dinnerOptions}
        stock={plan.stock}
        onAddStock={plan.addStock}
        {...(plan.current === undefined ? {} : { current: plan.current, onClear: plan.clear })}
        onPick={plan.pick}
        onClose={plan.close}
      />

      <MealSheet
        {...(isDinnerOpen && dinner ? { meal: dinner } : {})}
        onClose={() => {
          setIsDinnerOpen(false);
        }}
        onHave={toggle}
        onSend={() => undefined}
      />

      <Modal
        opened={openCard !== undefined}
        onClose={() => {
          setOpenPerson(undefined);
        }}
        title={openCard ? `Everything for ${openCard.name} today` : ''}
        size="lg"
        centered
      >
        {openCard ? (
          <PersonCard
            name={openCard.name}
            color={openCard.color}
            todos={openCard.todos.map((todo) => ({ ...todo, isDone: done[todo.id] ?? false }))}
            onToggle={toggle}
          />
        ) : null}
      </Modal>

      <Modal
        opened={asking !== undefined}
        onClose={() => {
          setAsking(undefined);
        }}
        title="Who did it?"
        size="xl"
        centered
      >
        <FacePicker people={samplePeople} onPick={credit} />
      </Modal>
    </ThemedMantine>
  );
}
