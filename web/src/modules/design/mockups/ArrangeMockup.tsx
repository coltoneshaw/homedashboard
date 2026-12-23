import { Box, Divider, Group, Menu, Stack } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsDiagonal,
  IconCalendar,
  IconCheck,
  IconCircleCheck,
  IconClock,
  IconDots,
  IconEye,
  IconGridDots,
  IconGripVertical,
  IconHome,
  IconLayoutDashboard,
  IconLock,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlus,
  IconSun,
  IconToolsKitchen2,
  IconTarget,
  IconUserCheck,
  IconVolume,
  IconWallet,
  IconX,
} from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useSearchParams } from 'react-router';
import {
  Badge,
  Button,
  DayStrip,
  Icon,
  IconButton,
  Panel,
  personColours,
  pick,
  SidePanel,
  Text,
  Tile,
  Title,
  WallHeader,
  WallScreen,
} from '@/shared/ds';
import type { DockItem } from '@/shared/ds';
import classes from './ArrangeMockup.module.css';

/**
Which design is drawn: A puts the arrange bar in the header's place, B docks
it above the dock and leaves the header as it is.
*/
type Option = 'a' | 'b';

const nav: readonly DockItem[] = [
  { to: '/', label: 'Today', icon: IconSun },
  { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  { to: '/chores', label: 'Chores', icon: IconCircleCheck },
  { to: '/meals', label: 'Meals', icon: IconToolsKitchen2 },
  { to: '/goals', label: 'Goals', icon: IconTarget },
  { to: '/house', label: 'House', icon: IconHome },
  { to: '/movies', label: 'Movies', icon: IconMovie },
  { to: '/money', label: 'Money', icon: IconWallet },
];

// A made-up family, so no draft shows anyone real.
const people = [
  { id: 1, name: 'Sam', color: personColours[0].value, left: 1 },
  { id: 2, name: 'Riley', color: personColours[1].value, left: 2 },
  { id: 3, name: 'Max', color: personColours[2].value, left: 0 },
  { id: 4, name: 'Nora', color: personColours[3].value, left: 3 },
];

interface MockTile {
  id: string;
  name: string;
  tone?: 'plain' | 'dark' | 'sun';
  color?: string;
  cols: number;
  rows: number;
  /**
  The times it shows, for a tile that does not always show.
  */
  when?: string;
  body: ReactNode;
}

function Line({ left, right }: { left: string; right: string }) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="xs">
      <Text kind="strong" lineClamp={1}>
        {left}
      </Text>
      <Text tone="quiet">{right}</Text>
    </Group>
  );
}

const tiles: readonly MockTile[] = [
  {
    id: 'day',
    name: "Everyone's day",
    tone: 'sun',
    cols: 2,
    rows: 3,
    body: (
      <Stack gap="xs">
        <Line left="Riley: School run" right="8:00" />
        <Line left="Sam: Team stand-up" right="9:00" />
        <Line left="Nora: Dentist" right="11:30" />
        <Line left="Pick up Max" right="3:00" />
        <Line left="Swim class" right="4:30" />
      </Stack>
    ),
  },
  {
    id: 'dinner',
    name: 'Dinner tonight',
    tone: 'dark',
    cols: 2,
    rows: 1,
    body: (
      <Stack gap="xs">
        <Title order={2}>Pulled pork</Title>
        <Text>Crock pot</Text>
      </Stack>
    ),
  },
  {
    id: 'week',
    name: 'Dinners this week',
    cols: 2,
    rows: 1,
    body: (
      <Stack gap="xs">
        <Line left="Mon" right="Chicken fajitas" />
        <Line left="Wed" right="Pasta bake" />
      </Stack>
    ),
  },
  {
    id: 'leave',
    name: 'Leave times',
    cols: 2,
    rows: 1,
    when: 'Mon to Fri, 6 to 9',
    body: (
      <Stack gap="xs">
        <Line left="Riley" right="8:00" />
        <Line left="Sam" right="9:00" />
      </Stack>
    ),
  },
  {
    id: 'grabs',
    name: 'Up for grabs',
    cols: 2,
    rows: 1,
    body: (
      <Stack gap="xs">
        <Text>Take out the bins</Text>
        <Text>Sweep the porch</Text>
      </Stack>
    ),
  },
  {
    id: 'plan',
    name: "Tomorrow's plan",
    cols: 2,
    rows: 1,
    when: 'Every day, 7 to 10 pm',
    body: (
      <Stack gap="xs">
        <Line left="9:00" right="Eye test" />
        <Line left="4:00" right="Swim class" />
      </Stack>
    ),
  },
  {
    id: 'sam',
    name: 'Sam',
    color: people[0]?.color ?? '',
    cols: 1,
    rows: 1,
    body: <Text>1 left</Text>,
  },
  {
    id: 'riley',
    name: 'Riley',
    color: people[1]?.color ?? '',
    cols: 1,
    rows: 1,
    body: <Text>2 left</Text>,
  },
];

const SIZES: Record<string, string> = { leave: '2 × 1' };

/**
What the board does for the tile that is picked: one place earlier or later,
and smaller or bigger among the sizes the tile allows. Option A draws these
on the tile; option B draws them in the bar above the dock.
*/
function PickedTools({ id, words }: { id: string; words: boolean }) {
  const word = (text: string) =>
    words ? (
      <Box component="span" className={pick(classes, 'word')} ml="xs">
        {text}
      </Box>
    ) : null;
  return (
    <Group gap="xs" wrap="nowrap">
      <Button kind="quiet" px="sm" aria-label="Earlier">
        <Icon of={IconArrowLeft} />
        {word('Earlier')}
      </Button>
      <Button kind="quiet" px="sm" aria-label="Later">
        <Icon of={IconArrowRight} />
        {word('Later')}
      </Button>
      <Divider orientation="vertical" mx="xs" />
      <Button kind="quiet" px="sm" aria-label="Smaller">
        <Icon of={IconMinus} />
      </Button>
      <Text kind="strong" px="xs" style={{ whiteSpace: 'nowrap' }}>
        {SIZES[id] ?? '1 × 1'}
      </Text>
      <Button kind="quiet" px="sm" aria-label="Bigger">
        <Icon of={IconPlus} />
      </Button>
    </Group>
  );
}

/**
One tile while arranging. Its handles are on its edges: the strip across the
top (grip and name, settings, remove) and the resize corner. Nothing sits over
the middle of what it shows.
*/
function ArrangedTile({
  tile,
  picked,
  option,
}: {
  tile: MockTile;
  picked: string | undefined;
  option: Option;
}) {
  const isPicked = picked === tile.id;
  return (
    <Box
      className={pick(classes, 'slot')}
      data-selected={isPicked || undefined}
      style={{ gridColumn: `span ${tile.cols}`, gridRow: `span ${tile.rows}` }}
    >
      <Tile
        label={tile.name}
        h="100%"
        {...(tile.tone && { tone: tile.tone })}
        {...(tile.color && { color: tile.color })}
      >
        <Box pt="xl">{tile.body}</Box>
      </Tile>
      <Panel kind="surface" radius="xl" shadow="sm" className={pick(classes, 'strip')}>
        <Box className={pick(classes, 'grip')} role="img" aria-label={`Drag to move ${tile.name}`}>
          <Icon of={IconGripVertical} />
          <Text kind="strong" lineClamp={1}>
            {tile.name}
          </Text>
        </Box>
        {tile.when ? (
          <Badge
            tone="plain"
            className={pick(classes, 'when')}
            leftSection={<Icon of={IconClock} size="xs" />}
          >
            {tile.when}
          </Badge>
        ) : null}
        <IconButton
          kind="ghost"
          label={`Settings for ${tile.name}`}
          icon={IconAdjustmentsHorizontal}
        />
        <IconButton kind="ghost" label={`Remove ${tile.name}`} icon={IconX} />
      </Panel>
      <Box
        className={pick(classes, 'corner')}
        role="img"
        aria-label={`Drag to resize ${tile.name}`}
      >
        <Icon of={IconArrowsDiagonal} />
      </Box>
      {isPicked && option === 'a' ? (
        <Panel kind="surface" radius="xl" shadow="md" className={pick(classes, 'tools')}>
          <PickedTools id={tile.id} words />
        </Panel>
      ) : null}
    </Box>
  );
}

/**
The rare things, behind one button: whether it is saved, the grid, and when
tiles show.
*/
function MoreMenu({
  isOpen,
  isLow,
  onSchedule,
}: {
  isOpen: boolean;
  isLow: boolean;
  onSchedule: () => void;
}) {
  return (
    <Menu
      position={isLow ? 'top-end' : 'bottom-end'}
      shadow="md"
      width={260}
      {...(isOpen && { opened: true })}
    >
      <Menu.Target>
        <Button kind="quiet" px="sm" aria-label="More">
          <Icon of={IconDots} />
          <Box component="span" visibleFrom="sm" ml="xs">
            More
          </Box>
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Label>
          <Group gap="xs">
            <Icon of={IconCheck} size="xs" />
            Saved for every screen
          </Group>
        </Menu.Label>
        <Menu.Item
          leftSection={<Icon of={IconGridDots} />}
          rightSection={<Text tone="quiet">6 × 3</Text>}
        >
          Grid size
        </Menu.Item>
        <Menu.Item leftSection={<Icon of={IconClock} />} onClick={onSchedule}>
          Schedule
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  );
}

/**
What the bar says and offers while nothing is picked. Both options use it.
*/
function BarIdle({
  isMenuOpen,
  isLow,
  onSchedule,
}: {
  isMenuOpen: boolean;
  isLow: boolean;
  onSchedule: () => void;
}) {
  return (
    <Box className={pick(classes, 'barRow')}>
      <Box className={pick(classes, 'barTitle')}>
        <Box visibleFrom="sm" display="flex">
          <Icon of={IconLayoutDashboard} />
        </Box>
        <Title order={4} lineClamp={1}>
          Arranging
          <Box component="span" visibleFrom="sm">
            &nbsp;Today
          </Box>
        </Title>
        <Text tone="quiet" visibleFrom="md" ml="sm" truncate>
          Drag a tile to move it
        </Text>
      </Box>
      <Button kind="quiet" px="sm" aria-label="Add a tile">
        <Icon of={IconPlus} />
        <Box component="span" ml="xs">
          Add
          <Box component="span" visibleFrom="sm">
            &nbsp;a tile
          </Box>
        </Box>
      </Button>
      <MoreMenu isOpen={isMenuOpen} isLow={isLow} onSchedule={onSchedule} />
      <Button kind="primary" px="md">
        <Box component="span" visibleFrom="sm" display="flex" mr="xs">
          <Icon of={IconCheck} />
        </Box>
        Done
      </Button>
    </Box>
  );
}

/**
Option B's bar while a tile is picked: the tile's name and its tools, by the thumb.
*/
function BarPicked({ tile }: { tile: MockTile }) {
  return (
    <Box className={pick(classes, 'barRow')}>
      <Button kind="quiet" px="sm" aria-label={`Close ${tile.name}`}>
        <Icon of={IconX} />
      </Button>
      <Box className={pick(classes, 'barTitle')}>
        <Title order={4} visibleFrom="sm" lineClamp={1}>
          {tile.name}
        </Title>
      </Box>
      <PickedTools id={tile.id} words />
    </Box>
  );
}

/**
The header's own controls, as the wall has them when nobody is arranging.
*/
function HeaderTools() {
  return (
    <Group gap="sm" wrap="nowrap">
      <Box visibleFrom="sm">
        <IconButton kind="soft" size="lg" label="Hide numbers" icon={IconEye} />
      </Box>
      <Button kind="soft" leftSection={<Icon of={IconVolume} />} visibleFrom="md">
        Sound on
      </Button>
      <Box visibleFrom="sm">
        <IconButton kind="soft" size="lg" label="Dark" icon={IconMoon} />
      </Box>
      <IconButton
        kind="soft"
        size="lg"
        label="A parent is signed in. Sign out"
        icon={IconUserCheck}
        isActive
      />
      <Box visibleFrom="sm">
        <IconButton kind="soft" size="lg" label="Lock" icon={IconLock} />
      </Box>
      <Box hiddenFrom="sm">
        <IconButton kind="soft" size="lg" label="More" icon={IconDots} />
      </Box>
    </Group>
  );
}

/**
The bar for option B, held just above the dock. It finds the dock's band by
its height, so it never covers it.
*/
function DockedBar({ children }: { children: ReactNode }) {
  const [bottom, setBottom] = useState(110);
  useEffect(() => {
    // A mockup only: the band is the fixed element at the bottom of the screen.
    const band = document.querySelector('[class*="band"]');
    if (!band) return;
    const measure = () => {
      setBottom(band.getBoundingClientRect().height);
    };
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(band);
    return () => {
      watch.disconnect();
    };
  }, []);
  return (
    <Panel
      kind="outlined"
      radius="xl"
      shadow="md"

      className={pick(classes, 'dockBar')}
      style={{ bottom }}
    >
      {children}
    </Panel>
  );
}

/**
The schedule, opened only from More: today by the hour, and each thing with
times, with a way to change them.
*/
function SchedulePanel({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
  const rows = [
    { id: 'view', name: 'This page', words: 'Always' },
    { id: 'leave', name: 'Leave times', words: 'Mon to Fri, 6 to 9 am' },
    { id: 'plan', name: "Tomorrow's plan", words: 'Every day, 7 to 10 pm' },
  ];
  return (
    <SidePanel opened={isOpen} onClose={onClose} title="Schedule" name="arrange-mockup" width={520}>
      <Stack gap="md">
        <DayStrip
          title="Today"
          hint="Now 6:30 pm"
          now={18 * 60 + 30}
          bars={[
            { id: 'leave', label: 'Leave times', tone: 'sun', runs: [[6, 9]] },
            { id: 'plan', label: "Tomorrow's plan", tone: 'dark', runs: [[19, 22]] },
          ]}
        />
        {rows.map((row) => (
          <Panel key={row.id} kind="outlined" radius="lg" p="sm">
            <Group justify="space-between" wrap="nowrap">
              <Stack gap="xs" miw={0}>
                <Text kind="strong">{row.name}</Text>
                <Text tone="quiet">{row.words}</Text>
              </Stack>
              <Button kind="quiet">Change</Button>
            </Group>
          </Panel>
        ))}
      </Stack>
    </SidePanel>
  );
}

/**
Arrange mode, redrawn: one of two designs for where its controls live.
The query picks the state: `?tile=leave` picks a tile, `?menu=1` opens More,
`?panel=schedule` opens the schedule.
*/
function ArrangeMockup({ option }: { option: Option }) {
  const [parameters] = useSearchParams();
  const picked = parameters.get('tile') ?? undefined;
  const [isScheduleOpen, setIsScheduleOpen] = useState(parameters.get('panel') === 'schedule');
  const isMenuOpen = parameters.get('menu') === '1';
  const pickedTile = tiles.find((tile) => tile.id === picked);
  const openSchedule = () => {
    setIsScheduleOpen(true);
  };
  const idle = <BarIdle isMenuOpen={isMenuOpen} isLow={option === 'b'} onSchedule={openSchedule} />;
  const header =
    option === 'a' ? (
      <Panel kind="outlined" radius="xl" shadow="sm" className={pick(classes, 'topBar')}>
        {idle}
      </Panel>
    ) : (
      <WallHeader
        time="6:30"
        period="pm"
        date="Tuesday, December 22"
        pills={[]}
        aside={<HeaderTools />}
      />
    );
  return (
    <WallScreen active="/" nav={nav} people={people} header={header}>
      <Box className={pick(classes, 'board')}>
        {tiles.map((tile) => (
          <ArrangedTile key={tile.id} tile={tile} picked={picked} option={option} />
        ))}
      </Box>
      {option === 'b' ? (
        <DockedBar>{pickedTile ? <BarPicked tile={pickedTile} /> : idle}</DockedBar>
      ) : null}
      {option === 'b' ? <Box h="var(--mantine-spacing-xl)" mt="xl" aria-hidden /> : null}
      <SchedulePanel
        isOpen={isScheduleOpen}
        onClose={() => {
          setIsScheduleOpen(false);
        }}
      />
    </WallScreen>
  );
}

/**
Option A: while arranging, a bar takes the header's place.
*/
export function ArrangeMockupA() {
  return <ArrangeMockup option="a" />;
}

/**
Option B: the header stays; a slim bar docks above the dock.
*/
export function ArrangeMockupB() {
  return <ArrangeMockup option="b" />;
}
