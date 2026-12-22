import { Box, Group, Stack } from '@mantine/core';
import { IconEyeOff, IconLock } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import {
  Badge,
  Button,
  everyday,
  Icon,
  Notice,
  Panel,
  Text,
  ThemedMantine,
  Tile,
  Title,
} from '@/shared/ds';

/**
The two shapes the sheet draws each state in, in wall pixels: one cell, and
two by two. The wall cell is 300 wide.
*/
const smallTile = { w: 300, h: 300 } as const;
const largeTile = { w: 620, h: 440 } as const;

type Shape = 'small' | 'large';

/**
The proposed locked and hidden notices. Notice has no kinds for these yet;
they are drawn here in the same dashed panel so the sheet shows the
whole set. Wording is final, see the notes beside each state.
*/
function Proposed({
  icon,
  title,
  detail,
  action,
  shape,
}: {
  icon: ReactNode;
  title: string;
  detail?: string;
  action?: ReactNode;
  shape: Shape;
}) {
  return (
    <Panel kind="dashed" p={shape === 'small' ? 'md' : 'xl'} role="status">
      <Stack gap="xs" align="center" ta="center">
        {icon}
        <Title order={4}>{title}</Title>
        {detail ? <Text tone="quiet">{detail}</Text> : null}
        {action}
      </Stack>
    </Panel>
  );
}

interface StateDrawing {
  id: string;
  name: string;
  /**
  What exists today and what I would change.
  */
  today: string;
  change: string;
  draw: (shape: Shape) => ReactNode;
}

const retry = (
  <Button kind="quiet" size="compact-sm">
    Try again
  </Button>
);

const stateDrawings: readonly StateDrawing[] = [
  {
    id: 'loading',
    name: 'Loading',
    today: 'Notice "loading": spinner and the word Loading.',
    change: 'None.',
    draw: () => <Notice kind="loading" title="Loading" />,
  },
  {
    id: 'error',
    name: 'Error, with Try again',
    today: 'Notice "error": "This did not load", the server\'s message, Try again.',
    change:
      'On a small tile, drop the server message to one short line and make the Try again button the full width of the tile so a thumb finds it.',
    draw: (shape) => (
      <Notice
        kind="error"
        title="This did not load"
        detail={
          shape === 'small'
            ? 'The server did not answer.'
            : 'The budget service did not answer. Nothing is lost.'
        }
        action={retry}
      />
    ),
  },
  {
    id: 'empty',
    name: 'Empty',
    today: 'Notice "empty": smile, the tile\'s own title and one sentence.',
    change: 'None. Each tile still owes its own words: what is empty and what to do.',
    draw: (shape) => (
      <Notice
        kind="empty"
        title="No dinner planned"
        {...(shape === 'large' ? { detail: 'Pick one on Meals and it shows up here.' } : {})}
      />
    ),
  },
  {
    id: 'not-connected',
    name: 'Not connected',
    today:
      'Notice "not-connected" exists, with a plug icon. The tile does not draw it yet (COL-157).',
    change:
      'Say what to connect and where, and give a parent a button that goes there. Anyone else is told who to ask. No button for a kid.',
    draw: (shape) => (
      <Notice
        kind="not-connected"
        title="Budget not connected"
        detail={
          shape === 'small'
            ? 'Connect YNAB under Admin, then Connections.'
            : 'Connect YNAB under Admin, then Connections. This tile fills in by itself once it is.'
        }
        action={
          <Button kind="quiet" size="compact-sm">
            Open Connections
          </Button>
        }
      />
    ),
  },
  {
    id: 'locked',
    name: 'Locked behind the PIN',
    today: 'No notice kind. The tile falls through to the generic error on a 423.',
    change:
      'New kind "locked": a key icon, "For parents", and a button that opens the PIN pad. It shows only on a tile already on screen when the PIN runs out. A wall with nobody signed in does not draw parents-only tiles at all (docs/visibility.md).',
    draw: (shape) => (
      <Proposed
        shape={shape}
        icon={<Icon of={IconLock} />}
        title="For parents"
        detail={
          shape === 'small' ? 'Enter your PIN.' : 'Tap the key at the top, or enter your PIN here.'
        }
        action={
          <Button kind="quiet" size="compact-sm">
            Enter PIN
          </Button>
        }
      />
    ),
  },
  {
    id: 'hidden',
    name: 'Not shown here',
    today: 'The Money tiles write "Not shown here" by hand.',
    change:
      'New kind "hidden", quieter than the rest: eye-off icon, the title and nothing else. No sentence, no button, so it never hints at what is hidden or who could see it.',
    draw: (shape) => (
      <Proposed shape={shape} icon={<Icon of={IconEyeOff} />} title="Not shown here" />
    ),
  },
];

const tileSize = { small: smallTile, large: largeTile } as const;

/**
One state in a tile of the given shape. The label is real; the body is the state.
*/
function StateTile({ state, shape }: { state: StateDrawing; shape: Shape }) {
  const size = tileSize[shape];
  return (
    <Box style={{ width: size.w, height: size.h, flexShrink: 0 }}>
      <Tile label={shape === 'small' ? 'Budget' : 'This month’s budget'} h="100%">
        <Stack flex={1} justify="center">
          {state.draw(shape)}
        </Stack>
      </Tile>
    </Box>
  );
}

/**
The tile states, drawn once: each state in a small and a large tile, with what
exists today, what I would change, and the gallery's not-connected preview.
Sample data only.
*/
export function TileStatesMockup() {
  return (
    <ThemedMantine surface={everyday}>
      <Stack p="xl" gap="xl" style={{ width: 1700 }}>
        <Stack gap="xs">
          <Title order={1}>Tile states</Title>
          <Text tone="quiet">
            Every tile draws these the same way, through the shared tile. A small tile is one cell,
            a large tile is two by two. Sample content.
          </Text>
        </Stack>
        <Stack gap="xl">
          {stateDrawings.map((state) => (
            <Group key={state.id} align="flex-start" gap="xl" wrap="nowrap" data-state={state.id}>
              <Stack style={{ width: 420 }} gap="xs" flex="none">
                <Title order={2}>{state.name}</Title>
                <Text kind="label">Today</Text>
                <Text>{state.today}</Text>
                <Text kind="label">Change</Text>
                <Text>{state.change}</Text>
              </Stack>
              <Stack gap="xs" flex="none">
                <Text kind="label">Small</Text>
                <StateTile state={state} shape="small" />
              </Stack>
              <Stack gap="xs" flex="none">
                <Text kind="label">Large</Text>
                <StateTile state={state} shape="large" />
              </Stack>
            </Group>
          ))}
        </Stack>
        <Stack gap="md" data-state="gallery">
          <Title order={2}>Not connected, in the gallery</Title>
          <Text>
            A tile that needs a connection is still offered when a parent is adding tiles. Its
            preview is the not-connected notice, with a note so it is clear why it looks empty. Add
            works, so the board can be arranged before the key arrives.
          </Text>
          <Group gap="xl" align="flex-start">
            <Panel kind="surface" p="lg" style={{ width: 420 }}>
              <Stack gap="md">
                <Group justify="space-between" wrap="nowrap">
                  <Title order={3}>Budget this month</Title>
                  <Badge tone="plain">Not connected</Badge>
                </Group>
                <Box style={{ height: 300 }}>
                  <Tile label="Budget" h="100%">
                    <Stack flex={1} justify="center">
                      <Notice
                        kind="not-connected"
                        title="Budget not connected"
                        detail="Connect YNAB under Admin, then Connections."
                      />
                    </Stack>
                  </Tile>
                </Box>
                <Text tone="quiet">How each spending category is doing, month by month.</Text>
                <Button>Add to this board</Button>
              </Stack>
            </Panel>
            <Panel kind="surface" p="lg" style={{ width: 420 }}>
              <Stack gap="md">
                <Group justify="space-between" wrap="nowrap">
                  <Title order={3}>Dinner tonight</Title>
                  <Badge tone="good">Ready</Badge>
                </Group>
                <Box style={{ height: 300 }}>
                  <Tile label="Dinner" h="100%">
                    <Stack flex={1} justify="center" align="center">
                      <Title order={3}>Tacos</Title>
                      <Text tone="quiet">Sample preview, not your meals.</Text>
                    </Stack>
                  </Tile>
                </Box>
                <Text tone="quiet">What is for dinner, and who is cooking.</Text>
                <Button>Add to this board</Button>
              </Stack>
            </Panel>
          </Group>
        </Stack>
      </Stack>
    </ThemedMantine>
  );
}
