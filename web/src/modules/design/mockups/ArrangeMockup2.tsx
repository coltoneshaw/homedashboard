import { Box, Group, Menu, Stack } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowDown,
  IconArrowsDiagonal,
  IconArrowsMove,
  IconCalendar,
  IconCheck,
  IconChevronsDown,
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
  IconX,
} from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useSearchParams } from 'react-router';
import {
  Button,
  Icon,
  IconButton,
  Panel,
  personColours,
  pick,
  Text,
  Tile,
  Title,
  WallHeader,
  WallScreen,
} from '@/shared/ds';
import type { DockItem } from '@/shared/ds';
import classes from './ArrangeMockup2.module.css';

/**
Which design is drawn. C: a small pill in the bottom right corner holds Done,
Add a tile and More. D: no bar; the header's Arrange button turns into Done
and the rest is in the header's More and a dashed slot on the board.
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

/**
The tiles in board order. Frame 3 of tap-to-move has Leave times where Dinner
tonight was, the rest moved along one place.
*/
function ordered(isMoved: boolean): readonly MockTile[] {
  if (!isMoved) return tiles;
  const leave = tiles.find((tile) => tile.id === 'leave');
  const rest = tiles.filter((tile) => tile.id !== 'leave');
  return leave ? [rest[0], leave, ...rest.slice(1)].filter((tile) => tile !== undefined) : tiles;
}

/**
A word beside an icon, shown only where the tile has room for it.
*/
function Word({ children }: { children: string }) {
  return (
    <Box component="span" className={pick(classes, 'word')}>
      {children}
    </Box>
  );
}

/**
The picked tile's handles, on its edges and corners and never over the middle
of what it shows: the move grip and the size steps on the left, settings and
remove top right, the resize corner bottom right. Each is at least a handle
(64 pixels on the wall at 2560, scaled with the window).
*/
function PickedHandles({
  tile,
  isMoving,
  hasRuler,
}: {
  tile: MockTile;
  isMoving: boolean;
  hasRuler: boolean;
}) {
  return (
    <>
      {hasRuler ? (
        <>
          <Box
            className={pick(classes, 'ref')}
            style={{ width: 72, height: 72, top: -36, right: 240 }}
          >
            72
          </Box>
          <Box
            className={pick(classes, 'ref')}
            style={{ width: 72, height: 72, bottom: -36, left: 330 }}
          >
            72
          </Box>
        </>
      ) : null}
      <Box className={pick(classes, 'topLeft')}>
        <Button
          kind={isMoving ? 'quiet' : 'primary'}
          className={pick(classes, 'grip')}
          aria-label={isMoving ? 'Cancel move' : `Move ${tile.name}`}
        >
          <Icon of={isMoving ? IconX : IconArrowsMove} size="lg" />
          <Word>{isMoving ? 'Cancel' : 'Move'}</Word>
        </Button>
      </Box>
      {isMoving ? null : (
        <>
          <Panel kind="surface" radius="xl" shadow="md" className={pick(classes, 'topRight')}>
            <IconButton
              kind="ghost"
              className={pick(classes, 'handle')}
              label={`Settings for ${tile.name}`}
              icon={IconAdjustmentsHorizontal}
            />
            <IconButton
              kind="soft-danger"
              className={pick(classes, 'handle')}
              label={`Remove ${tile.name}`}
              icon={IconTrash}
            />
          </Panel>
          <Panel kind="surface" radius="xl" shadow="md" className={pick(classes, 'bottomLeft')}>
            <IconButton
              kind="ghost"
              className={pick(classes, 'handle')}
              label="Smaller"
              icon={IconMinus}
            />
            <Text kind="strong" className={pick(classes, 'sizeText')}>
              {tile.size}
            </Text>
            <IconButton
              kind="ghost"
              className={pick(classes, 'handle')}
              label="Bigger"
              icon={IconPlus}
            />
          </Panel>
          <IconButton
            kind="primary"
            radius="xl"
            className={pick(classes, 'corner')}
            label={`Drag to resize ${tile.name}`}
            icon={IconArrowsDiagonal}
          />
        </>
      )}
    </>
  );
}

/**
Where a picked tile can go, drawn over a tile or an empty cell once Move is
tapped. Tapping it puts the tile there.
*/
function Target({ name }: { name: string }) {
  return (
    <Box className={pick(classes, 'target')}>
      <Button
        kind="primary"
        className={pick(classes, 'targetButton')}
        aria-label={`Move here, before ${name}`}
      >
        <Icon of={IconArrowDown} size="lg" />
        <Box component="span" className={pick(classes, 'targetWord')}>
          Here
        </Box>
      </Button>
    </Box>
  );
}

/**
One tile while arranging: a light outline when it is not picked, its handles
when it is. Tapping a tile picks it.
*/
function ArrangedTile({
  tile,
  isPicked,
  isMoving,
  isDragged,
  hasRuler,
}: {
  tile: MockTile;
  isPicked: boolean;
  isMoving: boolean;
  isDragged: boolean;
  hasRuler: boolean;
}) {
  return (
    <Box
      className={pick(classes, 'slot')}
      data-picked={isPicked || undefined}
      data-moving={(isMoving && isPicked) || undefined}
      data-dim={(isMoving && !isPicked) || undefined}
      data-dragged={isDragged || undefined}
      style={{ gridColumn: `span ${tile.cols}`, gridRow: `span ${tile.rows}` }}
    >
      {isDragged ? null : (
        <Tile
          label={tile.name}
          h="100%"
          {...(tile.tone && { tone: tile.tone })}
          {...(tile.color && { color: tile.color })}
        >
          {tile.body}
        </Tile>
      )}
      {isPicked && !isDragged ? (
        <PickedHandles tile={tile} isMoving={isMoving} hasRuler={hasRuler} />
      ) : null}
      {isMoving && !isPicked ? <Target name={tile.name} /> : null}
    </Box>
  );
}

/**
The dashed cell after the last tile: option D's "Add a tile", the same part
the Goals page draws for "Add a widget". While moving it is a target too.
*/
function AddSlot({ isMoving }: { isMoving: boolean }) {
  if (isMoving) {
    return (
      <Box className={pick(classes, 'emptyCell')}>
        <Target name="the end" />
      </Box>
    );
  }
  return (
    <Panel component="button" type="button" kind="dashed" className={pick(classes, 'addSlot')}>
      <Stack align="center" justify="center" gap="xs" h="100%">
        <Icon of={IconPlus} size="lg" tone="quiet" />
        <Text tone="quiet">Add a tile</Text>
      </Stack>
    </Panel>
  );
}

/**
The rare things, behind one More: whether it is saved, only on this screen,
the grid and the schedule. Option D puts "Add a tile" first.
*/
function MoreItems({ option }: { option: Option }) {
  return (
    <Menu.Dropdown>
      <Menu.Label>
        <Group gap="xs">
          <Icon of={IconCheck} size="xs" />
          Saved for every screen
        </Group>
      </Menu.Label>
      {option === 'd' ? (
        <>
          <Menu.Item leftSection={<Icon of={IconPlus} />}>Add a tile</Menu.Item>
          <Menu.Divider />
        </>
      ) : null}
      <Menu.Item leftSection={<Icon of={IconDeviceDesktop} />}>Only on this screen</Menu.Item>
      <Menu.Item
        leftSection={<Icon of={IconGridDots} />}
        rightSection={<Text tone="quiet">6 × 3</Text>}
      >
        Grid size
      </Menu.Item>
      <Menu.Item leftSection={<Icon of={IconClock} />}>Schedule</Menu.Item>
    </Menu.Dropdown>
  );
}

/**
Option C: the pill in the bottom right corner, above the dock. Done is the
one loud button; Add a tile and More sit beside it. No title, no hint.
*/
function CornerPill({ isMenuOpen }: { isMenuOpen: boolean }) {
  const bottom = useDockHeight();
  return (
    <Panel
      kind="outlined"
      radius="xl"
      shadow="md"
      className={pick(classes, 'pill')}
      style={{ bottom }}
    >
      <Button kind="quiet" px="sm" aria-label="Add a tile" leftSection={<Icon of={IconPlus} />}>
        <Box component="span" visibleFrom="sm">
          Add a tile
        </Box>
      </Button>
      <Menu position="top-end" shadow="md" width={280} {...(isMenuOpen && { opened: true })}>
        <Menu.Target>
          <Button kind="quiet" px="sm" aria-label="More" leftSection={<Icon of={IconDots} />}>
            <Box component="span" visibleFrom="sm">
              More
            </Box>
          </Button>
        </Menu.Target>
        <MoreItems option="c" />
      </Menu>
      <Button kind="primary" px="lg" leftSection={<Icon of={IconCheck} />}>
        Done
      </Button>
    </Panel>
  );
}

/**
The dock's height, so what sits above it never covers it. A mockup only: the
band is the fixed element at the bottom of the screen.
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

/**
The header's own controls. `lead` is what arranging puts first: nothing in C
(Done is in the pill), Done and More in D, where Arrange is when nobody is
arranging.
*/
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
Option D's lead: Done in the Arrange button's spot, then More.
*/
function DoneAndMore({ isMenuOpen }: { isMenuOpen: boolean }) {
  return (
    <Group gap="sm" wrap="nowrap" className={pick(classes, 'lead')}>
      <Button kind="primary" className={pick(classes, 'big')} leftSection={<Icon of={IconCheck} />}>
        Done
      </Button>
      <Menu position="bottom-end" shadow="md" width={280} {...(isMenuOpen && { opened: true })}>
        <Menu.Target>
          <IconButton
            kind="quiet"
            className={pick(classes, 'handle')}
            label="More"
            icon={IconDots}
          />
        </Menu.Target>
        <MoreItems option="d" />
      </Menu>
    </Group>
  );
}

/**
Dragging still works: the tile follows the finger, its place stays as a
dashed hole, and the board scrolls while the finger rests at an edge. The
band at the bottom edge shows where that starts.
*/
function DragLayer() {
  const bottom = useDockHeight();
  const leave = tiles.find((tile) => tile.id === 'leave');
  if (!leave) return null;
  return (
    <>
      <Box className={pick(classes, 'ghost')} style={{ bottom: `calc(${bottom}px + 4vh)` }}>
        <Tile label={leave.name} h="100%">
          {leave.body}
        </Tile>
      </Box>
      <Box className={pick(classes, 'scrollEdge')} style={{ bottom }} aria-hidden>
        <Icon of={IconChevronsDown} size="lg" />
      </Box>
    </>
  );
}

/**
Arrange mode, round 2. The query picks the state: `?tile=leave` picks a tile,
`?menu=1` opens More, `?move=1|2|3` are the three frames of tap-to-move,
`?drag=1` is a tile being dragged near the bottom edge, `?ruler=1` draws
72 pixel squares beside the picked tile's handles.
*/
function ArrangeMockup2({ option }: { option: Option }) {
  const [parameters] = useSearchParams();
  const move = parameters.get('move');
  const isDragging = parameters.get('drag') === '1';
  const picked =
    move || isDragging || parameters.get('ruler') ? 'leave' : (parameters.get('tile') ?? undefined);
  const isMoving = move === '2';
  const isMenuOpen = parameters.get('menu') === '1';
  const hasRuler = parameters.get('ruler') === '1';
  const header = (
    <WallHeader
      time="6:30"
      period="pm"
      date="Tuesday, December 22"
      pills={[]}
      aside={<HeaderTools lead={option === 'd' ? <DoneAndMore isMenuOpen={isMenuOpen} /> : null} />}
    />
  );
  return (
    <WallScreen active="/" nav={nav} people={people} header={header}>
      <Box className={pick(classes, 'board')}>
        {ordered(move === '3').map((tile) => (
          <ArrangedTile
            key={tile.id}
            tile={tile}
            isPicked={picked === tile.id}
            isMoving={isMoving}
            isDragged={isDragging && tile.id === 'leave'}
            hasRuler={hasRuler}
          />
        ))}
        {option === 'd' || isMoving ? <AddSlot isMoving={isMoving} /> : null}
      </Box>
      {option === 'c' ? <CornerPill isMenuOpen={isMenuOpen} /> : null}
      {option === 'c' ? <Box className={pick(classes, 'pillRoom')} aria-hidden /> : null}
      {isDragging ? <DragLayer /> : null}
    </WallScreen>
  );
}

/**
Option C: a small pill in the bottom right corner, above the dock.
*/
export function ArrangeMockupC() {
  return <ArrangeMockup2 option="c" />;
}

/**
Option D: no bar. Arrange turns into Done where it was.
*/
export function ArrangeMockupD() {
  return <ArrangeMockup2 option="d" />;
}
