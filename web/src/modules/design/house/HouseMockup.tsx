import { Box, Group, Select, SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import {
  IconAdjustments,
  IconCarGarage,
  IconBulb,
  IconBulbOff,
  IconHomeCheck,
  IconHomeExclamation,
  IconDoor,
  IconDoorExit,
  IconLock,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlus,
  IconPower,
  IconSun,
  IconTrash,
  IconTemperature,
  IconVideoOff,
} from '@tabler/icons-react';
import { useMediaQuery } from '@mantine/hooks';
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

const roofLine = '10,44 60,8 110,44';

/**
The little house: the front door, the garage door and the windows are drawn in
what they are right now. Door shut and garage shut are solid; one that is not
is coral and the garage door is rolled up. A window is lit when a light is on.
*/
function LittleHouse({ checks, width = 88 }: { checks: readonly Check[]; width?: number }) {
  const byId = (id: string) => checks.find((check) => check.id === id);
  const isDoorFine = byId('doors')?.isFine ?? true;
  const isGarageFine = byId('garage')?.isFine ?? true;
  const isLightFine = byId('left-on')?.isFine ?? true;
  const wrong = 'var(--mantine-color-coral-5)';
  const calm = 'var(--mantine-color-ink-7)';
  const glow = 'var(--mantine-color-sun-4)';
  return (
    <Box
      component="svg"
      viewBox="0 0 120 84"
      role="img"
      aria-label="The house"
      w={width}
      maw="100%"
      style={{ aspectRatio: '120 / 84', flexShrink: 0 }}
    >
      <polygon points={roofLine} style={{ fill: 'var(--mantine-color-ink-9)' }} />
      <rect
        x="18"
        y="40"
        width="84"
        height="40"
        rx="3"
        style={{ fill: 'var(--mantine-color-ink-1)' }}
      />
      <rect
        x="26"
        y="50"
        width="12"
        height="12"
        rx="2"
        style={{ fill: isLightFine ? calm : glow }}
      />
      <rect
        x="42"
        y="50"
        width="12"
        height="12"
        rx="2"
        style={{ fill: isLightFine ? calm : glow }}
      />
      <rect
        x="26"
        y="64"
        width="16"
        height="16"
        rx="2"
        style={{ fill: isDoorFine ? calm : wrong }}
      />
      <circle cx="39" cy="73" r="1.4" style={{ fill: 'var(--mantine-color-ink-1)' }} />
      <rect
        x="62"
        y="56"
        width="32"
        height="24"
        rx="2"
        style={{ fill: isGarageFine ? calm : wrong }}
      />
      {isGarageFine ? (
        <g style={{ stroke: 'var(--mantine-color-ink-1)', strokeWidth: 1 }}>
          <line x1="62" y1="64" x2="94" y2="64" />
          <line x1="62" y1="72" x2="94" y2="72" />
        </g>
      ) : (
        <rect
          x="62"
          y="56"
          width="32"
          height="8"
          rx="2"
          style={{ fill: 'var(--mantine-color-ink-9)' }}
        />
      )}
    </Box>
  );
}

const statusColors = {
  good: 'var(--mantine-color-green-3)',
  heads: 'var(--mantine-color-sun-3)',
  bad: 'var(--mantine-color-coral-3)',
} as const;

/**
The glance. Its colour is its answer: green when every rule of "fine" holds,
coral when a rule of "needs you" matches. The words say what, and the little
house (or the icon Colton picked) says where.
*/
function Glance({
  checks,
  isSmall = false,
  isMarksOnly = false,
}: {
  checks: readonly Check[];
  isSmall?: boolean;
  isMarksOnly?: boolean;
}) {
  const wrong = checks.filter((check) => !check.isFine);
  const isFine = wrong.length === 0;
  const verdict = isFine ? 'All good' : `${wrong.length} need you`;
  const picture = isMarksOnly ? (
    <Icon of={isFine ? IconHomeCheck : IconHomeExclamation} size="xl" />
  ) : (
    <LittleHouse checks={checks} width={isSmall ? 72 : 88} />
  );
  if (isSmall) {
    return (
      <Stack gap="xs" align="center" justify="center" flex={1} ta="center" mih={0}>
        {picture}
        <Text kind="strong" size="lg">
          {verdict}
        </Text>
      </Stack>
    );
  }
  return (
    <Group gap="md" wrap="nowrap" flex={1} align="center" mih={0}>
      {picture}
      <Stack gap="xs" flex={1} miw={0}>
        <Title order={2} fz={{ base: 'lg', sm: 'xl' }}>
          {verdict}
        </Title>
        <Text size="sm">
          {isFine
            ? 'Doors locked, garage shut, nothing left on.'
            : wrong.map((c) => c.notFine).join('. ')}
        </Text>
      </Stack>
    </Group>
  );
}

function GlanceTile({
  checks,
  size,
  isMarksOnly = false,
}: {
  checks: readonly Check[];
  size: '1x1' | '2x1';
  isMarksOnly?: boolean;
}) {
  const isFine = checks.every((check) => check.isFine);
  return (
    <Tile
      label="House"
      size={size}
      color={isFine ? statusColors.good : statusColors.bad}
      actions={<IconButton label="Make it yours" icon={IconAdjustments} />}
    >
      <Glance checks={checks} isSmall={size === '1x1'} isMarksOnly={isMarksOnly} />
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

/**
A lock or the garage as a small tile of its own, drawn the way a wall dashboard
does: the picture, what it is, and its state. Coral when it is not as it should be.
*/
function ControlTile({
  icon,
  title,
  status,
  action,
  isFine,
}: {
  icon: typeof IconDoor;
  title: string;
  status: string;
  action: string;
  isFine: boolean;
}) {
  return (
    <Tile label={title} size="1x1" color={isFine ? statusColors.good : statusColors.bad}>
      <Stack gap="xs" flex={1} justify="space-between" mih={0}>
        <Group gap="sm" wrap="nowrap">
          <Icon of={icon} size="xl" />
          <Text kind="strong" size="lg">
            {status}
          </Text>
        </Group>
        <Button kind="quiet" size="sm">
          <PinMarked>{action}</PinMarked>
        </Button>
      </Stack>
    </Tile>
  );
}

function HeatTile() {
  return (
    <Tile label="Heat" hint="A parent's PIN to change" size="2x1">
      <Group wrap="nowrap" gap="md" flex={1} align="center">
        <Icon of={IconTemperature} size="xl" />
        <Stack gap={0} flex={1} miw={0}>
          <Title order={2} fz="xl">
            68°
          </Title>
          <Text size="sm" tone="quiet">
            Heating to 70°
          </Text>
        </Stack>
        <IconButton label="Cooler (needs a PIN)" icon={IconMinus} />
        <IconButton label="Warmer (needs a PIN)" icon={IconPlus} />
      </Group>
    </Tile>
  );
}

function lightsSummary(on: number, total: number) {
  if (on === 0) return 'All off';
  if (on === total) return 'All on';
  return `${on} of ${total} on`;
}

/**
One light as a card to tap, the way Home Assistant draws it: the whole card is
the control. On is filled warm with a lit bulb and how bright; off is soft and
quiet. Every card is one line tall, so a row of them always lines up.
*/
function LightCard({ name, isOn, level }: { name: string; isOn: boolean; level: number }) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  return (
    <UnstyledButton
      aria-label={`${name}, ${isOn ? 'on' : 'off'}`}
      aria-pressed={isOn}
      style={{ display: 'block', height: '100%' }}
    >
      <Panel kind={isOn ? 'accent' : 'lane'} p={isPhone ? 'xs' : 'sm'} h="100%">
        <Stack gap="xs" h="100%" {...(isPhone ? {} : { justify: 'space-between' as const })}>
          <Group gap="xs" wrap="nowrap" h={isPhone ? '100%' : undefined}>
            <Icon
              of={isOn ? IconBulb : IconBulbOff}
              size={isPhone ? 'lg' : 'xl'}
              {...(isOn ? {} : { tone: 'quiet' as const })}
            />
            {isPhone ? (
              <Stack gap={0} miw={0} flex={1}>
                <Text kind="strong" size="sm" lineClamp={2}>
                  {name}
                </Text>
                <Text size="xs" {...(isOn ? {} : { tone: 'quiet' as const })}>
                  {isOn ? `On, ${level}%` : 'Off'}
                </Text>
              </Stack>
            ) : null}
          </Group>
          {isPhone ? null : (
            <Stack gap={0} miw={0}>
              <Text kind="strong" size="sm" lineClamp={1}>
                {name}
              </Text>
              <Text size="xs" {...(isOn ? {} : { tone: 'quiet' as const })}>
                {isOn ? `On, ${level}%` : 'Off'}
              </Text>
            </Stack>
          )}
        </Stack>
      </Panel>
    </UnstyledButton>
  );
}

function RoomLights({ room }: { room: (typeof sampleRoomLights)[number] }) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  const onCount = room.lights.filter((light) => light.isOn).length;
  return (
    <Stack gap="xs" mih={0} h="100%">
      <Group justify="space-between" wrap="nowrap" gap="xs">
        <Stack gap={0} miw={0}>
          <Text kind="strong" lineClamp={1}>
            {room.room}
          </Text>
          <Text size="xs" tone="quiet">
            {lightsSummary(onCount, room.lights.length)}
          </Text>
        </Stack>
        <Box style={{ flexShrink: 0 }}>
          <Button kind="quiet" size="sm">
            {onCount > 0 ? 'All off' : 'All on'}
          </Button>
        </Box>
      </Group>
      <SimpleGrid
        cols={{ base: 2, sm: 1 }}
        spacing="xs"
        flex={1}
        style={isPhone ? undefined : { gridTemplateRows: 'repeat(3, 1fr)' }}
      >
        {room.lights.map((light, index) => (
          <LightCard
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

function HousePageBody({ checks }: { checks: readonly Check[] }) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  const isGarageFine = checks[1]?.isFine ?? true;
  const isDoorFine = checks[0]?.isFine ?? true;
  return (
    <TileGrid columns={{ base: 2, md: 4 }} wallColumns={6} rows="fit">
      <GlanceTile checks={checks} size="2x1" />
      <ControlTile
        icon={isDoorFine ? IconDoor : IconDoorExit}
        title="Back door"
        status={isDoorFine ? 'Locked' : 'Unlocked'}
        action={isDoorFine ? 'Unlock' : 'Lock'}
        isFine={isDoorFine}
      />
      <ControlTile
        icon={IconCarGarage}
        title="Garage"
        status={isGarageFine ? 'Shut' : 'Open'}
        action={isGarageFine ? 'Open' : 'Close'}
        isFine={isGarageFine}
      />
      <HeatTile />
      <Tile
        label="Lights"
        hint="4 on right now"
        size="3x2"
        actions={
          <Button kind="quiet" size="sm">
            All off
          </Button>
        }
      >
        <SimpleGrid cols={{ base: 1, sm: 4 }} spacing="sm" flex={1}>
          {sampleRoomLights.map((room) => (
            <RoomLights key={room.room} room={room} />
          ))}
        </SimpleGrid>
      </Tile>
      <Tile label="Scenes" hint="One tap sets the house" size="3x1">
        <SimpleGrid cols={2} spacing="sm" flex={1} style={{ alignContent: 'center' }}>
          {sampleScenes.map((name, index) => (
            <Button
              key={name}
              kind="quiet"
              size={isPhone ? 'md' : 'xl'}
              {...(isPhone ? {} : { leftSection: <Icon of={sceneIcons[index] ?? IconPower} /> })}
            >
              {name}
            </Button>
          ))}
        </SimpleGrid>
      </Tile>
      <Tile label="Speakers" hint="1 playing" size={isPhone ? '2x1' : '1x1'}>
        <Stack gap="xs" flex={1} justify="space-around">
          {sampleSpeakers.map((speaker) => (
            <Group key={speaker.room} justify="space-between" wrap="nowrap" gap="xs">
              <Text kind="strong" size="sm" lineClamp={1}>
                {speaker.room}
              </Text>
              <Text size="sm" tone="quiet" lineClamp={1}>
                {speaker.isPlaying ? speaker.track : 'Quiet'}
              </Text>
            </Group>
          ))}
        </Stack>
      </Tile>
      <Tile label="Cameras" hint="No pictures yet" size="2x1">
        <SimpleGrid cols={2} spacing="xs" flex={1} style={{ gridAutoRows: '1fr' }}>
          {sampleCameras.map((camera) => (
            <Panel key={camera} kind="contrast" p="xs" h="100%">
              <Group gap="xs" wrap="nowrap" h="100%" justify="center">
                <Icon of={IconVideoOff} />
                <Text kind="strong" size="sm" lineClamp={1}>
                  {camera}
                </Text>
              </Group>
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

const iconChoices = [
  { id: 'house', label: 'Little house', icon: IconHomeCheck },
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

const ruleColors = [
  { id: 'good', label: 'Green' },
  { id: 'heads', label: 'Yellow' },
  { id: 'bad', label: 'Coral' },
] as const;

const sampleRules = [
  { when: 'Any door is unlocked', color: 'bad' },
  { when: 'The garage is open', color: 'bad' },
  { when: 'Any light is on', color: 'heads' },
  { when: 'All doors are locked', color: 'good' },
] as const;

function RuleRow({ rule }: { rule: (typeof sampleRules)[number] }) {
  return (
    <Panel kind="lane" p="sm">
      <Stack gap="xs">
        <Group gap="xs" wrap="nowrap">
          <Text size="sm" tone="quiet">
            When
          </Text>
          <Select
            flex={1}
            aria-label="Condition"
            data={conditions}
            value={rule.when}
            allowDeselect={false}
            readOnly
          />
        </Group>
        <Group gap="xs" wrap="nowrap" justify="space-between">
          <Group gap="xs" wrap="nowrap">
            <Text size="sm" tone="quiet">
              Show
            </Text>
            {ruleColors.map((choice) => (
              <Box
                key={choice.id}
                aria-label={choice.label}
                role="img"
                w={choice.id === rule.color ? 32 : 22}
                h={choice.id === rule.color ? 32 : 22}
                style={{
                  borderRadius: '50%',
                  background: statusColors[choice.id],
                  border:
                    choice.id === rule.color
                      ? 'var(--wall-border-width) solid var(--wall-border)'
                      : '0',
                }}
              />
            ))}
          </Group>
          <IconButton label="Remove this rule" icon={IconTrash} />
        </Group>
      </Stack>
    </Panel>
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
        <Box style={{ height: 150 }}>
          <GlanceTile checks={checks} size="2x1" />
        </Box>
        <Stack gap="xs">
          <Text kind="strong">Its picture</Text>
          <Group gap="xs">
            {iconChoices.map((choice) => (
              <Panel
                key={choice.id}
                kind={choice.id === 'house' ? 'accent' : 'lane'}
                p="xs"
                radius="md"
              >
                <Icon of={choice.icon} size="lg" label={choice.label} />
              </Panel>
            ))}
          </Group>
        </Stack>
        <Stack gap="xs">
          <Text kind="strong">Its colour</Text>
          <Text size="sm" tone="quiet">
            The first rule that fits sets the colour. Top is most important.
          </Text>
          {sampleRules.map((rule) => (
            <RuleRow key={rule.when} rule={rule} />
          ))}
          <Button kind="quiet" leftSection={<Icon of={IconPlus} />}>
            Add a rule
          </Button>
        </Stack>
        <Group justify="flex-end">
          <Button kind="quiet">Cancel</Button>
          <Button>Save</Button>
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
      <GlanceTile checks={checks} size="2x1" />
      <GlanceTile checks={checks} size="1x1" />
      <GlanceTile checks={checks} size="1x1" isMarksOnly />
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
