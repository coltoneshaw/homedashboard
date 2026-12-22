import { Box, Group, SimpleGrid, Stack, Switch } from '@mantine/core';
import {
  IconCarGarage,
  IconBulb,
  IconBulbOff,
  IconChevronDown,
  IconChevronUp,
  IconHomeCheck,
  IconHomeExclamation,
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

const checkIcons = { doors: IconDoor, garage: IconCarGarage, 'left-on': IconBulb } as const;
const shortWords = { doors: 'Doors', garage: 'Garage', 'left-on': 'Lights' } as const;
const shortWrong = { doors: 'Unlocked', garage: 'Open', 'left-on': 'On' } as const;
const shortFine = { doors: 'Locked', garage: 'Shut', 'left-on': 'Off' } as const;

/**
One round mark per check: dark with the thing's own picture when it is fine,
coral when it is not.
*/
function Mark({ check, isLarge }: { check: Check; isLarge: boolean }) {
  const id = check.id as keyof typeof checkIcons;
  return (
    <Stack gap="xs" align="center" flex={1}>
      <Panel kind={check.isFine ? 'contrast' : 'urgent'} p={isLarge ? 'lg' : 'sm'} radius="xl">
        <Icon of={checkIcons[id]} size={isLarge ? 'xl' : 'lg'} />
      </Panel>
      <Text kind="strong" size={isLarge ? 'lg' : 'sm'}>
        {shortWords[id]}
      </Text>
      <Text tone="quiet" size={isLarge ? 'md' : 'sm'}>
        {check.isFine ? shortFine[id] : shortWrong[id]}
      </Text>
    </Stack>
  );
}

/**
The glance: a house with a verdict on top and three round marks under it.
Fine is one calm sentence. Not fine says what, in words, and the marks that
are fine step back.
*/
function Glance({ checks, isSmall = false }: { checks: readonly Check[]; isSmall?: boolean }) {
  const wrong = checks.filter((check) => !check.isFine);
  const isFine = wrong.length === 0;
  if (isSmall) {
    return (
      <Stack gap="xs" align="center" justify="center" flex={1} ta="center">
        <Icon of={isFine ? IconHomeCheck : IconHomeExclamation} size="xl" />
        <Title order={3}>{isFine ? 'All good' : `${wrong.length} need you`}</Title>
      </Stack>
    );
  }
  return (
    <Stack gap="xl" flex={1} justify="center">
      <Stack gap="xs">
        <Group gap="sm" wrap="nowrap">
          <Icon of={isFine ? IconHomeCheck : IconHomeExclamation} size="xl" />
          <Title order={1}>{isFine ? 'All good' : `${wrong.length} need you`}</Title>
        </Group>
        <Text size="lg">
          {isFine
            ? 'Doors locked, garage shut, nothing left on.'
            : 'The rest of the house is fine.'}
        </Text>
      </Stack>
      {isFine ? null : (
        <Stack gap="sm">
          {wrong.map((check) => (
            <Panel key={check.id} kind="urgent" p="md">
              <Text size="xl" kind="strong">
                {check.notFine}
              </Text>
            </Panel>
          ))}
        </Stack>
      )}
      <Group gap="md" wrap="nowrap" align="flex-start">
        {checks.map((check) => (
          <Mark key={check.id} check={check} isLarge />
        ))}
      </Group>
    </Stack>
  );
}

function GlanceTile({ checks, size }: { checks: readonly Check[]; size: '1x1' | '2x2' | '2x1' }) {
  const isFine = checks.every((check) => check.isFine);
  return (
    <Tile label="House" size={size} tone={isFine ? 'sun' : 'plain'} isRaised={!isFine}>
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

/**
One room of lights. The row is the whole room: its bulbs show how many are on
(a lit bulb for each) and the switch turns them all on or off. The arrow opens
the room to switch each light by its own name.
*/
function lightsSummary(on: number, total: number) {
  if (on === 0) return 'All off';
  if (on === total) return 'All on';
  return `${on} on, ${total - on} off`;
}

function RoomLights({ room }: { room: (typeof sampleRoomLights)[number] }) {
  const isOpen = room.room === 'Kitchen';
  const onCount = room.lights.filter((light) => light.isOn).length;
  return (
    <Panel kind="lane" p="sm">
      <Stack gap="sm">
        <Group wrap="nowrap" gap="md">
          <Stack gap={0} flex={1}>
            <Text kind="strong" size="lg">
              {room.room}
            </Text>
            <Text size="sm" tone="quiet">
              {lightsSummary(onCount, room.lights.length)}
            </Text>
          </Stack>
          <Group gap="xs" wrap="nowrap">
            {room.lights.map((light) => (
              <Icon
                key={light.name}
                of={light.isOn ? IconBulb : IconBulbOff}
                {...(light.isOn ? {} : { tone: 'quiet' as const })}
              />
            ))}
          </Group>
          <Switch
            size="lg"
            color="sun"
            checked={onCount > 0}
            readOnly
            aria-label={`${room.room} lights`}
          />
          <IconButton
            label={isOpen ? 'Hide the lights' : 'Show each light'}
            icon={isOpen ? IconChevronUp : IconChevronDown}
          />
        </Group>
        {isOpen ? (
          <Stack gap="xs" pl="md">
            {room.lights.map((light) => (
              <Group key={light.name} justify="space-between" wrap="nowrap">
                <Group gap="sm" wrap="nowrap">
                  <Icon
                    of={light.isOn ? IconBulb : IconBulbOff}
                    {...(light.isOn ? {} : { tone: 'quiet' as const })}
                  />
                  <Text>{light.name}</Text>
                </Group>
                <Switch
                  size="md"
                  color="sun"
                  checked={light.isOn}
                  readOnly
                  aria-label={light.name}
                />
              </Group>
            ))}
          </Stack>
        ) : null}
      </Stack>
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
            <Button
              key={name}
              kind="quiet"
              leftSection={<Icon of={sceneIcons[index] ?? IconPower} />}
            >
              {name}
            </Button>
          ))}
        </SimpleGrid>
      </Tile>
      <Tile
        label="Lights"
        hint="4 on right now"
        size="2x2"
        actions={<Button kind="quiet">All off</Button>}
      >
        <Stack gap="sm">
          {sampleRoomLights.map((room) => (
            <RoomLights key={room.room} room={room} />
          ))}
        </Stack>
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
The PIN step over the House page. The title says what is about to happen as a
question, the line under says what is needed in plain words, and anyone can
cancel.
*/
function PinStep({ who, what, isScene = false }: { who: Who; what: string; isScene?: boolean }) {
  const person = who === 'kid' ? samplePeople[3] : samplePeople[1];
  return (
    <Dialog opened onClose={() => undefined} centered size="md" title={`${what}?`}>
      <Stack gap="md" align="center">
        <Group gap="sm" wrap="nowrap">
          <PersonAvatar name={person.name} color={person.color} size="sm" />
          <Text>
            {who === 'kid'
              ? "That one's for a grown-up. Ask Mom or Dad to type their PIN."
              : 'Type your PIN to go ahead.'}
          </Text>
        </Group>
        {isScene ? (
          <Callout kind="info" title="Lights and music start now">
            The back door stays locked until a grown-up types their PIN.
          </Callout>
        ) : null}
        <PinPad onComplete={() => undefined} />
        <Button kind="quiet">Cancel</Button>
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
            view.startsWith('pin') ? <Badge tone="plain">Signed in as the wall</Badge> : <Box />
          }
        />
      }
    >
      {body}
      {view === 'pin-kid' ? <PinStep who="kid" what="Open the garage" /> : null}
      {view === 'pin-parent' ? <PinStep who="parent" what="Unlock the front door" /> : null}
      {view === 'pin-scene' ? <PinStep who="kid" what="Start Good morning" isScene /> : null}
    </WallScreen>
  );
}
