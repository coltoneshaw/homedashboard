import { Box, Group, Stack } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconCalendar,
  IconCheck,
  IconCircleCheck,
  IconClock,
  IconDeviceDesktop,
  IconDots,
  IconEye,
  IconGridDots,
  IconHome,
  IconLock,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlus,
  IconSun,
  IconTarget,
  IconToolsKitchen2,
  IconTrash,
  IconUserCheck,
  IconVolume,
  IconWallet,
} from '@tabler/icons-react';
import type { Icon as Glyph } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useSearchParams } from 'react-router';
import {
  Button,
  Icon,
  IconButton,
  personColours,
  pick,
  Text,
  Tile,
  Title,
  WallHeader,
  WallScreen,
} from '@/shared/ds';
import type { DockItem } from '@/shared/ds';
import classes from './ArrangeMockup3.module.css';

/**
Which design is drawn. C: a compact pill in the bottom right corner holds
Add, More and Done. D: no pill; Arrange turns into Done in the header and a
quiet "+" tile ends the board.
*/
type Option = 'c' | 'd';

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

// The sample family, so no draft shows anyone real.
const people = [
  { id: 1, name: 'Alex', color: personColours[0].value, left: 2 },
  { id: 2, name: 'Jo', color: personColours[1].value, left: 2 },
  { id: 3, name: 'Fi', color: personColours[2].value, left: 1 },
  { id: 4, name: 'Wren', color: personColours[3].value, left: 4 },
];

interface MockTile {
  id: string;
  name: string;
  tone?: 'plain' | 'dark' | 'sun';
  color?: string;
  cols: number;
  rows: number;
  size: string;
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
    size: '2 × 3',
    body: (
      <Stack gap="xs">
        <Line left="Jo: School run" right="8:00" />
        <Line left="Alex: Team stand-up" right="9:00" />
        <Line left="Wren: Dentist" right="11:30" />
        <Line left="Pick up Fi" right="3:00" />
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
    size: '2 × 1',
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
    size: '2 × 1',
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
    size: '2 × 1',
    body: (
      <Stack gap="xs">
        <Line left="Jo" right="8:00" />
        <Line left="Alex" right="9:00" />
      </Stack>
    ),
  },
  {
    id: 'plan',
    name: "Tomorrow's plan",
    cols: 2,
    rows: 1,
    size: '2 × 1',
    body: (
      <Stack gap="xs">
        <Line left="9:00" right="Eye test" />
        <Line left="4:00" right="Swim class" />
      </Stack>
    ),
  },
  {
    id: 'fi',
    name: 'Fi',
    color: people[2]?.color ?? '',
    cols: 1,
    rows: 1,
    size: '1 × 1',
    body: <Text>1 left</Text>,
  },
  {
    id: 'wren',
    name: 'Wren',
    color: people[3]?.color ?? '',
    cols: 1,
    rows: 1,
    size: '1 × 1',
    body: <Text>4 left</Text>,
  },
];

const leaveTile = tiles.find((tile) => tile.id === 'leave');

/**
A small translucent icon button with a large invisible hit area around it.
Mocked here: it would be added to IconButton as a 'quiet' kind that draws
small and hits big. `hit` shows the hit area for the annotated close-up.
*/
function QuietIcon({
  label,
  icon,
  hasHint,
  tone,
}: {
  label: string;
  icon: Glyph;
  hasHint?: boolean;
  tone?: 'danger';
}) {
  return (
    <Box
      component="button"
      type="button"
      aria-label={label}
      title={label}
      className={pick(classes, 'quiet')}
      data-danger={tone === 'danger' || undefined}
    >
      <Icon of={icon} size="sm" />
      {hasHint ? (
        <Box component="span" className={pick(classes, 'hint')}>
          {label}
        </Box>
      ) : null}
    </Box>
  );
}

/**
The resize corner: three short diagonal lines, drawn small, inside a large
invisible corner that takes the drag.
*/
function Grip({ name }: { name: string }) {
  return (
    <Box
      component="button"
      type="button"
      aria-label={`Resize ${name}`}
      className={pick(classes, 'grip')}
    >
      <svg viewBox="0 0 12 12" aria-hidden className={pick(classes, 'gripLines')}>
        <path d="M11 3 3 11M11 6.5 6.5 11M11 10 10 11" />
      </svg>
    </Box>
  );
}

/**
The size steps, drawn as a small quiet stepper in the picked tile's bottom
left corner.
*/
function Stepper({ size }: { size: string }) {
  return (
    <Box className={pick(classes, 'stepper')}>
      <QuietIcon label="Smaller" icon={IconMinus} />
      <Text size="sm" className={pick(classes, 'stepSize')}>
        {size}
      </Text>
      <QuietIcon label="Bigger" icon={IconPlus} />
    </Box>
  );
}

/**
The tile's settings, opened from its settings button. The size steps live
here in the preferred layout.
*/
function SettingsPopover({ tile }: { tile: MockTile }) {
  return (
    <Box className={pick(classes, 'popover')} role="dialog" aria-label={`${tile.name} settings`}>
      <Group justify="space-between" wrap="nowrap">
        <Text size="sm" tone="quiet">
          Size
        </Text>
        <Box className={pick(classes, 'popStepper')}>
          <QuietIcon label="Smaller" icon={IconMinus} />
          <Text size="sm" kind="strong" className={pick(classes, 'stepSize')}>
            {tile.size}
          </Text>
          <QuietIcon label="Bigger" icon={IconPlus} />
        </Box>
      </Group>
      <Box className={pick(classes, 'popRule')} />
      <Box component="button" type="button" className={pick(classes, 'popItem')}>
        <Icon of={IconAdjustmentsHorizontal} size="sm" tone="quiet" />
        <Text size="sm">Who and what it shows</Text>
      </Box>
      <Box component="button" type="button" className={pick(classes, 'popItem')}>
        <Icon of={IconClock} size="sm" tone="quiet" />
        <Text size="sm">Schedule</Text>
      </Box>
    </Box>
  );
}

/**
The picked tile's controls, inside its corners: settings and remove top right,
the resize grip bottom right, and the size stepper bottom left unless the
steps are in the settings popover.
*/
function PickedControls({ tile, steps }: { tile: MockTile; steps: 'tile' | 'menu' }) {
  return (
    <>
      <Box className={pick(classes, 'topRight')}>
        <QuietIcon label={`Settings for ${tile.name}`} icon={IconAdjustmentsHorizontal} />
        <QuietIcon label={`Remove ${tile.name}`} icon={IconTrash} tone="danger" />
      </Box>
      {steps === 'tile' ? <Stepper size={tile.size} /> : null}
      {steps === 'menu' ? <SettingsPopover tile={tile} /> : null}
      <Grip name={tile.name} />
    </>
  );
}

/**
Labels for the annotated close-up: what each control is drawn at and what it
takes as a hit.
*/
function HitNotes() {
  return (
    <Box className={pick(classes, 'notes')} aria-hidden>
      <Box className={pick(classes, 'note')} data-at="topRight">
        drawn <b data-drawn>·</b> hit <b data-hit>·</b> gap keeps hits apart
      </Box>
      <Box className={pick(classes, 'note')} data-at="bottomLeft">
        stepper: same buttons, same hits
      </Box>
      <Box className={pick(classes, 'note')} data-at="bottomRight">
        grip drawn small, hit corner large
      </Box>
      <Box className={pick(classes, 'note')} data-at="body">
        the whole tile drags
      </Box>
    </Box>
  );
}

function ArrangedTile({
  tile,
  isPicked,
  isSomePicked,
  steps,
}: {
  tile: MockTile;
  isPicked: boolean;
  isSomePicked: boolean;
  steps: 'tile' | 'menu';
}) {
  return (
    <Box
      className={pick(classes, 'slot')}
      data-picked={isPicked || undefined}
      data-rest={(isSomePicked && !isPicked) || undefined}
      style={{ gridColumn: `span ${tile.cols}`, gridRow: `span ${tile.rows}` }}
    >
      <Tile
        label={tile.name}
        h="100%"
        {...(tile.tone && { tone: tile.tone })}
        {...(tile.color && { color: tile.color })}
      >
        {tile.body}
      </Tile>
      {isPicked ? <PickedControls tile={tile} steps={steps} /> : null}
      {isPicked ? <HitNotes /> : null}
    </Box>
  );
}

/**
Option D's end of the board: a quiet "+" tile, a soft tint and nothing else.
*/
function AddTile() {
  return (
    <Box component="button" type="button" className={pick(classes, 'addTile')}>
      <Icon of={IconPlus} size="lg" tone="quiet" />
      <Text size="sm" tone="quiet">
        Add a tile
      </Text>
    </Box>
  );
}

/**
The rare things behind More.
*/
function MoreMenu() {
  return (
    <Box className={pick(classes, 'menu')} role="menu">
      <Group gap="xs" className={pick(classes, 'menuLabel')}>
        <Icon of={IconCheck} size="xs" tone="quiet" />
        <Text size="xs" tone="quiet">
          Saved for every screen
        </Text>
      </Group>
      <Box component="button" type="button" className={pick(classes, 'popItem')}>
        <Icon of={IconDeviceDesktop} size="sm" tone="quiet" />
        <Text size="sm">Only on this screen</Text>
      </Box>
      <Box component="button" type="button" className={pick(classes, 'popItem')}>
        <Icon of={IconGridDots} size="sm" tone="quiet" />
        <Text size="sm">Grid size</Text>
      </Box>
      <Box component="button" type="button" className={pick(classes, 'popItem')}>
        <Icon of={IconClock} size="sm" tone="quiet" />
        <Text size="sm">Schedule</Text>
      </Box>
    </Box>
  );
}

/**
Option C: the compact pill above the dock. Done is the one filled button.
`icons` draws Add and More as icons only, with the label on hover.
*/
function CornerPill({
  isIconsOnly,
  hover,
  isMenuOpen,
}: {
  isIconsOnly: boolean;
  hover: string | null;
  isMenuOpen: boolean;
}) {
  const bottom = useDockHeight();
  return (
    <Box
      className={pick(classes, 'pill')}
      data-icons={isIconsOnly || undefined}
      style={{ bottom: `calc(${bottom}px + var(--mantine-spacing-sm))` }}
    >
      {isMenuOpen ? <MoreMenu /> : null}
      <Box className={pick(classes, 'labeled')}>
        <Button kind="bare" size="compact-md" leftSection={<Icon of={IconPlus} size="sm" />}>
          Add a tile
        </Button>
        <Button kind="bare" size="compact-md" leftSection={<Icon of={IconDots} size="sm" />}>
          More
        </Button>
      </Box>
      <Box className={pick(classes, 'iconsOnly')}>
        <QuietIcon label="Add a tile" icon={IconPlus} hasHint={hover === 'add'} />
        <QuietIcon label="More" icon={IconDots} hasHint={hover === 'more'} />
      </Box>
      <Button
        kind="primary"
        size="compact-md"
        className={pick(classes, 'done')}
        leftSection={<Icon of={IconCheck} size="sm" />}
      >
        Done
      </Button>
    </Box>
  );
}

/**
The dock's height, so the pill never covers it. A mockup only: the band is
the fixed element at the bottom of the screen.
*/
function useDockHeight() {
  const [bottom, setBottom] = useState(110);
  useEffect(() => {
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
  return bottom;
}

function HeaderTools({ lead }: { lead?: ReactNode }) {
  return (
    <Group gap="sm" wrap="nowrap">
      {lead}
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
    </Group>
  );
}

/**
Option D: Done where Arrange was, More beside it, both at the header's size.
*/
function DoneInHeader() {
  return (
    <Group gap="xs" wrap="nowrap" className={pick(classes, 'headDone')}>
      <Button kind="primary" size="compact-md" leftSection={<Icon of={IconCheck} size="sm" />}>
        Done
      </Button>
      <QuietIcon label="More" icon={IconDots} />
    </Group>
  );
}

/**
Mid-drag: the lifted tile under the finger, and the light tinted slot where it
will land.
*/
function Lifted() {
  if (!leaveTile) return null;
  return (
    <Box className={pick(classes, 'lifted')}>
      <Tile label={leaveTile.name} h="100%">
        {leaveTile.body}
      </Tile>
    </Box>
  );
}

/**
The board in order. Mid-drag, Leave times has left its place and its drop
place, a tinted slot, sits after Tomorrow's plan.
*/
function Board({
  option,
  picked,
  isDragging,
  steps,
}: {
  option: Option;
  picked: string | undefined;
  isDragging: boolean;
  steps: 'tile' | 'menu';
}) {
  const shown = isDragging ? tiles.filter((tile) => tile.id !== 'leave') : tiles;
  const drop = (
    <Box key="drop" className={pick(classes, 'drop')} aria-hidden>
      <Lifted />
    </Box>
  );
  const cells = shown.flatMap((tile) => {
    const cell = (
      <ArrangedTile
        key={tile.id}
        tile={tile}
        isPicked={!isDragging && picked === tile.id}
        isSomePicked={isDragging || picked !== undefined}
        steps={steps}
      />
    );
    return isDragging && tile.id === 'plan' ? [cell, drop] : [cell];
  });
  return (
    <Box
      className={pick(classes, 'board')}
      data-dim={picked !== undefined || isDragging || undefined}
    >
      {cells}
      {option === 'd' ? <AddTile /> : null}
    </Box>
  );
}

/**
Arrange mode, round 3. The query picks the state: `?tile=leave` picks a tile,
`&steps=menu` puts the size steps in the open settings popover instead of on
the tile, `?drag=1` is mid-drag, `?hits=1` shows the hit areas, `?pill=icons`
draws Add and More as icons, `&hover=add` shows one's label, `?menu=1` opens
More.
*/
function ArrangeMockup3({ option }: { option: Option }) {
  const [parameters] = useSearchParams();
  const isDragging = parameters.get('drag') === '1';
  const hasHits = parameters.get('hits') === '1';
  const picked = hasHits ? 'leave' : (parameters.get('tile') ?? undefined);
  const steps = parameters.get('steps') === 'menu' ? 'menu' : 'tile';
  const header = (
    <WallHeader
      time="6:30"
      period="pm"
      date="Tuesday, December 22"
      pills={[]}
      aside={<HeaderTools lead={option === 'd' ? <DoneInHeader /> : null} />}
    />
  );
  return (
    <WallScreen active="/" nav={nav} people={people} header={header}>
      <Box className={pick(classes, 'root')} data-hits={hasHits || undefined}>
        <Board option={option} picked={picked} isDragging={isDragging} steps={steps} />
        {option === 'c' ? (
          <>
            <CornerPill
              isIconsOnly={parameters.get('pill') === 'icons'}
              hover={parameters.get('hover')}
              isMenuOpen={parameters.get('menu') === '1'}
            />
            <Box className={pick(classes, 'pillRoom')} aria-hidden />
          </>
        ) : null}
      </Box>
    </WallScreen>
  );
}

/**
Option C, round 3: the compact corner pill, light chrome.
*/
export function ArrangeMockup3C() {
  return <ArrangeMockup3 option="c" />;
}

/**
Option D, round 3: Done in the header and a quiet "+" tile.
*/
export function ArrangeMockup3D() {
  return <ArrangeMockup3 option="d" />;
}
