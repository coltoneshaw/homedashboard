import { Grid, Group, SimpleGrid, Stack, Box } from '@mantine/core';
import {
  IconDeviceDesktop,
  IconLock,
  IconPencil,
  IconDeviceMobile,
  IconPlus,
  IconSnowflake,
  IconTrash,
} from '@tabler/icons-react';
import { useState } from 'react';
import type { Repeat } from '@/lib/wire';
import { Link, useSearchParams } from 'react-router';
import {
  Badge,
  Button,
  Callout,
  ComingUp,
  Countdown,
  CountStrip,
  DataTable,
  Expander,
  Filters,
  SidePanel,
  DaySchedule,
  DinnerBlock,
  Dock,
  FacePicker,
  Figure,
  Form,
  Icon,
  IconButton,
  NumberField,
  PressRow,
  Ladder,
  MarkRow,
  personColours,
  StepList,
  Steps,
  FlowBar,
  Trend,
  MealCard,
  MealWeek,
  MonthGrid,
  DaySquares,
  Notice,
  NumbersHiddenContext,
  PaceBar,
  BigNumber,
  PageBar,
  FitCard,
  FitList,
  FitPoster,
  Panel,
  PersonAvatar,
  PeriodLabel,
  PeriodNav,
  PersonCard,
  MoreForParents,
  PinPad,
  presets,
  RewardTile,
  samplePeople,
  SchemeToggle,
  ScrollList,
  Segments,
  ValueBars,
  Barbell,
  DotLine,
  SpinWheel,
  StarBank,
  StarRow,
  TaskListBlock,
  Text,
  TextLink,
  ThemedMantine,
  TickRow,
  ViewSwitcher,
  CategoryBars,
  ListRow,
  RowList,
  countOf,
  rowsForSize,
  Tile,
  TileGrid,
  Title,
  WallHeader,
  WeekAhead,
  WeekStrip,
  useIsNumbersHidden,
} from '@/shared/ds';
import type { FilterField, FormField } from '@/shared/ds';
import { useRegistry } from '@/shared/board';
import {
  sampleLadder,
  sampleMonthEvents,
  sampleStars,
  sampleTimeline,
  sampleTodos,
  sampleWeek,
  sampleWeekMarks,
  sampleYearMarks,
  sampleYearSquares,
  sampleAheadDays,
  sampleNow,
  sampleSpans,
} from '@/shared/sample/sampleWeek';
import fajitas from '@/shared/sample/pictures/fajitas.svg';
import { CataloguePanel } from './CataloguePanel';
import { Specimen } from './Specimen';

// Made-up films for the poster specimen.
const madeUpFilms = [
  'Moon Kite',
  'Paper Fox',
  'Rain Garden',
  'Tin Lantern',
  'Owl Harbor',
  'Salt Road',
  'Glass Meadow',
  'Copper Bay',
  'Snow Ladder',
];

/**
A sum as a tile draws it, saying whether the screen's numbers are hidden: a
drawing asks the same way.
*/
function SavedSoFar() {
  const isHidden = useIsNumbersHidden();
  return (
    <Stack gap={0}>
      <Text size="sm" tone="quiet">
        {isHidden ? 'Numbers hidden' : 'Numbers shown'}
      </Text>
      <Text>
        Saved <Figure value="1,250" /> of <Figure value="2,000" />
      </Text>
    </Stack>
  );
}

const jobCounts = [
  { tone: 'good', count: 5, label: 'done' },
  { tone: 'attention', count: 2, label: 'late' },
  { tone: 'plain', count: 3, label: 'to do' },
] as const;

const toBuySample = 2;
const jobsSample = 3;

const samplePrizes = [
  'Ice cream',
  'Park trip',
  'Movie night',
  'Stay up late',
  'Pick dinner',
  'Board game',
  'Pancakes',
  'Bike ride',
] as const;
const textSizes = ['xs', 'sm', 'md', 'lg', 'xl'] as const;
const stockFilters: FilterField[] = [
  { kind: 'search', key: 'q', label: 'Search', placeholder: 'Milk' },
  {
    kind: 'many',
    key: 'aisle',
    label: 'Aisle',
    options: ['Fridge', 'Pantry', 'Freezer'].map((each) => ({ value: each, label: each })),
  },
  {
    kind: 'pick',
    key: 'shop',
    label: 'Shop',
    any: 'Every shop',
    options: [{ value: 'market', label: 'The market' }],
  },
];

const tableRows = [
  { name: 'Milk', count: 2 },
  { name: 'Eggs', count: 12 },
] as const;

const panelKinds = [
  'outlined',
  'surface',
  'accent',
  'contrast',
  'fill',
  'lane',
  'dashed',
  'group',
  'urgent',
] as const;

const headingOrders = [1, 2, 3, 4, 5] as const;

interface PlantDraft {
  name: string;
  room: string;
  dryAfterDays: number;
  isIndoors: boolean;
  waterers: readonly number[];
  day: string;
  repeat: Repeat | null;
  at: string;
  care: readonly string[];
  jobs: { what: string; days: string }[];
  lifts: LiftDraft[];
  remark: string;
  longRemark: string;
}

type SetDraft = Record<'reps' | 'weight', string>;
type LiftDraft = Record<'lift' | 'sets' | 'reps' | 'weight', string> & { each: SetDraft[] };

interface ScreenDraft {
  color: string;
  kind: string;
}

const screenFields: readonly FormField<ScreenDraft>[] = [
  {
    kind: 'color',
    key: 'color',
    label: 'Color',
    swatches: personColours.slice(0, 4).map((one) => one.value),
    taken: [{ color: personColours[0].value, name: 'Alex' }],
  },
  {
    kind: 'select',
    key: 'kind',
    label: 'What it is',
    isBig: true,
    options: [
      { value: 'wall', label: 'Wall or tablet', icon: IconDeviceDesktop },
      { value: 'browser', label: 'Phone', icon: IconDeviceMobile },
    ],
  },
];

const setupSteps = ['Code', 'Household', 'You', 'Family', 'This screen'];

const plantFields: readonly FormField<PlantDraft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
  { kind: 'select', key: 'room', label: 'Room', options: ['Kitchen', 'Porch', 'Office'] },
  { kind: 'number', key: 'dryAfterDays', label: 'Water every so many days', min: 1, max: 30 },
  { kind: 'switch', key: 'isIndoors', label: 'Lives indoors' },
  { kind: 'people', key: 'waterers', label: 'Who waters it', people: samplePeople },
  { kind: 'date', key: 'day', label: 'Last watered', isRequired: true },
  {
    kind: 'repeat',
    key: 'repeat',
    label: 'How often',
    start: (draft) => draft.day,
    isAnyDay: true,
  },
  { kind: 'time', key: 'at', label: 'Usually at' },
  {
    kind: 'choices',
    key: 'care',
    label: 'What it needs',
    description: 'Any number of them.',
    options: [
      { value: 'mist', label: 'Misting' },
      { value: 'feed', label: 'Feed in spring', group: 'Through the year' },
      { value: 'repot', label: 'Repot every other year', group: 'Through the year' },
      { value: 'sun', label: 'Full sun', group: 'Where it sits' },
      { value: 'shade', label: 'Out of the afternoon sun', group: 'Where it sits' },
      { value: 'warm', label: 'Inside below 5°', group: 'Through the year' },
    ],
  },
  {
    kind: 'group',
    key: 'jobs',
    label: 'Care jobs',
    description: 'Done on the days before it is watered.',
    rowName: 'job',
    addLabel: 'Add a job',
    blank: { what: '', days: '0' },
    max: 4,
    maxNote: 'Four jobs at most',
    fields: [
      { kind: 'text', key: 'what', label: 'What to do', isRequired: true },
      { kind: 'select', key: 'days', label: 'Days before', options: ['0', '1', '2', '3'] },
    ],
  },
  {
    kind: 'group',
    key: 'lifts',
    label: 'Lifts',
    description: 'Numbers may be left empty. A weight is typed in pounds and held in tenths.',
    rowName: 'lift',
    addLabel: 'Add a lift',
    blank: { lift: '', sets: '', reps: '', weight: '', each: [] },
    note: (row) => (row.lift === 'Squat' ? 'Last 5 x 5 at 245' : undefined),
    max: 3,
    maxNote: 'Three lifts at most',
    fields: [
      {
        kind: 'select',
        key: 'lift',
        label: 'Lift',
        description: 'Pick one, or type a new one.',
        options: ['Squat', 'Deadlift', 'Bench press'],
        isOpenEnded: true,
        maxLength: 30,
      },
      { kind: 'amount', key: 'sets', label: 'Sets', min: 1, max: 20 },
      { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
      {
        kind: 'amount',
        key: 'weight',
        label: 'Weight',
        min: 0,
        max: 1000,
        unit: 'lb',
        scale: 10,
        zeroLabel: 'Body',
      },
      {
        kind: 'figure',
        key: 'total',
        label: 'Total reps',
        value: (row) =>
          row.sets === '' || row.reps === ''
            ? undefined
            : String(Number(row.sets) * Number(row.reps)),
      },
      {
        kind: 'sets',
        key: 'each',
        label: 'Each set',
        rowName: 'set',
        addLabel: 'Add a set',
        closeLabel: 'Same every set',
        max: 20,
        maxNote: 'Twenty sets at most',
        blank: { reps: '', weight: '' },
        starts: (row) =>
          Array.from({ length: Number(row.sets) || 0 }, () => ({
            reps: row.reps,
            weight: row.weight,
          })),
        fields: [
          { kind: 'amount', key: 'reps', label: 'Reps', min: 1, max: 99 },
          {
            kind: 'amount',
            key: 'weight',
            label: 'Weight',
            min: 0,
            max: 1000,
            unit: 'lb',
            scale: 10,
          },
        ],
      },
    ],
  },
  {
    kind: 'text',
    key: 'remark',
    label: 'Locked note',
    description: 'A parent set this. It is shown and cannot be typed in.',
    isDisabled: true,
  },
  {
    kind: 'textarea',
    key: 'longRemark',
    label: 'Locked longer note',
    isDisabled: true,
    maxLength: 200,
  },
];
const [alex, jo, fi, wren] = samplePeople;

// The made-up family the list specimen is drawn for, in the sample colors.
const listFamily = [
  { name: 'Alex', color: alex.color },
  { name: 'Jo', color: jo.color },
  { name: 'Fi', color: fi.color },
  { name: 'Wren', color: wren.color },
] as const;
// The made-up family the dock is drawn for, as nobody here, Fi here by their
// face, and Alex here acting for Fi.
const dockFamily = [
  { id: 1, name: 'Alex', color: alex.color, left: 0 },
  { id: 2, name: 'Jo', color: jo.color, left: 1 },
  { id: 3, name: 'Fi', color: fi.color, left: 2 },
  { id: 4, name: 'Wren', color: wren.color, left: 0 },
] as const;
const dockHere = [{}, { personId: 3 }, { personId: 1, actingForId: 3 }] as const;
const listHeadings = ['Kitchen', 'Garden', 'Garage', 'Bedrooms', 'Outside'] as const;
const listWords = ['Due Friday', 'Every week', 'Started Monday', 'Half done'] as const;
const listGroups = listHeadings.map((heading, group) => ({
  heading,
  ...(group === 0 && { href: '/design' }),
  rows: Array.from({ length: 8 }, (_, index) => {
    const number = group * 8 + index + 1;
    return {
      id: `design.thing.${String(number)}`,
      name: `Thing ${String(number)}`,
      people: [listFamily[(group + index) % listFamily.length] ?? listFamily[0]],
      words: listWords[index % listWords.length] ?? '',
      ...(index === 2 && { badge: { tone: 'attention' as const, label: 'Late' } }),
      ...(index === 5 && { badge: { tone: 'good' as const, label: 'Done' } }),
    };
  }),
}));

/*
Made-up data for the progress specimens below. The names are the sample family's.
*/
const sampleBackfilledMarks = [
  { label: 'M', state: 'done' },
  { label: 'T', state: 'caughtUp' },
  { label: 'W', state: 'skipped' },
  { label: 'T', state: 'leftOut' },
  { label: 'F', state: 'missed' },
  { label: 'S', state: 'now' },
  { label: 'S', state: 'open' },
] as const;

function longLadderState(index: number) {
  if (index < 9) return 'done' as const;
  return index === 9 ? ('now' as const) : ('open' as const);
}

const sampleLongLadder = Array.from({ length: 24 }, (_, index) => ({
  label: `Wk ${String(index + 1)}`,
  height: index + 4,
  state: longLadderState(index),
}));

const dotDays = [
  '2026-11-23',
  '2026-11-26',
  '2026-11-30',
  '2026-12-03',
  '2026-12-07',
  '2026-12-10',
  '2026-12-14',
  '2026-12-17',
];

const sampleTrendValues = [
  { on: '2026-09-01', value: 0 },
  { on: '2026-10-01', value: 2 },
  { on: '2026-11-01', value: 4 },
  { on: '2026-12-01', value: 9 },
];

const sampleTrendDue = [
  { on: '2026-09-01', value: 3 },
  { on: '2026-10-01', value: 6 },
  { on: '2026-11-01', value: 9 },
  { on: '2026-12-01', value: 12 },
];

const sampleTrendPercent = [
  { label: 'Sep', value: 10 },
  { label: 'Oct', value: 28 },
  { label: 'Nov', value: 44 },
  { label: 'Dec', value: 61 },
];

const sampleSteps = [
  { id: 1, label: 'Pick a date with Jo', state: 'done' },
  { id: 2, label: 'Ask Alex to book the hall', state: 'next', note: 'by Sat, Dec 20' },
  { id: 3, label: 'Send the invites', state: 'open' },
  { id: 4, label: 'Order the cake', state: 'open' },
  { id: 5, label: 'Hang the banner', state: 'open' },
  { id: 6, label: 'Ask Wren to make a playlist', state: 'open' },
] as const;

/**
The design system: every part the wall is built from, what it is for and how
it is used. Screens are assembled from these and nothing else. Presets are
chosen in Admin, so here one is picked with `?preset=christmas`.
*/
export function DesignPage() {
  const { nav } = useRegistry();
  const [search] = useSearchParams();
  const preset = presets.find((candidate) => candidate.key === search.get('preset')) ?? presets[0];
  const [done, setDone] = useState<Record<string, boolean>>({ bed: true });
  const [view, setView] = useState('week');
  const [openRow, setOpenRow] = useState<string>();
  const [narrowedTo, setNarrowedTo] = useState<Record<string, string | string[]>>({
    q: '',
    aisle: ['Fridge'],
    shop: '',
  });
  const [isBarOn, setBarOn] = useState(false);
  const [screen, setScreen] = useState<ScreenDraft>({
    color: personColours[1].value,
    kind: 'wall',
  });
  const [plant, setPlant] = useState<PlantDraft>({
    name: '',
    room: 'Kitchen',
    dryAfterDays: 3,
    isIndoors: true,
    waterers: [],
    day: '2026-12-20',
    repeat: null,
    at: '',
    care: [],
    jobs: [{ what: 'Fill the can', days: '1' }],
    lifts: [{ lift: 'Squat', sets: '5', reps: '5', weight: '2500', each: [] }],
    remark: 'Water on Mondays',
    longRemark: 'Kept as it was.',
  });
  const [turn, setTurn] = useState(0);
  if (!preset) return null;

  const toggle = (id: string, isDone: boolean) => {
    setDone((previous) => ({ ...previous, [id]: isDone }));
  };
  const todos = sampleTodos.map((todo) => ({ ...todo, isDone: done[todo.id] ?? false }));

  return (
    <ThemedMantine surface={preset}>
      <Stack p="xl" gap="xl">
        <Group justify="space-between" align="center">
          <Stack gap={0}>
            <Title order={2}>Design system</Title>
            <Text tone="quiet">
              The parts every wall screen is built from, and when to use each.
            </Text>
            <TextLink component={Link} to="/design/widgets">
              Try the widgets on a board
            </TextLink>
          </Stack>
          <SchemeToggle />
        </Group>

        <Tile label="Header" tone="quiet">
          <Specimen
            name="WallHeader"
            use="The top of every wall screen: clock, date, and two or three pills for the weather and what is different today. Coral is the one thing that needs attention. A seasonal preset adds its greeting and decoration here only."
          >
            <WallHeader
              time="10:05"
              date="Monday, December 14"
              pills={[
                { id: 'weather', label: '34° · snow after 4', icon: <Icon of={IconSnowflake} /> },
                { id: 'away', label: 'Alex away Wed and Thu' },
                { id: 'ahead', label: 'Start the crock pot by 9', isUrgent: true },
              ]}
            />
          </Specimen>
        </Tile>

        <Grid gap="xl">
          <Grid.Col span={{ base: 12, lg: 3 }}>
            <Specimen
              name="DinnerBlock"
              use="Tonight's dinner on Today and Meals. The dark block: the one thing everyone asks about."
            >
              <DinnerBlock
                title="Chicken fajitas"
                facts={['30 minutes', 'Start at 5:30']}
                cook={jo}
                onRecipe={() => undefined}
              />
            </Specimen>
          </Grid.Col>
          <Grid.Col span={{ base: 12, lg: 9 }}>
            <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="xl">
              <Specimen
                name="MealWeek"
                use="The week's dinners on Today and Meals: one line a day with just the name, tonight in yellow. Things to do ahead go in the calendar."
              >
                <MealWeek days={sampleWeek} onPlan={() => undefined} />
              </Specimen>
              <Specimen
                name="MealCard"
                use="One day's dinner on the Meals screen. With a picture, without one (a drawn tile stands in), and an empty day that offers to pick."
              >
                <SimpleGrid cols={3} spacing="md">
                  <MealCard
                    day="Mon 14"
                    isToday
                    meal={{
                      title: 'Chicken fajitas',
                      photo: fajitas,
                      sides: ['rice', 'guacamole'],
                      note: '30 minutes',
                      serveTime: '17:30',
                      prep: [{ note: 'Thaw the chicken', isDone: false }],
                      toBuy: { count: 1, firstName: 'limes' },
                    }}
                    onOpen={() => undefined}
                    onPrepToggle={() => undefined}
                  />
                  <MealCard day="Thu 17" meal={{ title: 'Leftovers', note: 'Nothing to cook' }} />
                  <MealCard day="Sun 20" onPick={() => undefined} />
                </SimpleGrid>
              </Specimen>
              <Specimen
                name="TaskListBlock, get ahead"
                use="Prep for a coming day, on the family yellow."
              >
                <TaskListBlock
                  kind="get-ahead"
                  tasks={[
                    {
                      id: 'thaw',
                      title: 'Thaw the pork',
                      detail: "For tomorrow's pulled pork",
                      isDone: done['thaw'] ?? false,
                    },
                    {
                      id: 'buns',
                      title: 'Buy buns',
                      detail: 'For Saturday',
                      isDone: done['buns'] ?? false,
                    },
                  ]}
                  onToggle={toggle}
                />
              </Specimen>
              <Specimen
                name="TaskListBlock, up for grabs"
                use="Jobs nobody owns. Ticking one asks who did it, and they take the stars."
              >
                <TaskListBlock
                  kind="grabs"
                  tasks={[
                    {
                      id: 'grab-bins',
                      title: 'Take out the bins',
                      stars: 2,
                      isDone: done['grab-bins'] ?? false,
                    },
                    {
                      id: 'grab-dish',
                      title: 'Empty the dishwasher',
                      stars: 1,
                      isDone: done['grab-dish'] ?? false,
                    },
                  ]}
                  onToggle={toggle}
                />
              </Specimen>
            </SimpleGrid>
          </Grid.Col>
        </Grid>

        <Tile label="Who is it?" tone="quiet">
          <Specimen
            name="FacePicker"
            use="Big faces to tap: who did an up-for-grabs job, and who you are before a PIN."
          >
            <FacePicker people={samplePeople} onPick={() => undefined} />
          </Specimen>
        </Tile>

        <Tile label="Calendar" isRaised>
          <Specimen
            name="DaySchedule"
            use="Everyone's day on Today, a column each with the clock running down. A chip is exactly as tall as the event is long."
          >
            <Box h="60vh">
              <DaySchedule
                date="2026-12-14"
                people={sampleTimeline}
                fromHour={7}
                toHour={21}
                now={10 * 60 + 5}
              />
            </Box>
          </Specimen>
          <Specimen
            name="WeekAhead"
            use="The weather and the week together, on Today: what it is like now, then seven days with each day's forecast and what is on. Anything lasting whole days, like someone away, is a bar across them."
          >
            <WeekAhead now={sampleNow} days={sampleAheadDays} spans={sampleSpans} />
          </Specimen>
          <Specimen
            name="WeekStrip"
            use="The week ahead with each night's dinner, on Today, Calendar and Meals. Today is yellow. Coral means do something ahead."
          >
            <WeekStrip days={sampleWeek} />
          </Specimen>
          <Specimen
            name="MonthGrid"
            use="The month view on Calendar: every day the same size, events as plain lines with a dot for each person (one yellow dot for the whole family), dates that matter in a pale band at the top of the day."
          >
            <MonthGrid month="2026-12-14" today="2026-12-14" lines={sampleMonthEvents} />
          </Specimen>
          <Specimen
            name="DaySquares"
            use="Days as squares, Monday first, darker for a bigger day. Past days are shaded, days to come are thin marks, today is ringed. A month or a week; the legend is optional. The year span is a goal's year, each window in the look of how it went, with an optional key. The caller says what the picture means and gives the words."
          >
            <DaySquares
              month={'2026-12-01'}
              passedDays={14}
              today={14}
              levels={[0, 1, 0, 2, 4, 1, 0, 0, 3, 1, 2, 0, 1, 2]}
              label="Activity on each day of December"
              legend={{ less: 'Less', more: 'More' }}
            />
            <DaySquares
              span="year"
              marks={sampleYearSquares}
              label="40 done, 3 missed, 5 skipped or away"
              words={{
                done: 'Done',
                missed: 'Missed',
                streak_ended: 'Streak ended',
                skipped: 'Skipped',
                away: 'Time away',
                not_yet: 'Not yet',
                before_start: 'Before it began',
              }}
              legend={[
                { mark: 'done', title: 'Done' },
                { mark: 'done', isStreak: true, title: 'In a row' },
                { mark: 'missed', title: 'Missed' },
                { mark: 'skipped', title: 'Skipped' },
                { mark: 'away', title: 'Time away' },
              ]}
            />
          </Specimen>
        </Tile>

        <SimpleGrid cols={{ base: 1, lg: 2 }} spacing="xl">
          <Tile label="To-dos">
            <Specimen
              name="TickRow"
              use="One thing to do, in every list. The whole row is the button."
            >
              <TickRow
                label="Feed the dogs"
                isDone={false}
                onChange={() => undefined}
                isLocked
                lockedNote="Fi's job"
              />
              <TickRow
                label="Take out the bins"
                isDone={done['bins'] ?? false}
                onChange={(isDone) => {
                  toggle('bins', isDone);
                }}
              />
              <TickRow
                label="Long run, 8 miles"
                detail="Saturday"
                isDone={done['run'] ?? false}
                onChange={(isDone) => {
                  toggle('run', isDone);
                }}
                color={jo.color}
                aside={<Badge tone="family">Weekly</Badge>}
              />
            </Specimen>
            <Specimen
              name="RowList"
              use="The rows of a list tile: a name, a detail, a value at the end, and '+N more' when the tile is too small for them all. rowsForSize says how many fit; countOf says '1 transaction' or '3 transactions'."
            >
              <RowList label="Pots" total={5}>
                {['Holiday', 'Car'].slice(0, rowsForSize('2x1', [3, 7, 11])).map((name, index) => (
                  <ListRow
                    key={name}
                    name={name}
                    detail={countOf(index + 1, 'transaction')}
                    value={<Badge tone="plain">{index === 0 ? '50%' : '80%'}</Badge>}
                  />
                ))}
              </RowList>
            </Specimen>
            <Specimen
              name="FitList, posters"
              use="Cards of a 2:3 picture (cardWidth='poster') fill the tile: each picture as tall as its row allows, its width following, whole rows across, and '+N more' as the last cell. The cells share the width. A one-row tile shows a strip of posters, never a bare count. Each card is a FitCard: its picture, a FitPoster, over its words, or beside them when the cell is twice a picture wide or more."
            >
              <SimpleGrid cols={{ base: 1, md: 2 }}>
                {[
                  { label: 'One row', height: 300 },
                  { label: 'Two rows', height: 560 },
                  { label: 'Words beside', height: 220 },
                ].map(({ label, height }) => (
                  <Tile key={label} label={label} h={height}>
                    <FitList
                      label={label}
                      noun="films"
                      items={madeUpFilms}
                      keyOf={(film) => film}
                      isCards
                      cardWidth="poster"
                    >
                      {(film) => (
                        <FitCard
                          picture={
                            <FitPoster>
                              <Panel kind="surface" radius="md" />
                            </FitPoster>
                          }
                        >
                          <Text kind="strong" lineClamp={2}>
                            {film}
                          </Text>
                        </FitCard>
                      )}
                    </FitList>
                  </Tile>
                ))}
              </SimpleGrid>
            </Specimen>
            <Specimen
              name="CategoryBars"
              use="Named bars showing how much of a limit is used: red at or over 100, orange from the close threshold (85 unless set), the normal color otherwise. An amount shows only for a row that has one."
            >
              <CategoryBars
                label="Limits"
                categories={[
                  { id: 'a', name: 'Alpha', percent: 40, amount: '40 of 100' },
                  { id: 'b', name: 'Beta', percent: 90, amount: '90 of 100' },
                  { id: 'c', name: 'Gamma', percent: 120, amount: '120 of 100' },
                ]}
              />
            </Specimen>
            <Specimen
              name="TickRow, large"
              use="Only on a child's own dashboard, where each job is a big target for small hands."
            >
              <TickRow
                size="lg"
                label="Feed the dogs"
                isDone={done['dogs'] ?? false}
                onChange={(isDone) => {
                  toggle('dogs', isDone);
                }}
                color={fi.color}
              />
            </Specimen>
            <Specimen
              name="PersonCard"
              use="One person's corner of Today: what is left for them and one goal, on their color."
            >
              <PersonCard
                name={fi.name}
                color={fi.color}
                todos={todos}
                onToggle={toggle}
                goal="Read 20 books · 12 done"
                goalDrawing={<Segments total={20} filled={12} label="Read 20 books" size="sm" />}
              />
            </Specimen>
          </Tile>

          <Tile label="Progress">
            <Specimen
              name="Segments"
              use="Reach a number you can count: one box per book, run or week."
            >
              <Segments total={20} filled={12} label="Read 20 books" />
              <Segments total={3} filled={1} label="Move 3 a week" color={alex.color} size="lg" />
            </Specimen>
            <Specimen
              name="Barbell"
              use="One side of a loaded bar: the plates heaviest first, painted by weight, the weight printed where it fits, the bar's weight on the sleeve, and one line of what is on it. The server works out the plates."
            >
              <Barbell plates={[45, 10, 2.5]} bar={45} unit="lb" />
              <Barbell plates={[20, 1.25]} bar={20} unit="kg" />
              <Barbell plates={[]} bar={45} unit="lb" />
              <NumbersHiddenContext value={true}>
                <Barbell plates={[45, 10, 2.5]} bar={45} unit="lb" />
              </NumbersHiddenContext>
            </Specimen>
            <Specimen
              name="DotLine"
              use="The last few values of one number as dots, the last two written, and the next one dashed ahead: a lift's last sessions and today's load."
            >
              <Box h="9em" w="24em" style={{ display: 'flex' }}>
                <DotLine
                  values={dotDays.map((on, place) => ({ on, value: 210 + place * 5 }))}
                  next={250}
                  format={(value) => `${String(value)} lb`}
                  label="Squat"
                />
              </Box>
              <Box h="9em" w="24em" style={{ display: 'flex' }}>
                <DotLine
                  values={[]}
                  next={45}
                  format={(value) => `${String(value)} lb`}
                  label="Bench press"
                />
              </Box>
              <NumbersHiddenContext value={true}>
                <Box h="9em" w="24em" style={{ display: 'flex' }}>
                  <DotLine
                    values={dotDays.map((on, place) => ({ on, value: 210 + place * 5 }))}
                    next={250}
                    format={(value) => `${String(value)} lb`}
                    label="Squat"
                  />
                </Box>
              </NumbersHiddenContext>
            </Specimen>
            <Specimen
              name="ValueBars"
              use="A short history of one number, oldest first, the latest in the active color: a lift's weight over its last five sessions. A zero stands on the floor. Words go under the bars and amounts over the ones that matter."
            >
              <ValueBars
                values={[225, 230, 235, 240, 245]}
                label="Squat, last five"
                unit="pounds"
              />
              <ValueBars values={[245]} label="Deadlift, last one" unit="pounds" />
              <ValueBars values={[0, 30, 45]} label="Plank, last three" unit="seconds" />
              <ValueBars
                values={[640, 820, 590, 700, 810, 750]}
                label="Saved each month"
                unit="dollars"
                labels={['Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']}
                marks={[undefined, '$820', undefined, undefined, undefined, '$750']}
              />
              <NumbersHiddenContext value={true}>
                <ValueBars
                  values={[225, 230, 235, 240, 245]}
                  label="Squat, last five"
                  unit="pounds"
                />
              </NumbersHiddenContext>
            </Specimen>
            <Specimen
              name="CountStrip"
              use="Several counts of one thing by how they stand: jobs done, late and to do. A count of zero is left out. Its digits hide with the screen's numbers; the shares stay."
            >
              <CountStrip label="Jobs this week" counts={jobCounts} />
              <NumbersHiddenContext value={true}>
                <CountStrip label="Jobs this week" counts={jobCounts} />
              </NumbersHiddenContext>
            </Specimen>
            <Specimen
              name="PaceBar"
              use="Reach a number or stay under a limit. The tick is where on pace would be. Never shows an amount."
            >
              <Group justify="space-between">
                <Text kind="strong">Summer camp fund</Text>
                <Badge tone="family">Needs a push</Badge>
              </Group>
              <PaceBar value={42} pace={48} label="Summer camp fund" />
              <Group justify="space-between">
                <Text kind="strong">Eating out this month</Text>
                <Badge tone="attention">Limit reached</Badge>
              </Group>
              <PaceBar value={100} pace={45} label="Eating out this month" color="coral" />
              <BigNumber big="71%" small="used" layout="beside" />
              <PaceBar
                weight="band"
                value={71}
                marks={[{ at: 84 }]}
                label="Budget 71 percent used, 84 percent of the month gone"
              />
            </Specimen>
            <Specimen
              name="MarkRow"
              use="Keep a rhythm: a box per day or month, filled when it happened, coral when it was missed."
            >
              <MarkRow marks={sampleWeekMarks} label="Workouts this week" color={alex.color} />
              <MarkRow marks={sampleYearMarks} label="Date nights this year" />
              <MarkRow marks={sampleBackfilledMarks} label="Piano practice, by week" />
            </Specimen>
            <Specimen
              name="Ladder"
              use="Follow a plan: steps that climb to a finish. The dark step is this week."
            >
              <Ladder steps={sampleLadder} label="Half marathon training" color={jo.color} />
              <Ladder steps={sampleLongLadder} label="Spring training" window={8} />
            </Specimen>
            <Specimen
              name="Trend"
              use="How a number has moved. In its own unit, with a stepped line for what had come due."
            >
              <Trend
                values={sampleTrendValues}
                due={sampleTrendDue}
                label="Books read"
                format={(value) => `${String(value)} books`}
                isDetailed
              />
              <Trend points={sampleTrendPercent} label="Saving for the trip" />
            </Specimen>
            <Specimen
              name="StepList"
              use="The steps of a plan in order, the next one stood out. It only shows; a caller adds a tick."
            >
              <StepList steps={sampleSteps} label="Plan Fi's party" limit={3} />
            </Specimen>
            <Specimen name="Countdown" use="Look forward to something.">
              <Countdown count={11} unit="sleeps" until="until Christmas" />
            </Specimen>
            <Specimen
              name="StarRow"
              use="The family star bank on Chores. Each star is the color of whoever earned it."
            >
              <StarRow earned={sampleStars} total={20} />
            </Specimen>
          </Tile>
        </SimpleGrid>

        <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="xl">
          <Tile label="Emphasis">
            <Specimen
              name="Tile count and TileGrid"
              use="The coral count on a tile's corner means things in it still need doing: groceries to buy, jobs left, dinners to plan. In a TileGrid each tile says its own shape: square, wide, tall, large or full."
            >
              <TileGrid>
                <Tile size="2x2" tone="dark" label="Large" count={toBuySample} countLabel="to buy">
                  <Title order={3}>Two by two, with 2 to do</Title>
                </Tile>
                <Tile size="1x1" label="Square">
                  <Text>One cell</Text>
                </Tile>
                <Tile
                  size="1x2"
                  label="Tall"
                  color={wren.color}
                  count={jobsSample}
                  countLabel="jobs left"
                >
                  <Text>Two cells high</Text>
                </Tile>
                <Tile size="1x1" tone="sun" label="Square">
                  <Text>One cell</Text>
                </Tile>
                <Tile size="2x1" tone="quiet" label="Wide">
                  <Text>Two cells across</Text>
                </Tile>
                <Tile size="6x1" tone="empty" label="Full">
                  <Text>The whole row</Text>
                </Tile>
              </TileGrid>
            </Specimen>
            <Specimen
              name="Tile"
              use="The container every area of a screen sits in. It owns the outline, the background, the shape and the count. Raised (the shadow) is for the one or two things to see first; plain is outlined; quiet has no outline."
            >
              <Tile isRaised>
                <Text kind="strong">Raised: the thing to see first</Text>
              </Tile>
              <Tile>
                <Text kind="strong">Plain: most tiles</Text>
              </Tile>
              <Tile tone="quiet">
                <Text kind="strong">Quiet: supporting detail</Text>
              </Tile>
            </Specimen>
          </Tile>
          <Tile label="Color">
            <Specimen
              name="Tile tones"
              use="Dark is for the single most important thing on a screen. Yellow means the whole family. A person's color means that person. Coral only ever means needs attention."
            >
              <Tile tone="dark">
                <Title order={3}>Dinner tonight</Title>
              </Tile>
              <Tile tone="sun">
                <Title order={4}>Whole family</Title>
              </Tile>
              <Tile color={wren.color}>
                <Title order={4}>Wren</Title>
              </Tile>
              <Panel kind="dashed" p="lg">
                <Text tone="quiet" ta="center">
                  Dashed: nothing here yet
                </Text>
              </Panel>
            </Specimen>
          </Tile>
          <Tile label="Type">
            <Specimen
              name="Title"
              use="Five headings; nothing in between. The order is the heading's place in the page. Heading 1 is the clock and big numbers."
            >
              {headingOrders.map((order) => (
                <Title key={order} order={order}>
                  Heading {order}
                </Title>
              ))}
            </Specimen>
            <Specimen
              name="Text"
              use="Five sizes. Say how heavy with kind (body, strong, label) and how loud with tone (plain, quiet, attention); never a color or a weight."
            >
              {textSizes.map((size) => (
                <Text key={size} size={size}>
                  Text {size}: feed the dogs
                </Text>
              ))}
              <Text kind="strong">Strong: feed the dogs</Text>
              <Text size="sm" tone="quiet">
                Quiet and small: a note under something
              </Text>
              <Text kind="strong" tone="attention">
                Attention: 2 of 5 at their limit
              </Text>
              <Text kind="label">Tile label</Text>
            </Specimen>
            <Specimen
              name="Panel"
              use="A box inside a tile or a page. Say what it is with kind: lane for one among several, accent or surface for the one that is on, dashed for an empty place, urgent when it needs someone now, outlined on a page with no tiles."
            >
              <SimpleGrid cols={2} spacing="sm">
                {panelKinds.map((kind) => (
                  <Panel key={kind} kind={kind} p="md">
                    <Text kind="strong">{kind}</Text>
                  </Panel>
                ))}
              </SimpleGrid>
            </Specimen>
          </Tile>
        </SimpleGrid>

        <Tile label="Rewards">
          <Grid gap="xl">
            <Grid.Col span={{ base: 12, lg: 4 }}>
              <Specimen
                name="StarBank"
                use="The family's stars on Chores: how many, who earned them, how far the next reward is."
              >
                <StarBank earned={sampleStars} target={12} reward="a spin of the wheel" />
              </Specimen>
            </Grid.Col>
            <Grid.Col span={{ base: 12, lg: 4 }}>
              <Specimen
                name="RewardTile"
                use="One thing stars can buy. The button only appears when there are enough stars."
              >
                <SimpleGrid cols={2} spacing="md">
                  <RewardTile
                    title="Pick the movie"
                    detail="Friday night, you choose"
                    cost={6}
                    starsToGo={0}
                    lastGot="Last got Friday, Jo chose"
                    onRedeem={() => undefined}
                  />
                  <RewardTile
                    title="Ice cream trip"
                    detail="Everyone goes"
                    cost={15}
                    starsToGo={7}
                    onRedeem={() => undefined}
                  />
                </SimpleGrid>
              </Specimen>
            </Grid.Col>
            <Grid.Col span={{ base: 12, lg: 4 }}>
              <Specimen
                name="SpinWheel"
                use="The reward wheel. The server picks the prize; the wheel eases round to it."
              >
                <SpinWheel
                  prizes={samplePrizes}
                  turn={turn}
                  onSpin={() => {
                    setTurn((previous) => previous + 1080 + 45);
                  }}
                />
              </Specimen>
            </Grid.Col>
          </Grid>
        </Tile>

        <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="xl">
          <Tile label="Getting around">
            <Specimen
              name="PageBar"
              use="The top of an inner screen: the way back, where you are, and one main action."
            >
              <PageBar
                title="Goals"
                onBack={() => undefined}
                actions={<Button kind="family">Add a goal</Button>}
              />
            </Specimen>
            <Specimen
              name="ViewSwitcher and PeriodNav"
              use="The top of a page that shows one period in more than one way: choose Today, Week or Month, say which period it is, and step back, to today or forward. The page holds the chosen view and the date."
            >
              <PageBar
                title="Calendar"
                controls={
                  <>
                    <ViewSwitcher
                      label="Calendar view"
                      options={[
                        { value: 'today', label: 'Today' },
                        { value: 'week', label: 'Week' },
                        { value: 'month', label: 'Month' },
                      ]}
                      value={view}
                      onChange={setView}
                    />
                    <PeriodLabel>December 2026</PeriodLabel>
                  </>
                }
                actions={
                  <PeriodNav
                    backLabel={`Previous ${view}`}
                    forwardLabel={`Next ${view}`}
                    onBack={() => undefined}
                    onToday={() => undefined}
                    onForward={() => undefined}
                  />
                }
              />
            </Specimen>
            <Specimen
              name="ComingUp"
              use="The next three days on Today, under dinner. The whole week lives on Calendar."
            >
              <ComingUp days={sampleWeek.slice(1, 4)} />
            </Specimen>
          </Tile>
          <Tile label="Unlocking">
            <Specimen
              name="PinPad"
              use="A parent PIN, after tapping your face. Only how many digits are typed is shown."
            >
              <PinPad onComplete={() => undefined} />
            </Specimen>
            <Specimen
              name="MoreForParents"
              use="One quiet line at the foot of a list when something was left out for this reader. It says there is more, never how much or what."
            >
              <MoreForParents onAsk={() => undefined} />
            </Specimen>
          </Tile>
          <Tile label="When there is nothing to show">
            <Specimen
              name="Notice"
              use="Empty, loading, broken or not connected: always a plain sentence, never a blank space."
            >
              <Notice
                kind="empty"
                title="No goals yet"
                detail="Add the first one at the Sunday reset."
              />
              <Notice
                kind="error"
                title="Could not load the calendar"
                detail="Showing what we had at 9:40."
                action={<Button kind="quiet">Try again</Button>}
              />
              <Notice
                kind="not-connected"
                title="Movies are not connected yet"
                detail="A parent can connect it in Admin."
              />
              <Notice kind="loading" title="Getting the weather" />
            </Specimen>
          </Tile>
        </SimpleGrid>

        <Tile label="Controls and people">
          <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="xl">
            <Specimen
              name="Button"
              use="Say what it is for with kind: primary is the main action, family is something we do together, quiet is everything else, soft sits beside a row, danger removes something. Small in a row or list, medium by default, large for the main action on a screen."
            >
              <Group gap="sm">
                <Button size="sm">Recipe</Button>
                <Button>Sunday reset</Button>
                <Button size="lg">Spin the wheel</Button>
              </Group>
              <Group gap="sm">
                <Button>Sunday reset</Button>
                <Button kind="family">Add a goal</Button>
                <Button kind="quiet">Our year</Button>
              </Group>
              <Group gap="sm">
                <Button kind="soft">Show it now</Button>
                <Button kind="soft-danger">Revoke</Button>
                <Button kind="danger">Yes, revoke it</Button>
              </Group>
            </Specimen>
            <Specimen
              name="Badge"
              use="A status or a count, never a button. Say what it means with tone: strong, plain, family, good, attention, urgent; or a person's color when it is about them. Small inside a row, medium on a card, large in the header."
            >
              <Group gap="sm">
                <Badge size="sm">2 left</Badge>
                <Badge>2 left</Badge>
                <Badge size="lg">2 left</Badge>
              </Group>
              <Group gap="sm">
                <Badge tone="plain">On track</Badge>
                <Badge tone="family">Needs a push</Badge>
                <Badge tone="attention">Behind</Badge>
                <Badge tone="good">Done</Badge>
                <Badge tone="urgent">Urgent</Badge>
                <Badge personColor={jo.color}>Jo</Badge>
              </Group>
            </Specimen>
            <Specimen
              name="Icon"
              use="Every icon, drawn one way: five sizes, one weight of line, and a tone that says what state it is in. quiet is there and not in use, active is on, disabled cannot be used."
            >
              <Group gap="lg" align="flex-end">
                {(['xs', 'sm', 'md', 'lg', 'xl'] as const).map((size) => (
                  <Stack key={size} gap="xs" align="center">
                    <Icon of={IconPencil} size={size} />
                    <Text size="xs" tone="quiet">
                      {size}
                    </Text>
                  </Stack>
                ))}
              </Group>
              <Group gap="lg">
                {(['quiet', 'active', 'disabled', 'attention'] as const).map((tone) => (
                  <Stack key={tone} gap="xs" align="center">
                    <Icon of={IconLock} tone={tone} />
                    <Text size="xs" tone="quiet">
                      {tone}
                    </Text>
                  </Stack>
                ))}
              </Group>
            </Specimen>
            <Specimen
              name="IconButton"
              use="A button that is only an icon. It always has a label for someone who cannot see the icon. quiet for a control, soft beside a row, soft-danger to remove, ghost for a tool on a tile, primary for the one that is on. A soft one is gray at rest, the accent when it is on, and fainter when it cannot be used."
            >
              <Group gap="sm">
                <IconButton kind="primary" icon={IconPlus} label="Pause the kitchen" />
                <IconButton icon={IconPlus} label="One more milk" />
                <IconButton kind="soft" icon={IconPencil} label="Edit Winnie" />
                <IconButton kind="soft-danger" icon={IconTrash} label="Remove Winnie" />
                <IconButton kind="ghost" icon={IconPlus} label="Settings for dinner" />
                <IconButton kind="float" icon={IconPencil} label="Settings for the note" />
                <IconButton kind="float-danger" icon={IconTrash} label="Remove the note" />
              </Group>
              <Group gap="lg">
                <Group gap="xs">
                  <IconButton kind="soft" icon={IconPencil} label="Edit Fi" />
                  <Text size="xs" tone="quiet">
                    at rest
                  </Text>
                </Group>
                <Group gap="xs">
                  <IconButton kind="soft" icon={IconPencil} label="Only mine" isActive />
                  <Text size="xs" tone="quiet">
                    on
                  </Text>
                </Group>
                <Group gap="xs">
                  <IconButton kind="soft" icon={IconPencil} label="Edit Jo" disabled />
                  <Text size="xs" tone="quiet">
                    disabled
                  </Text>
                </Group>
                <Group gap="xs">
                  <IconButton kind="soft" size="sm" icon={IconPencil} label="Edit, small" />
                  <IconButton kind="soft" size="md" icon={IconPencil} label="Edit, medium" />
                  <IconButton kind="soft" size="lg" icon={IconPencil} label="Edit, large" />
                  <Text size="xs" tone="quiet">
                    sm, md, lg
                  </Text>
                </Group>
              </Group>
            </Specimen>
            <Specimen
              name="TextLink"
              use="Words that go somewhere. A whole box that goes somewhere is a Panel with the same props."
            >
              <Stack gap="xs" align="flex-start">
                <TextLink href="#top">Back to the top</TextLink>
                <TextLink href="#top" isStandalone>
                  Export as JSON Lines
                </TextLink>
              </Stack>
            </Specimen>
            <Specimen
              name="NumberField"
              use="A number box. With a mouse it keeps small stacked steppers; on a touch screen and at the wall it draws Fewer and More as two touch-size buttons beside the field. min, max and step bound both. Never hide the buttons: a wall may have no keyboard."
            >
              <NumberField label="Servings" min={1} max={12} defaultValue={4} w="7em" />
            </Specimen>
            <Specimen
              name="PressRow"
              use="A row or a title that is pressed, with nothing else drawn. As tall as a finger on touch and at the wall, so a module never writes that rule itself. isTall for a button in a row of them."
            >
              <PressRow>
                <Text kind="strong">Read 12 books</Text>
              </PressRow>
            </Specimen>
            <Specimen
              name="DataTable"
              use="Rows of the same kind of thing. Columns say what to show; the table decides how it looks, what an empty one says and how it scrolls on a narrow screen."
            >
              <DataTable
                columns={[
                  { header: 'What', cell: (item) => item.name },
                  { header: 'How many', cell: (item) => item.count },
                ]}
                rows={tableRows}
                rowKey={(item) => item.name}
                minWidth={240}
                actions={(item) => <IconButton label={`One more ${item.name}`} icon={IconPlus} />}
              />
            </Specimen>
            <Specimen
              name="Filters"
              use="The row of controls over a list that narrow it: words to find, one of a few choices, or several at once. A screen says what its list can be narrowed by and keeps what it is narrowed to."
            >
              <Filters
                fields={stockFilters}
                value={narrowedTo}
                onChange={(key, value) => {
                  setNarrowedTo({ ...narrowedTo, [key]: value });
                }}
              />
            </Specimen>
            <Specimen
              name="Expander"
              use="A heading that folds away the list under it, with how many there are: worth having to hand, not worth the room until someone wants it."
            >
              <Expander label="Calendars" count={2}>
                <Text>Family</Text>
                <Text>Work</Text>
              </Expander>
            </Specimen>
            <Specimen
              name="SidePanel"
              use="One thing out of a list, looked at closely beside the list. A DataTable with onOpen opens it from a row; with a name, the reader chooses the table's columns. The panel is dragged wider by its left edge and closes on Escape or the cross."
            >
              <DataTable
                name="design-stock"
                columns={[
                  { header: 'What', cell: (item) => item.name, isRowHeader: true },
                  { header: 'How many', cell: (item) => item.count },
                ]}
                rows={tableRows}
                rowKey={(item) => item.name}
                minWidth={240}
                isDense
                onOpen={(item) => {
                  setOpenRow(item.name);
                }}
                openKey={openRow}
              />
              <SidePanel
                name="design-stock"
                opened={openRow !== undefined}
                onClose={() => {
                  setOpenRow(undefined);
                }}
                title={openRow ?? ''}
              >
                <Text>Everything about {openRow}.</Text>
              </SidePanel>
            </Specimen>
            <Specimen
              name="Dialog"
              use="A question or a small form over the page. ConfirmDialog asks before something that cannot be taken back: no is first and quiet, yes says the verb."
            >
              <Text size="sm" tone="quiet">
                Opens over the page: see Admin, Remove on any row.
              </Text>
            </Specimen>
            <Specimen
              name="Form"
              use="An add or an edit, described as a list of fields. It draws each input, checks what was typed on submit and says what is wrong under the field. CrudAdmin is this in a dialog over a table."
            >
              <Form
                fields={plantFields}
                value={plant}
                onChange={setPlant}
                onSubmit={setPlant}
                submitLabel="Add the plant"
              />
            </Specimen>
            <Specimen
              name="Form, colors and big choices"
              use="A color field with taken colors dimmed, ringed and named for their owner so they cannot be picked, and a select with isBig: a few big presses with an icon each, one picked."
            >
              <Form
                fields={screenFields}
                value={screen}
                onChange={setScreen}
                onSubmit={setScreen}
              />
            </Specimen>
            <Specimen
              name="Steps and FlowBar"
              use="Steps: where someone is in a short flow, read out as 'Step 2 of 5'. FlowBar: Back, Skip and Next fixed at the foot of the screen, Next the only strong button. It is fixed to the screen, so it shows only while you press Show the bar."
            >
              <Steps labels={setupSteps} at={1} />
              <Button
                kind="quiet"
                onClick={() => {
                  setBarOn((was) => !was);
                }}
              >
                {isBarOn ? 'Hide the bar' : 'Show the bar'}
              </Button>
              {isBarOn ? (
                <FlowBar
                  next="Next"
                  onBack={() => {
                    setBarOn(false);
                  }}
                  onSkip={() => {
                    setBarOn(false);
                  }}
                  onNext={() => {
                    setBarOn(false);
                  }}
                />
              ) : null}
            </Specimen>
            <Specimen
              name="WhoDialog"
              use="Asks which of the family something is for, with faces to tap: who did the job, who is asking for the film. One tap and it closes."
            >
              <Text size="sm" tone="quiet">
                Opens over the page: see Chores, tick a job that is up for grabs.
              </Text>
            </Specimen>
            <Specimen
              name="Callout"
              use="A message in the flow of a page about what it just did: an error in the server's own words, or that it saved. For an empty block use Notice."
            >
              <Callout kind="error" title="That did not save">
                That PIN is already taken.
              </Callout>
              <Callout kind="success" title="Saved" />
              <Callout kind="info" title="Nothing is connected yet" />
              <Callout kind="attention" title="3 to buy before you can cook this" />
              <Callout kind="family" title="Ready to cook" />
            </Specimen>
            <Specimen
              name="PersonAvatar"
              use="A face. Small in a list, medium on a card, large in the dock and timeline, extra large heading a personal dashboard. The badge is how many things are left."
            >
              <Group gap="md" align="center">
                <PersonAvatar name={alex.name} color={alex.color} size="sm" />
                <PersonAvatar name={jo.name} color={jo.color} size="md" />
                <PersonAvatar name={fi.name} color={fi.color} size="lg" left={2} />
                <PersonAvatar name={wren.name} color={wren.color} size="xl" />
              </Group>
            </Specimen>
            <Specimen
              name="Figure"
              use="An amount or a count on a tile. The eye at the top of the wall hides every one on the screen: each draws a mark as wide as its digits. It is for visitors in the room, not a protection."
            >
              <Group gap="xl">
                <SavedSoFar />
                <NumbersHiddenContext value={true}>
                  <SavedSoFar />
                </NumbersHiddenContext>
              </Group>
            </Specimen>
          </SimpleGrid>
        </Tile>

        <Specimen
          name="Dock"
          use="Along the bottom of every wall screen: where to go, with More as the last tab, and the faces. A face opens that person's page; whoever is signed in sits apart in a pill beside Done; More holds what does not fit. Drawn here for nobody, for Fi, and for Alex acting for Fi."
        >
          <Stack gap="md">
            {dockHere.map((here) => (
              <Dock
                key={JSON.stringify(here)}
                items={nav}
                active="/today"
                people={dockFamily}
                here={{ ...here, onFace: () => undefined, onDone: () => undefined }}
              />
            ))}
          </Stack>
        </Specimen>

        <Specimen
          name="ScrollList"
          use="More rows than a tile has room for, under headings. The heading and the count stay put, the rows scroll under them, and the bottom fades while there is more. A finger on it scrolls the list and never the board."
        >
          <TileGrid columns={{ base: 1, md: 4 }} rows="fixed">
            <Tile size="2x3">
              <ScrollList
                label="Everything in here"
                count={40}
                groups={listGroups}
                footer="That is everything."
              />
            </Tile>
          </TileGrid>
        </Specimen>

        <Tile>
          <CataloguePanel />
        </Tile>
      </Stack>
    </ThemedMantine>
  );
}
