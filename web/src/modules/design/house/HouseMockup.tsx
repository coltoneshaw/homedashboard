import { Box, Group, SimpleGrid, Stack, Switch } from '@mantine/core';
import {
  IconCarGarage,
  IconCheck,
  IconDoor,
  IconLock,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlus,
  IconPower,
  IconSun,
  IconTemperature,
  IconVideoOff,
  IconX,
} from '@tabler/icons-react';
import { useSearchParams } from 'react-router';
import {
  Badge,
  Button,
  Callout,
  Dialog,
  Icon,
  IconButton,
  Notice,
  PageBar,
  Panel,
  PersonAvatar,
  PinPad,
  samplePeople,
  Text,
  Tile,
  TileGrid,
  Title,
  WallScreen,
} from '@/shared/ds';
import { mockupNav } from '../mockups/mockupNav';
import {
  allFine,
  notFine,
  sampleCameras,
  sampleRoomLights,
  sampleScenes,
  sampleSpeakers,
} from './houseSample';
import type { Check } from './houseSample';

const family = samplePeople.map((person) => ({
  id: person.id,
  name: person.name,
  color: person.color,
  left: person.left,
}));

const sceneIcons = [IconMovie, IconMoon, IconSun, IconPower] as const;

/**
The glance: one line of three checks. Fine is the family yellow with ticks;
not fine puts only what is wrong in coral, first and biggest.
*/
function Glance({ checks, isSmall = false }: { checks: readonly Check[]; isSmall?: boolean }) {
  const wrong = checks.filter((check) => !check.isFine);
  const isFine = wrong.length === 0;
  if (isSmall) {
    return (
      <Stack gap="xs" align="center" justify="center" flex={1} ta="center">
        <Icon of={isFine ? IconCheck : IconX} size="xl" />
        <Title order={2}>{isFine ? 'House is fine' : `${wrong.length} to check`}</Title>
      </Stack>
    );
  }
  return (
    <Stack gap="lg" flex={1} justify="center">
      <Group gap="md" wrap="nowrap">
        <Icon of={isFine ? IconCheck : IconX} size="xl" />
        <Title order={1}>{isFine ? 'The house is fine' : `${wrong.length} things to check`}</Title>
      </Group>
      <Stack gap="xs">
        {(isFine ? checks : [...wrong, ...checks.filter((check) => check.isFine)]).map((check) => (
          <Panel key={check.id} kind={check.isFine ? 'lane' : 'urgent'} p="md">
            <Group gap="sm" wrap="nowrap">
              <Icon of={check.isFine ? IconCheck : IconX} />
              <Text size="xl" kind="strong">
                {check.isFine ? check.fine : check.notFine}
              </Text>
            </Group>
          </Panel>
        ))}
      </Stack>
    </Stack>
  );
}

function GlanceTile({ checks, size }: { checks: readonly Check[]; size: '1x1' | '2x2' | '2x1' }) {
  const isFine = checks.every((check) => check.isFine);
  return (
    <Tile
      label="House"
      size={size}
      tone={isFine ? 'sun' : 'plain'}
      isRaised={!isFine}
      {...(isFine ? {} : { badge: checks.filter((check) => !check.isFine).length })}
    >
      <Glance checks={checks} isSmall={size === '1x1'} />
    </Tile>
  );
}

/**
A control that needs a parent's PIN for a kid: marked with a small lock.
*/
function PinMarked({ children }: { children: string }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Icon of={IconLock} size="sm" tone="quiet" />
      <span>{children}</span>
    </Group>
  );
}

function ControlRow({
  icon,
  title,
  status,
  action,
}: {
  icon: typeof IconDoor;
  title: string;
  status: string;
  action: string;
}) {
  return (
    <Panel kind="lane" p="sm">
      <Group wrap="nowrap" gap="md">
        <Icon of={icon} size="xl" />
        <Stack gap={0} flex={1}>
          <Text kind="strong" size="lg">
            {title}
          </Text>
          <Text size="sm" tone="quiet">
            {status}
          </Text>
        </Stack>
        <Button kind="quiet">
          <PinMarked>{action}</PinMarked>
        </Button>
      </Group>
    </Panel>
  );
}

function HousePageBody({ checks }: { checks: readonly Check[] }) {
  return (
    <TileGrid columns={{ base: 1, md: 4 }} wallColumns={6} rows="fit">
      <GlanceTile checks={checks} size="2x2" />
      <Tile label="Doors, garage, heat" hint="A parent's PIN to change" size="2x2">
        <Stack gap="sm">
          <ControlRow icon={IconDoor} title="Front door" status="Locked" action="Unlock" />
          <ControlRow
            icon={IconCarGarage}
            title="Garage"
            status={checks[1]?.isFine ? 'Shut' : 'Open for 40 minutes'}
            action={checks[1]?.isFine ? 'Open' : 'Close'}
          />
          <Panel kind="lane" p="sm">
            <Group wrap="nowrap" gap="md">
              <Icon of={IconTemperature} size="xl" />
              <Stack gap={0} flex={1}>
                <Text kind="strong" size="lg">
                  68° inside
                </Text>
                <Text size="sm" tone="quiet">
                  Heating to 70°
                </Text>
              </Stack>
              <IconButton label="Cooler (needs a PIN)" icon={IconMinus} />
              <IconButton label="Warmer (needs a PIN)" icon={IconPlus} />
              <Icon of={IconLock} size="sm" tone="quiet" />
            </Group>
          </Panel>
        </Stack>
      </Tile>
      <Tile label="Scenes" hint="One tap sets the house" size="2x1">
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
          {sampleScenes.map((name, index) => (
            <Button key={name} kind="quiet" leftSection={<Icon of={sceneIcons[index] ?? IconPower} />}>
              {name}
            </Button>
          ))}
        </SimpleGrid>
      </Tile>
      <Tile label="Lights" hint="4 of 13 on" size="2x2">
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
          {sampleRoomLights.map((room) => (
            <Switch
              key={room.room}
              size="lg"
              color="sun"
              label={`${room.room} (${room.on} of ${room.total})`}
              checked={room.on > 0}
              readOnly
            />
          ))}
        </SimpleGrid>
      </Tile>
      <Tile label="Speakers" hint="1 playing" size="2x1">
        <Stack gap="xs">
          {sampleSpeakers.map((speaker) => (
            <Group key={speaker.room} justify="space-between" wrap="nowrap">
              <Text kind="strong">{speaker.room}</Text>
              <Text tone="quiet">{speaker.track}</Text>
            </Group>
          ))}
        </Stack>
      </Tile>
      <Tile label="Cameras" hint="No pictures yet" size="2x1">
        <SimpleGrid cols={{ base: 2, sm: 4 }} spacing="sm">
          {sampleCameras.map((camera) => (
            <Panel key={camera} kind="contrast" p="md">
              <Stack gap="xs" align="center">
                <Icon of={IconVideoOff} size="lg" />
                <Text kind="strong" size="sm">
                  {camera}
                </Text>
              </Stack>
            </Panel>
          ))}
        </SimpleGrid>
      </Tile>
    </TileGrid>
  );
}

type Who = 'kid' | 'parent';

/**
The PIN step over the House page: what the pad says, who is asking, and what
happens after.
*/
function PinStep({ who, what, isScene = false }: { who: Who; what: string; isScene?: boolean }) {
  const person = who === 'kid' ? samplePeople[3] : samplePeople[1];
  return (
    <Dialog opened onClose={() => undefined} centered size="md" title={`${what} needs a parent's PIN`}>
      <Stack gap="md" align="center">
        <Group gap="sm">
          <PersonAvatar name={person.name} color={person.color} size="sm" />
          <Text>
            {who === 'kid'
              ? `${person.name}, ask a parent to type theirs.`
              : `${person.name}, type your PIN.`}
          </Text>
        </Group>
        {isScene ? (
          <Callout kind="info" title="This scene also unlocks the back door">
            Lights and speakers set straight away. The door waits for the PIN.
          </Callout>
        ) : null}
        <PinPad onComplete={() => undefined} />
        <Group>
          <Button kind="quiet">Not now</Button>
          {who === 'kid' ? (
            <Badge tone="plain">Lights, scenes and speakers need no PIN</Badge>
          ) : null}
        </Group>
      </Stack>
    </Dialog>
  );
}

function NotConnected() {
  return (
    <TileGrid columns={{ base: 1, md: 4 }} wallColumns={6} rows="fit">
      <Tile tone="group" size="6x2" name="Not connected">
        <Notice
          kind="not-connected"
          title="House is not connected yet"
          detail="Lights, doors, the garage, speakers and cameras show up here once Home Assistant is connected. A parent adds the key in Admin."
          action={<Button kind="quiet">Open Admin</Button>}
        />
      </Tile>
      <Tile label="House" size="2x2" tone="quiet">
        <Notice kind="not-connected" title="Not connected" detail="No check can be made yet." />
      </Tile>
      <Tile label="House" size="1x1" tone="quiet">
        <Notice kind="not-connected" title="Not connected" />
      </Tile>
    </TileGrid>
  );
}

/**
The wall as it looks with the glance as a tile among other tiles.
*/
function GlanceOnWall({ checks }: { checks: readonly Check[] }) {
  return (
    <TileGrid columns={{ base: 1, md: 4 }} wallColumns={6} rows="fit">
      <GlanceTile checks={checks} size="2x2" />
      <GlanceTile checks={checks} size="1x1" />
      <Tile label="Tonight" size="2x1" tone="quiet">
        <Text size="lg">Tacos at 6, bedtime at 8 (sample tile)</Text>
      </Tile>
      <Tile label="Chores" size="2x1" tone="quiet">
        <Text size="lg">3 of 5 done (sample tile)</Text>
      </Tile>
    </TileGrid>
  );
}

/**
Draft of the House screen for approval. Sample data only; nothing here is
connected to Home Assistant. `?view=` picks what is drawn: glance-fine,
glance-wrong, house, house-wrong, pin-kid, pin-parent, pin-scene,
not-connected.
*/
export function HouseMockup() {
  const [query] = useSearchParams();
  const view = query.get('view') ?? 'house';
  const checks = view === 'pin-kid' || view.endsWith('wrong') ? notFine : allFine;
  let body;
  if (view === 'glance-fine' || view === 'glance-wrong') {
    body = <GlanceOnWall checks={checks} />;
  } else if (view === 'not-connected') {
    body = <NotConnected />;
  } else {
    body = <HousePageBody checks={checks} />;
  }
  return (
    <WallScreen
      active="/house"
      nav={mockupNav}
      people={family}
      header={
        <PageBar
          title={view.startsWith('glance') ? 'Today' : 'House'}
          actions={
            view.startsWith('pin') ? (
              <Badge tone="plain">Signed in as the wall</Badge>
            ) : (
              <Box />
            )
          }
        />
      }
    >
      {body}
      {view === 'pin-kid' ? <PinStep who="kid" what="Opening the garage" /> : null}
      {view === 'pin-parent' ? <PinStep who="parent" what="Unlocking the front door" /> : null}
      {view === 'pin-scene' ? <PinStep who="kid" what="Good morning" isScene /> : null}
    </WallScreen>
  );
}
