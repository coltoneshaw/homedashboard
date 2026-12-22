import { Box, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick, Text, Tile, Title } from '@/shared/ds';
import { DaysFace } from './daysFace';
import { GroceriesFace } from './groceriesFace';
import classes from './MealsSizes.module.css';
import { mealsReady, toBuy, today } from './mealsSample';
import type { FaceProperties, Shape } from './shape';
import { StockFace } from './stockFace';
import { TonightFace } from './tonightFace';
import { WeekFace } from './weekFace';

type WallShape = Exclude<Shape, 'phone'>;

interface WidgetSpec {
  id: string;
  name: string;
  summary: string;
  label: (shape: Shape) => string;
  hint?: (shape: Shape) => string | undefined;
  tone?: 'dark';
  sizes: readonly WallShape[];
  Face: (properties: FaceProperties) => ReactNode;
}

const widgets: readonly WidgetSpec[] = [
  {
    id: 'tonight',
    name: '1. Dinner tonight (meals.tonight)',
    summary:
      '1x1: the picture, the dinner, who cooks and when it is ready, and how many things are still to buy. 2x1: adds the sides, the next step and its time, and what is still to buy by name. 2x2: adds the evening step by step with the times, everything it needs ticked against what is in the house, and tomorrow’s dinner. It stays the one dark tile, as on Today.',
    label: () => 'Dinner tonight',
    tone: 'dark',
    sizes: ['1x1', '2x1', '2x2'],
    Face: TonightFace,
  },
  {
    id: 'week',
    name: '2. Dinners this week (meals.week)',
    summary:
      '1x1: today and every day after it, a row each with the dinner and who cooks; a day with nothing planned says so in coral. 2x1: the whole week, Monday to Sunday, a column a day with its picture, so the week can be seen at a glance from across the room. Dropped: 1x2, the same list drawn taller.',
    label: () => 'Dinners this week',
    hint: (shape) => (shape === '2x1' ? 'Tap a day to change it' : undefined),
    sizes: ['1x1', '2x1'],
    Face: WeekFace,
  },
  {
    id: 'days',
    name: '3. The week’s dinners, as cards (meals.days)',
    summary:
      '2x2: the next four dinners as cards, each with its picture, who cooks, how long it takes, what to do ahead with a tick, and how much is still to buy. 4x1: all seven days as cards, with the empty day asking for a dinner. 4x1 is a quarter of the wall: a week needs seven columns side by side to be read as a week. Dropped: 3x2, 4x2 and 6x1, the same cards drawn bigger. Added: 2x2.',
    label: () => 'The week’s dinners',
    hint: (shape) => (shape === '2x2' ? 'Tonight to Friday' : undefined),
    sizes: ['2x2', '4x1'],
    Face: DaysFace,
  },
  {
    id: 'groceries',
    name: '4. Grocery list (meals.groceries)',
    summary:
      '1x1: how many things are to buy, how many at each store, and what tonight still needs. 2x1: the list by store with a tick on each; what tonight needs is marked. 2x2: adds how much of each and which dinner it is for, what has been got, and adding to the list. Dropped: 2x3, 3x2, 4x2 and 6x2, the same list drawn bigger. Added: 1x1 and 2x1.',
    label: () => 'Grocery list',
    hint: (shape) => (shape === '1x1' ? undefined : `${String(toBuy.length)} to buy`),
    sizes: ['1x1', '2x1', '2x2'],
    Face: GroceriesFace,
  },
  {
    id: 'stock',
    name: '5. Meals in stock (meals.stock)',
    summary:
      '1x1: how many dinners are ready to heat and which, with the one in the freezer too long marked in coral. 2x1: adds when each went in, and offers the one in longest for the day with nothing planned. 2x2: everything in the house by where it is kept, freezer, fridge and pantry, with a count to change on each. Dropped: 1x2, the same list drawn taller.',
    label: () => 'Meals in stock',
    hint: (shape) => (shape === '1x1' ? undefined : `${String(mealsReady)} dinners ready`),
    sizes: ['1x1', '2x1', '2x2'],
    Face: StockFace,
  },
];

function Drawn({ spec, shape }: { spec: WidgetSpec; shape: Shape }) {
  const hint = spec.hint?.(shape);
  return (
    <Tile
      label={spec.label(shape)}
      {...(hint ? { hint } : {})}
      {...(spec.tone ? { tone: spec.tone, isRaised: true } : {})}
      {...(shape === 'phone' ? { h: 'auto' } : {})}
    >
      <spec.Face shape={shape} />
    </Tile>
  );
}

function Slot({ shape, children }: { shape: WallShape; children: ReactNode }) {
  return (
    <Box className={pick(classes, 'slot')} data-shape={shape}>
      <Text size="sm" tone="quiet" className={pick(classes, 'caption')}>
        {shape}
      </Text>
      <Box className={pick(classes, 'shape')}>{children}</Box>
    </Box>
  );
}

function Section({ spec }: { spec: WidgetSpec }) {
  const across = Math.min(
    spec.sizes.reduce((sum, size) => sum + Number(size[0]), 0),
    4,
  );
  return (
    <Stack gap="md" id={spec.id} p="lg" pb="xl">
      <Stack gap="xs">
        <Title order={2}>{spec.name}</Title>
        <Text tone="quiet" maw="72em">
          {spec.summary}
        </Text>
      </Stack>
      <Box className={pick(classes, 'sizes')} __vars={{ '--across': String(across) }}>
        {spec.sizes.map((size) => (
          <Slot key={size} shape={size}>
            <Drawn spec={spec} shape={size} />
          </Slot>
        ))}
      </Box>
    </Stack>
  );
}

/**
The Meals size sheet (COL-233): every Meals widget at each size it will
offer, side by side, on a made-up week for Alex, Jo, Fi and Wren.
`?phone=1` draws the phone view of each, one under another.
*/
export function MealsSizesPage() {
  if (new URLSearchParams(location.search).get('phone')) {
    return (
      <Stack gap="md" p="md" className={pick(classes, 'phone')}>
        <Title order={1} className={pick(classes, 'pageTitle')}>
          Meals
        </Title>
        {widgets.map((spec) => (
          <Drawn key={spec.id} spec={spec} shape="phone" />
        ))}
      </Stack>
    );
  }
  return (
    <Stack gap={0} id="sheet">
      <Stack gap="xs" p="lg">
        <Title order={1}>Meals size sheet</Title>
        <Text tone="quiet">
          {`Every Meals widget at each size it offers. A made-up week for Alex, Jo, Fi and Wren; it is ${today}, 4:10 in the afternoon.`}
        </Text>
      </Stack>
      {widgets.map((spec) => (
        <Section key={spec.id} spec={spec} />
      ))}
    </Stack>
  );
}
