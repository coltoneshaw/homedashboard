import { Box, Group, Select, SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import {
  IconAdjustments,
  IconBulb,
  IconBulbOff,
  IconCarGarage,
  IconDoor,
  IconHome,
  IconHomeCheck,
  IconHomeExclamation,
  IconLock,
  IconLockOpen,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlayerPlay,
  IconPlus,
  IconPower,
  IconSpeakerphone,
  IconSun,
  IconTemperature,
  IconTrash,
  IconVideoOff,
} from '@tabler/icons-react';
import type { ReactNode } from 'react';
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

const cameraMotion = ['Motion at 7:42', 'Motion at 8:15', 'No motion today', 'Motion at 6:58'];

const sceneIcons = [IconMovie, IconMoon, IconSun, IconPower] as const;

/**
The glance's two colours, each a pale tint of the meaning it carries: good is
green, needs a look is coral. The only colours this board adds.
*/
const glanceColors = {
  good: 'var(--mantine-color-green-1)',
  attention: 'var(--mantine-color-coral-1)',
} as const;

const checkIcons = {
  doors: IconLock,
  garage: IconCarGarage,
  'left-on': IconBulbOff,
} as const;

/**
A grid whose rows are only as tall as what is in them, on the wall too: it
sits in a plain box, so it never stretches to fill the screen.
*/
function Rows({
  columns = { base: 2, md: 4 },
  children,
}: {
  columns?: { base: number; md: number };
  children: ReactNode;
}) {
  return (
    <Box>
      <TileGrid columns={columns} wallColumns={6} rows="fit">
        {children}
      </TileGrid>
    </Box>
  );
}

/**
The glance. The tile's colour is the answer, the line says it in words, and
each check is a badge: green when fine, coral when it needs someone.
*/
function GlanceTile({ checks, size }: { checks: readonly Check[]; size: '1x1' | '2x1' }) {
  const wrong = checks.filter((check) => !check.isFine);
  const isFine = wrong.length === 0;
  const verdict = isFine ? 'All good' : `${wrong.length} need you`;
  return (
    <Tile
      label="House"
      size={size}
      color={isFine ? glanceColors.good : glanceColors.attention}
      actions={<IconButton label="Make it yours" icon={IconAdjustments} size="sm" kind="ghost" />}
    >
      <Stack gap="sm">
        <Group gap="sm" wrap="nowrap">
          <Icon of={isFine ? IconHomeCheck : IconHomeExclamation} size="xl" />
          <Stack gap={0} miw={0}>
            <Title order={3}>{verdict}</Title>
            <Text size="xs" tone="quiet">
              Checked just now
            </Text>
          </Stack>
        </Group>
        {size === '2x1' ? (
          <Group gap="xs">
            {checks.map((check) => (
              <Badge
                key={check.id}
                tone={check.isFine ? 'good' : 'attention'}
                leftSection={
                  <Icon of={checkIcons[check.id as keyof typeof checkIcons]} size="xs" />
                }
              >
                {check.isFine ? check.fine : check.notFine}
              </Badge>
            ))}
          </Group>
        ) : null}
      </Stack>
    </Tile>
  );
}

/**
One row of a list of things: its icon, its name, how it is (a badge), and
what can be done to it at the end. A lock or the garage, a speaker.
*/
function ThingRow({
  icon,
  name,
  state,
  isFine = true,
  action,
}: {
  icon: typeof IconDoor;
  name: string;
  state: string;
  isFine?: boolean;
  action: ReactNode;
}) {
  return (
    <Group gap="sm" wrap="nowrap">
      <Icon of={icon} {...(isFine ? { tone: 'quiet' as const } : { tone: 'attention' as const })} />
      <Text kind="strong" size="sm" flex={1} lineClamp={1}>
        {name}
      </Text>
      <Badge size="sm" tone={isFine ? 'plain' : 'attention'}>
        {state}
      </Badge>
      {action}
    </Group>
  );
}

function LocksTile({ checks }: { checks: readonly Check[] }) {
  const isDoorFine = checks[0]?.isFine ?? true;
  const isGarageFine = checks[1]?.isFine ?? true;
  return (
    <Tile label="Doors and garage" hint="A parent's PIN to open" size="2x1">
      <Stack gap="xs">
        <ThingRow
          icon={IconDoor}
          name="Front door"
          state="Locked"
          action={<IconButton label="Unlock the front door" icon={IconLockOpen} size="sm" />}
        />
        <ThingRow
          icon={IconDoor}
          name="Back door"
          state={isDoorFine ? 'Locked' : 'Unlocked'}
          isFine={isDoorFine}
          action={
            <IconButton
              label={isDoorFine ? 'Unlock the back door' : 'Lock the back door'}
              icon={isDoorFine ? IconLockOpen : IconLock}
              size="sm"
            />
          }
        />
        <ThingRow
          icon={IconCarGarage}
          name="Garage"
          state={isGarageFine ? 'Shut' : 'Open 40 min'}
          isFine={isGarageFine}
          action={
            <IconButton
              label={isGarageFine ? 'Open the garage' : 'Close the garage'}
              icon={IconCarGarage}
              size="sm"
            />
          }
        />
      </Stack>
    </Tile>
  );
}

function HeatTile() {
  return (
    <Tile label="Heat" hint="A parent's PIN to change" size="2x1">
      <Group wrap="nowrap" gap="sm">
        <Icon of={IconTemperature} size="xl" tone="quiet" />
        <Stack gap={0} flex={1} miw={0}>
          <Title order={2}>68°</Title>
          <Text size="sm" tone="quiet">
            Heating to 70°
          </Text>
        </Stack>
        <IconButton label="Cooler (needs a PIN)" icon={IconMinus} />
        <Title order={3}>70°</Title>
        <IconButton label="Warmer (needs a PIN)" icon={IconPlus} />
      </Group>
      <Group gap="xs">
        <Badge tone="plain">Upstairs 67°</Badge>
        <Badge tone="plain">Outside 34°</Badge>
        <Badge tone="plain">Humidity 41%</Badge>
      </Group>
    </Tile>
  );
}

/**
One light as a chip to tap, the way Home Assistant's tile card draws it: the
bulb, the name and how bright on one short line. On is the family yellow; off
is a soft lane with a quiet bulb.
*/
function LightChip({ name, isOn, level }: { name: string; isOn: boolean; level: number }) {
  return (
    <UnstyledButton aria-label={`${name}, ${isOn ? 'on' : 'off'}`} aria-pressed={isOn}>
      <Panel kind={isOn ? 'accent' : 'lane'} px="sm" py="xs" radius="md">
        <Group gap="xs" wrap="nowrap">
          <Icon of={isOn ? IconBulb : IconBulbOff} {...(isOn ? {} : { tone: 'quiet' as const })} />
          <Stack gap={0} miw={0}>
            <Text kind="strong" size="sm" lineClamp={1}>
              {name}
            </Text>
            <Text size="xs" {...(isOn ? {} : { tone: 'quiet' as const })}>
              {isOn ? `${level}%` : 'Off'}
            </Text>
          </Stack>
        </Group>
      </Panel>
    </UnstyledButton>
  );
}

function RoomLights({ room }: { room: (typeof sampleRoomLights)[number] }) {
  const onCount = room.lights.filter((light) => light.isOn).length;
  return (
    <Stack gap="xs">
      <Group justify="space-between" wrap="nowrap" gap="xs">
        <Group gap="xs" wrap="nowrap" miw={0}>
          <Text kind="strong" size="sm" lineClamp={1}>
            {room.room}
          </Text>
          <Text size="xs" tone="quiet">
            {onCount === 0 ? 'all off' : `${onCount} on`}
          </Text>
        </Group>
        <IconButton
          label={
            onCount > 0 ? `Turn off the ${room.room} lights` : `Turn on the ${room.room} lights`
          }
          icon={IconPower}
          size="sm"
          kind="ghost"
        />
      </Group>
      <SimpleGrid cols={{ base: 2, sm: 3 }} spacing="xs">
        {room.lights.map((light, index) => (
          <LightChip
            key={light.name}
            name={light.name}
            isOn={light.isOn}
            level={index === 0 ? 100 : 60}
          />
        ))}
      </SimpleGrid>
    </Stack>
  );
}

function LightsTile() {
  return (
    <Tile
      label="Lights"
      hint="4 on"
      size="4x2"
      actions={
        <Button kind="quiet" size="compact-sm">
          All off
        </Button>
      }
    >
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md" verticalSpacing="md">
        {sampleRoomLights.map((room) => (
          <RoomLights key={room.room} room={room} />
        ))}
      </SimpleGrid>
    </Tile>
  );
}

function ScenesTile() {
  return (
    <Tile label="Scenes" size="2x1">
      <SimpleGrid cols={2} spacing="xs">
        {sampleScenes.map((name, index) => (
          <Button
            key={name}
            kind="soft"
            size="sm"
            justify="flex-start"
            leftSection={<Icon of={sceneIcons[index] ?? IconPower} size="sm" />}
          >
            {name}
          </Button>
        ))}
      </SimpleGrid>
    </Tile>
  );
}

function SpeakersTile() {
  return (
    <Tile label="Speakers" hint="1 playing" size="2x1">
      <Stack gap="xs">
        {sampleSpeakers.map((speaker) => (
          <ThingRow
            key={speaker.room}
            icon={IconSpeakerphone}
            name={speaker.room}
            state={speaker.isPlaying ? speaker.track : 'Quiet'}
            action={
              <IconButton label={`Play in ${speaker.room}`} icon={IconPlayerPlay} size="sm" />
            }
          />
        ))}
      </Stack>
    </Tile>
  );
}

function CamerasTile() {
  return (
    <Tile label="Cameras" hint="No pictures yet" size="6x1">
      <SimpleGrid cols={{ base: 2, md: 4 }} spacing="xs" flex={1}>
        {sampleCameras.map((camera, index) => (
          <Panel key={camera} kind="contrast" p="sm" radius="md" h="100%">
            <Stack justify="space-between" h="100%" gap="xs">
              <Group gap="xs" wrap="nowrap">
                <Icon of={IconVideoOff} size="sm" />
                <Text kind="strong" size="sm" lineClamp={1}>
                  {camera}
                </Text>
              </Group>
              <Text size="xs">{cameraMotion[index] ?? 'No motion today'}</Text>
            </Stack>
          </Panel>
        ))}
      </SimpleGrid>
    </Tile>
  );
}

function HousePageBody({ checks }: { checks: readonly Check[] }) {
  return (
    <Stack gap="md" flex={1} mih={0}>
      <Rows>
        <GlanceTile checks={checks} size="2x1" />
        <LocksTile checks={checks} />
        <HeatTile />
      </Rows>
      <Rows>
        <LightsTile />
        <ScenesTile />
        <SpeakersTile />
      </Rows>
      <TileGrid columns={{ base: 2, md: 4 }} wallColumns={6} rows="fit">
        <CamerasTile />
      </TileGrid>
    </Stack>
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
    <Dialog opened onClose={() => undefined} centered size="sm" title={`${what}?`}>
      <Stack gap="sm" align="center">
        <Group gap="sm" wrap="nowrap">
          <PersonAvatar name={person.name} color={person.color} size="sm" />
          <Text size="sm">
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
        <Button kind="quiet" size="sm">
          Cancel
        </Button>
      </Stack>
    </Dialog>
  );
}

const iconChoices = [
  { id: 'house', label: 'House', icon: IconHome },
  { id: 'lock', label: 'Lock', icon: IconLock },
  { id: 'door', label: 'Door', icon: IconDoor },
  { id: 'garage', label: 'Garage', icon: IconCarGarage },
  { id: 'moon', label: 'Moon', icon: IconMoon },
  { id: 'sun', label: 'Sun', icon: IconSun },
] as const;

const conditions = [
  'All doors are locked',
  'Any door is unlocked',
  'The garage is shut',
  'The garage is open',
  'All lights are off',
  'Any light is on',
  'After 9 at night',
];

const sampleRules = [
  { when: 'Any door is unlocked', tone: 'attention', label: 'Coral' },
  { when: 'The garage is open', tone: 'attention', label: 'Coral' },
  { when: 'Any light is on', tone: 'family', label: 'Yellow' },
  { when: 'All doors are locked', tone: 'good', label: 'Green' },
] as const;

/**
One rule on one line: when this is true, show this colour.
*/
function RuleRow({ rule }: { rule: (typeof sampleRules)[number] }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Text size="sm" tone="quiet">
        When
      </Text>
      <Select
        flex={1}
        size="sm"
        aria-label="Condition"
        data={conditions}
        value={rule.when}
        allowDeselect={false}
        readOnly
      />
      <Badge tone={rule.tone}>{rule.label}</Badge>
      <IconButton label="Remove this rule" icon={IconTrash} size="sm" kind="ghost" />
    </Group>
  );
}

/**
The glance made yours: its icon, and the rules that decide its colour. The
first rule that matches wins, so the top one is the most important.
*/
function MakeItYours({ checks }: { checks: readonly Check[] }) {
  return (
    <Dialog opened onClose={() => undefined} centered size="lg" title="Make the house tile yours">
      <Stack gap="md">
        <GlanceTile checks={checks} size="2x1" />
        <Group gap="xs">
          <Text kind="strong" size="sm">
            Icon
          </Text>
          {iconChoices.map((choice) => (
            <IconButton
              key={choice.id}
              label={choice.label}
              icon={choice.icon}
              isActive={choice.id === 'house'}
            />
          ))}
        </Group>
        <Stack gap="xs">
          <Group justify="space-between">
            <Text kind="strong" size="sm">
              Colour
            </Text>
            <Text size="xs" tone="quiet">
              The first rule that fits wins
            </Text>
          </Group>
          {sampleRules.map((rule) => (
            <RuleRow key={rule.when} rule={rule} />
          ))}
          <Button kind="bare" size="compact-sm" leftSection={<Icon of={IconPlus} size="sm" />}>
            Add a rule
          </Button>
        </Stack>
        <Group justify="flex-end" gap="xs">
          <Button kind="quiet" size="sm">
            Cancel
          </Button>
          <Button size="sm">Save</Button>
        </Group>
      </Stack>
    </Dialog>
  );
}

function NotConnected() {
  return (
    <Rows columns={{ base: 1, md: 4 }}>
      <Tile tone="group" size="4x1" name="Not connected">
        <Notice
          kind="not-connected"
          title="House is not connected yet"
          detail="Lights, doors, the garage, speakers and cameras show up here once Home Assistant is connected. A parent adds the key in Admin."
          action={<Button kind="quiet">Open Admin</Button>}
        />
      </Tile>
      <Tile label="House" size="2x1" tone="quiet">
        <Notice kind="not-connected" title="Not connected" detail="No check can be made yet." />
      </Tile>
    </Rows>
  );
}

/**
The wall as it looks with the glance as a tile among other tiles.
*/
function GlanceOnWall({ checks }: { checks: readonly Check[] }) {
  return (
    <Rows columns={{ base: 2, md: 4 }}>
      <GlanceTile checks={checks} size="2x1" />
      <GlanceTile checks={checks} size="1x1" />
      <Tile label="Tonight" size="1x1" tone="quiet">
        <Text size="sm">Tacos at 6 (sample tile)</Text>
      </Tile>
      <Tile label="Chores" size="2x1" tone="quiet">
        <Text size="sm">3 of 5 done (sample tile)</Text>
      </Tile>
    </Rows>
  );
}

/**
Draft of the House screen for approval. Sample data only; nothing here is
connected to Home Assistant. `?view=` picks what is drawn: glance-fine,
glance-wrong, customize, house, house-wrong, pin-kid, pin-parent, pin-scene,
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
      {view === 'customize' ? <MakeItYours checks={checks} /> : null}
      {view === 'pin-kid' ? <PinStep who="kid" what="Open the garage" /> : null}
      {view === 'pin-parent' ? <PinStep who="parent" what="Unlock the front door" /> : null}
      {view === 'pin-scene' ? <PinStep who="kid" what="Start Good morning" isScene /> : null}
    </WallScreen>
  );
}
