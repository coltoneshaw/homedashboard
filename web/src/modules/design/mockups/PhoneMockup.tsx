import { Group, Stack } from '@mantine/core';
import {
  Badge,
  ComingUp,
  Notice,
  PaceBar,
  PageBar,
  Text,
  Tile,
  Title,
  WallScreen,
  samplePeople,
} from '@/shared/ds';
import { mockupNav } from './mockupNav';

const family = samplePeople.map((p) => ({ id: p.id, name: p.name, color: p.color, left: p.left }));

const days = [
  {
    date: '2026-12-23',
    weekday: 'Wed',
    lines: [{ id: 'a', text: 'Swim 4:30', colors: [samplePeople[2].color] }],
    dinner: { title: 'Tacos' },
  },
  {
    date: '2026-12-24',
    weekday: 'Thu',
    lines: [{ id: 'b', text: 'Christmas Eve at Nana’s', colors: [samplePeople[0].color] }],
    dinner: { title: 'Out' },
  },
];

/**
How the board stacks on a phone: one column, in the board's order, each tile
drawn as it is on the wall, with its own states. Three tiles from three
modules; the last is not connected. Sample data only.
*/
export function PhoneMockup() {
  return (
    <WallScreen active="/" nav={mockupNav} people={family} header={<PageBar title="Today" />}>
      <Stack gap="md">
        <Tile label="Dinner" tone="sun" hint="Tonight">
          <Stack gap="xs">
            <Title order={2}>Tacos</Title>
            <Text tone="quiet">Haley is cooking</Text>
          </Stack>
        </Tile>
        <ComingUp days={days} />
        <Tile label="Left this month" hint="Over a limit: 1 of 5">
          <Stack gap="sm">
            <Group justify="space-between">
              <Title order={3}>Groceries</Title>
              <Badge tone="urgent">Over the limit</Badge>
            </Group>
            <PaceBar
              value={100}
              pace={61}
              color="coral"
              size="lg"
              label="Groceries, 112 percent used"
            />
          </Stack>
        </Tile>
        <Tile label="Savings pots">
          <Notice
            kind="not-connected"
            title="Budget not connected"
            detail="Connect YNAB under Admin, then Connections."
          />
        </Tile>
      </Stack>
    </WallScreen>
  );
}
