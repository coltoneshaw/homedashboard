import { Box, Group, SimpleGrid, Stack, Switch } from '@mantine/core';
import {
  IconBulb,
  IconCarGarage,
  IconDroplet,
  IconFlame,
  IconLock,
  IconLockOpen,
  IconMinus,
  IconPlayerPlay,
  IconPlus,
  IconTemperature,
  IconTrash,
  IconWashMachine,
  IconWind,
} from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { MoreForParentsLine, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import {
  Button,
  FailCallout,
  FitList,
  Icon,
  IconButton,
  Notice,
  Panel,
  Sheet,
  Tile,
  Text,
  Title,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { House } from '@/lib/wire';
import { CameraFrame, CameraPlaceholder } from './CameraFrame';
import { NeedsPin } from './NeedsPin';
import { previewActions, previewHouse } from './previewHouse';
import { RoomSwitch } from './RoomSwitch';
import { SignalRow } from './SignalRow';
import { SpeakerRow } from './SpeakerRow';
import { useHouse } from './useHouse';
import { useHouseActions } from './useHouseActions';
import type { HouseActions } from './useHouseActions';
import { roomsOf } from './rooms';
import { alarmsOf, contactOf, readingOf, sensorWords, sheetSensors } from './things';
import { VacuumCard } from './VacuumCard';
import type { VacuumSettings } from './vacuumSettings';
import classes from './HouseTiles.module.css';

/**
The id the lights' sheet goes by.
*/
const LIGHTS = 'house.lights';

/**
The id of the sheet that holds every speaker, scene or camera: the subject
says which.
*/
const PARTS = 'house.parts';

/**
What the parts sheet can show.
*/
type Part = 'speakers' | 'scenes' | 'cameras' | 'around';

const partTitles: Record<Part, string> = {
  speakers: 'Speakers',
  scenes: 'Scenes',
  cameras: 'Cameras',
  around: 'Around the house',
};

const isPart = (subject: string | undefined): subject is Part =>
  subject === 'speakers' || subject === 'scenes' || subject === 'cameras' || subject === 'around';

const NOT_CONNECTED = {
  title: 'Not connected',
  detail: 'Connect it in Admin.',
} as const;

interface HouseTileProperties {
  label: string;
  /**
  A heading the house itself gives, when it has one; else `label`.
  */
  nameOf?: (house: House) => string | undefined;
  /**
  What the tile says about itself, worked out from the house. Left out, or
  undefined, nothing is said.
  */
  hint: (house: House) => string | undefined;
  onOpen?: () => void;
  /**
  True when the house has nothing for this tile to draw. A reader who is
  not shown a part gets an empty list for it, and a line that says there is
  more, so the tile is only empty when that line is not needed either.
  */
  isEmpty: (house: House) => boolean;
  emptyTitle: string;
  children: (house: House) => ReactNode;
}

/**
A House tile: the one read of the house, drawn when Home Assistant is
connected, and the notice that says it is not when it is not. What the tile
says about itself comes only from a read that worked.
*/
function HouseTile({
  label: plainLabel,
  nameOf,
  hint,
  onOpen,
  isEmpty,
  emptyTitle,
  children,
}: HouseTileProperties) {
  const query = useHouse();
  const label = (query.data && nameOf?.(query.data)) ?? plainLabel;
  const frame = { label, ...(onOpen && { onOpen }) };
  if (query.data && !query.data.isConnected) {
    return <WidgetTile {...frame} notConnected={NOT_CONNECTED} />;
  }
  const said = query.isError || !query.data ? undefined : hint(query.data);
  return (
    <WidgetTile
      {...frame}
      {...(said && { hint: said })}
      query={query}
      isEmpty={(house) => isEmpty(house) && !house.isMoreForParents}
      emptyTitle={emptyTitle}
    >
      {(house) => (
        <Stack gap="sm" flex={1}>
          {children(house)}
          <MoreForParentsLine isMore={house.isMoreForParents} />
        </Stack>
      )}
    </WidgetTile>
  );
}

/**
What the gallery draws for a tile: its body on a made-up house, asking the
server for nothing and changing nothing.
*/
function PreviewTile({
  label,
  hint,
  children,
}: {
  label: string;
  hint: (house: House) => string | undefined;
  children: (house: House, actions: HouseActions) => ReactNode;
}) {
  const said = hint(previewHouse);
  return (
    <Tile label={label} {...(said && { hint: said })}>
      <Stack gap="sm" flex={1}>
        {children(previewHouse, previewActions)}
      </Stack>
    </Tile>
  );
}

function lightsHint(house: House) {
  const on = house.lights.filter((light) => light.isOn).length;
  return house.lights.length === 0
    ? undefined
    : `${String(on)} of ${String(house.lights.length)} lights on`;
}

/**
The rooms first, then the switches, each a card.
*/
function roomsAndSwitches(house: House) {
  type RoomOrSwitch =
    | { key: string; room: ReturnType<typeof roomsOf>[number] }
    | { key: string; thing: House['switches'][number] };
  const rooms: RoomOrSwitch[] = roomsOf(house.lights).map((room) => ({ key: room.id, room }));
  const things: RoomOrSwitch[] = house.switches.map((thing) => ({ key: thing.id, thing }));
  return [...rooms, ...things];
}

function SwitchCard({
  thing,
  actions,
}: {
  thing: House['switches'][number];
  actions: HouseActions;
}) {
  const { setSwitch } = actions;
  return (
    <RoomSwitch
      name={thing.name}
      kind="plug"
      {...(thing.room !== undefined && { where: thing.room })}
      on={thing.isOn ? 1 : 0}
      total={1}
      needsPin={thing.needsPin}
      isUnreachable={thing.isUnreachable === true}
      isBusy={actions.isBusy}
      onChange={(isOn) => {
        setSwitch(thing.id, isOn);
      }}
    />
  );
}

/**
The rooms that fit whole in the tile, then "+N more" to every light.
*/
function LightsBody({
  house,
  actions,
  onMore,
}: {
  house: House;
  actions: HouseActions;
  onMore?: () => void;
}) {
  return (
    <>
      <FailCallout error={actions.refusal} />
      <FitList
        label="Rooms"
        noun="rooms"
        items={roomsAndSwitches(house)}
        keyOf={(card) => card.key}
        isCards
        isSpread
        cardWidth="half"
        {...(onMore && { onMore })}
      >
        {(card) => {
          if ('thing' in card) return <SwitchCard thing={card.thing} actions={actions} />;
          const { room } = card;
          return (
            <RoomSwitch
              name={room.name}
              on={room.lights.filter((light) => light.isOn).length}
              total={room.lights.length}
              needsPin={room.lights.some((light) => light.needsPin)}
              isBusy={actions.isBusy}
              reading={readingOf(house.sensors, room.id)}
              onChange={(isOn) => {
                actions.setRoom(room.id, isOn);
              }}
            />
          );
        }}
      </FitList>
    </>
  );
}

/**
A switch per room. It opens every light in the room.
*/
export function LightsTile() {
  const { open } = useOpenSheet();
  const actions = useHouseActions();
  const onMore = () => {
    open(LIGHTS);
  };
  return (
    <HouseTile
      label="Rooms"
      hint={lightsHint}
      isEmpty={(house) => house.lights.length === 0 && house.switches.length === 0}
      emptyTitle="No lights"
      onOpen={onMore}
    >
      {(house) => <LightsBody house={house} actions={actions} onMore={onMore} />}
    </HouseTile>
  );
}

export function LightsPreview() {
  return (
    <PreviewTile label="Rooms" hint={lightsHint}>
      {(house, actions) => <LightsBody house={house} actions={actions} />}
    </PreviewTile>
  );
}

const scenesHint = () => undefined;

function SceneButton({
  scene,
  actions,
}: {
  scene: House['scenes'][number];
  actions: HouseActions;
}) {
  return (
    <Button
      size="lg"
      h="100%"
      w="100%"
      mih="var(--wall-touch)"
      px="sm"
      kind="quiet"
      disabled={actions.isBusy}
      leftSection={<Icon of={IconPlayerPlay} size="xl" />}
      className={classes['wraps']}
      {...(scene.needsPin && { rightSection: <NeedsPin /> })}
      onClick={() => {
        actions.runScene(scene.id);
      }}
    >
      {scene.name}
    </Button>
  );
}

/**
The scenes that fit whole in the tile, then "+N more" to the rest.
*/
function ScenesBody({
  house,
  actions,
  onMore,
}: {
  house: House;
  actions: HouseActions;
  onMore?: () => void;
}) {
  return (
    <>
      <FailCallout error={actions.refusal} />
      <FitList
        label="Scenes"
        noun="scenes"
        items={house.scenes}
        keyOf={(scene) => scene.id}
        isCards
        {...(onMore && { onMore })}
      >
        {(scene) => <SceneButton scene={scene} actions={actions} />}
      </FitList>
    </>
  );
}

/**
Scenes: one tap sets the house the way Home Assistant says the scene does.
*/
export function ScenesTile() {
  const actions = useHouseActions();
  const { open } = useOpenSheet();
  const onMore = () => {
    open(PARTS, 'scenes');
  };
  return (
    <HouseTile
      label="Scenes"
      hint={scenesHint}
      isEmpty={(house) => house.scenes.length === 0}
      emptyTitle="No scenes"
      onOpen={onMore}
    >
      {(house) => <ScenesBody house={house} actions={actions} onMore={onMore} />}
    </HouseTile>
  );
}

export function ScenesPreview() {
  return (
    <PreviewTile label="Scenes" hint={scenesHint}>
      {(house, actions) => <ScenesBody house={house} actions={actions} />}
    </PreviewTile>
  );
}

function speakersHint(house: House) {
  if (house.speakers.length === 0) return undefined;
  const playing = house.speakers.filter((speaker) => speaker.isPlaying).length;
  return playing === 0 ? 'All quiet' : `${String(playing)} playing`;
}

function SpeakerLine({
  speaker,
  actions,
  isCompact = false,
}: {
  speaker: House['speakers'][number];
  actions: HouseActions;
  isCompact?: boolean;
}) {
  return (
    <SpeakerRow
      speaker={speaker}
      isCompact={isCompact}
      isBusy={actions.isBusy}
      onToggle={() => {
        actions.changeSpeaker(speaker.id, { isPlaying: !speaker.isPlaying });
      }}
      onVolume={(volume) => {
        actions.changeSpeaker(speaker.id, { volume });
      }}
    />
  );
}

/**
The speakers that fit whole in the tile, then "+N more" to the rest.
*/
function SpeakersBody({
  house,
  actions,
  onMore,
}: {
  house: House;
  actions: HouseActions;
  onMore?: () => void;
}) {
  return (
    <>
      <FailCallout error={actions.refusal} />
      <FitList
        label="Speakers"
        noun="speakers"
        items={house.speakers}
        keyOf={(speaker) => speaker.id}
        signature={house.speakers.map((speaker) => String(speaker.isPlaying)).join(',')}
        levels={2}
        {...(onMore && { onMore })}
      >
        {(speaker, level) => (
          <SpeakerLine speaker={speaker} actions={actions} isCompact={level > 0} />
        )}
      </FitList>
    </>
  );
}

/**
What each speaker is playing, and how loud.
*/
export function SpeakersTile() {
  const actions = useHouseActions();
  const { open } = useOpenSheet();
  const onMore = () => {
    open(PARTS, 'speakers');
  };
  return (
    <HouseTile
      label="Speakers"
      hint={speakersHint}
      isEmpty={(house) => house.speakers.length === 0}
      emptyTitle="No speakers"
      onOpen={onMore}
    >
      {(house) => <SpeakersBody house={house} actions={actions} onMore={onMore} />}
    </HouseTile>
  );
}

export function SpeakersPreview() {
  return (
    <PreviewTile label="Speakers" hint={speakersHint}>
      {(house, actions) => <SpeakersBody house={house} actions={actions} />}
    </PreviewTile>
  );
}

const camerasHint = () => undefined;

function CameraCard({
  camera,
  isLive,
  isShort = false,
}: {
  camera: House['cameras'][number];
  isLive: boolean;
  isShort?: boolean;
}) {
  return isLive ? (
    <CameraFrame id={camera.id} name={camera.name} isShort={isShort} />
  ) : (
    <CameraPlaceholder name={camera.name} isShort={isShort} />
  );
}

/**
The cameras that fit whole in the tile, then "+N more" to the rest.
*/
function CamerasBody({
  house,
  isLive,
  onMore,
}: {
  house: House;
  isLive: boolean;
  onMore?: () => void;
}) {
  return (
    <FitList
      label="Cameras"
      noun="cameras"
      items={house.cameras}
      keyOf={(camera) => camera.id}
      isCards
      cardWidth="narrow"
      levels={2}
      isSpread
      {...(onMore && { onMore })}
    >
      {(camera, level) => <CameraCard camera={camera} isLive={isLive} isShort={level > 0} />}
    </FitList>
  );
}

/**
The cameras: a picture each, asked for only while the tile is on screen.
*/
export function CamerasTile() {
  const query = useHouse();
  const { open } = useOpenSheet();
  const onMore = () => {
    open(PARTS, 'cameras');
  };
  return (
    <HouseTile
      label="Cameras"
      hint={camerasHint}
      isEmpty={(house) => house.cameras.length === 0}
      emptyTitle="No cameras"
      onOpen={onMore}
    >
      {(house) => (
        <CamerasBody house={house} isLive={query.isSuccess && house.isConnected} onMore={onMore} />
      )}
    </HouseTile>
  );
}

export function CamerasPreview() {
  return (
    <PreviewTile label="Cameras" hint={camerasHint}>
      {(house) => <CamerasBody house={house} isLive={false} />}
    </PreviewTile>
  );
}

/**
How many things the house wants a look at: a door unlocked, the garage open,
a light left on, the washer waiting.
*/
function needLook(house: House): number {
  const { doors, garage, lightsLeftOn } = house.signals;
  return [
    ...doors.map((door) => !door.isLocked),
    garage?.isOpen === true,
    lightsLeftOn > 0,
    house.laundry?.isWasherWaiting === true,
  ].filter(Boolean).length;
}

function isNothingAround(house: House): boolean {
  const { doors, garage, thermostat, lightsLeftOn } = house.signals;
  return (
    doors.length === 0 &&
    !garage &&
    !thermostat &&
    lightsLeftOn === 0 &&
    !house.laundry &&
    !house.bins &&
    alarmsOf(house).length === 0
  );
}

function aroundHint(house: House): string | undefined {
  if (isNothingAround(house)) return undefined;
  const count = needLook(house) + alarmsOf(house).length;
  return count === 0 ? 'All good' : `${String(count)} need a look`;
}

/**
What the dryer says: empty, or running with the minutes the server knows.
*/
function dryerStatus({ isDryerRunning, minutesLeft }: NonNullable<House['laundry']>): string {
  if (!isDryerRunning) return 'Empty';
  return minutesLeft === undefined ? 'Running' : `Running. ${String(minutesLeft)} minutes left`;
}

/**
A lock's words, with its contact's when there is one: "Unlocked · Open".
*/
function doorStatus(isLocked: boolean, isOpen: boolean | undefined): string {
  const lock = isLocked ? 'Locked' : 'Unlocked';
  if (isOpen === undefined) return lock;
  return `${lock} · ${isOpen ? 'Open' : 'Closed'}`;
}

/**
One row of what is around the house, keyed.
*/
interface AroundRow {
  key: string;
  row: ReactNode;
}

/**
What is around the house, a row each: the doors, the garage, lights left on,
the heating, the laundry and the bins.
*/
function aroundRows(house: House, actions: HouseActions): AroundRow[] {
  const { doors, garage, thermostat, lightsLeftOn } = house.signals;
  const { laundry, bins } = house;
  return [
    ...alarmsOf(house).map((alarm) => ({
      key: `alarm ${alarm.id}`,
      row: (
        <SignalRow
          icon={<Icon of={alarm.what === 'leak' ? IconDroplet : IconFlame} size="xl" />}
          title={alarm.name}
          status={[alarm.room, alarm.what === 'leak' ? 'Wet' : 'Smoke']
            .filter((word) => word !== undefined)
            .join(' · ')}
          isUrgent
        />
      ),
    })),
    ...doors.map((door) => ({
      key: `door ${door.id}`,
      row: (
        <SignalRow
          icon={<Icon of={door.isLocked ? IconLock : IconLockOpen} size="xl" />}
          title={door.name}
          mark={door.needsPin ? <NeedsPin /> : undefined}
          status={doorStatus(door.isLocked, contactOf(house, door.name))}
          isUrgent={!door.isLocked}
          action={
            <Button
              kind="quiet"
              disabled={actions.isBusy}
              aria-label={`${door.isLocked ? 'Unlock' : 'Lock'} ${door.name}`}
              onClick={() => {
                actions.setDoor(door.id, !door.isLocked);
              }}
            >
              {door.isLocked ? 'Unlock' : 'Lock'}
            </Button>
          }
        />
      ),
    })),
    ...(garage
      ? [
          {
            key: 'garage',
            row: (
              <SignalRow
                icon={<Icon of={IconCarGarage} size="xl" />}
                title="Garage"
                mark={garage.needsPin ? <NeedsPin /> : undefined}
                status={garage.isOpen ? 'Open' : 'Closed'}
                isUrgent={garage.isOpen}
                action={
                  <Button
                    kind="quiet"
                    disabled={actions.isBusy}
                    aria-label={garage.isOpen ? 'Close the garage' : 'Open the garage'}
                    onClick={() => {
                      actions.setGarage(!garage.isOpen);
                    }}
                  >
                    {garage.isOpen ? 'Close' : 'Open'}
                  </Button>
                }
              />
            ),
          },
        ]
      : []),
    ...(lightsLeftOn > 0
      ? [
          {
            key: 'lights',
            row: (
              <SignalRow
                icon={<Icon of={IconBulb} size="xl" />}
                title="Lights left on"
                status={`${String(lightsLeftOn)} on`}
                isUrgent
              />
            ),
          },
        ]
      : []),
    ...(thermostat
      ? [
          {
            key: 'heat',
            row: (
              <SignalRow
                icon={<Icon of={IconTemperature} size="xl" />}
                title={`${String(thermostat.current)}° inside`}
                mark={thermostat.needsPin ? <NeedsPin /> : undefined}
                status={`Heating to ${String(thermostat.target)}°`}
                action={
                  <Group gap="xs" wrap="nowrap">
                    <IconButton
                      label="Cooler"
                      icon={IconMinus}
                      disabled={actions.isBusy || thermostat.target <= thermostat.min}
                      onClick={() => {
                        actions.setHeat(thermostat.target - 1);
                      }}
                    />
                    <IconButton
                      label="Warmer"
                      icon={IconPlus}
                      disabled={actions.isBusy || thermostat.target >= thermostat.max}
                      onClick={() => {
                        actions.setHeat(thermostat.target + 1);
                      }}
                    />
                  </Group>
                }
              />
            ),
          },
        ]
      : []),
    ...(laundry
      ? [
          {
            key: 'washer',
            row: (
              <SignalRow
                icon={<Icon of={IconWashMachine} size="xl" />}
                title="Washer"
                status={laundry.isWasherWaiting ? 'Finished. Waiting to be emptied' : 'Empty'}
                isUrgent={laundry.isWasherWaiting}
              />
            ),
          },
          {
            key: 'dryer',
            row: (
              <SignalRow
                icon={<Icon of={IconWind} size="xl" />}
                title="Dryer"
                status={dryerStatus(laundry)}
              />
            ),
          },
        ]
      : []),
    ...(bins
      ? [
          {
            key: 'bins',
            row: (
              <SignalRow
                icon={<Icon of={IconTrash} size="xl" />}
                title="Bins day"
                status={bins.areOut ? 'Out at the curb' : 'Not out'}
              />
            ),
          },
        ]
      : []),
  ];
}

/**
The rows that fit whole in the tile, then "+N more" to the rest.
*/
function AroundBody({
  house,
  actions,
  onMore,
}: {
  house: House;
  actions: HouseActions;
  onMore?: () => void;
}) {
  return (
    <>
      <FailCallout error={actions.refusal} />
      <FitList
        label="Around the house"
        noun="things"
        items={aroundRows(house, actions)}
        keyOf={(each) => each.key}
        {...(onMore && { onMore })}
      >
        {(each) => each.row}
      </FitList>
    </>
  );
}

/**
What a family checks on the way out or up to bed: doors, the garage, the
lights, the heat, the wash and the bins. The wash and the bins are read only.
*/
export function AroundTile() {
  const actions = useHouseActions();
  const { open } = useOpenSheet();
  const onMore = () => {
    open(PARTS, 'around');
  };
  return (
    <HouseTile
      label="Around the house"
      hint={aroundHint}
      isEmpty={isNothingAround}
      emptyTitle="Nothing to show"
      onOpen={onMore}
    >
      {(house) => <AroundBody house={house} actions={actions} onMore={onMore} />}
    </HouseTile>
  );
}

export function AroundPreview() {
  return (
    <PreviewTile label="Around the house" hint={aroundHint}>
      {(house, actions) => <AroundBody house={house} actions={actions} />}
    </PreviewTile>
  );
}

/**
Every light in the house, room by room, full screen.
*/
export function LightsSheet({ subject, onClose }: SheetProperties) {
  const house = useHouse();
  const actions = useHouseActions();
  const lights = house.data?.isConnected === true ? house.data.lights : [];
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title="Rooms"
      {...(house.isSuccess &&
        lights.length > 0 && {
          aside: `${String(lights.filter((light) => light.isOn).length)} of ${String(lights.length)} lights on`,
        })}
    >
      <QueryState query={house} errorTitle="Could not load the lights">
        {(data) =>
          data.isConnected ? (
            <Stack gap="md">
              <FailCallout error={actions.refusal} />
              <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md">
                {roomsOf(data.lights).map((room) => (
                  <Panel key={room.id} p="lg">
                    <Stack gap="lg">
                      <Title order={3}>{room.name}</Title>
                      {room.lights.map((light) => (
                        <Group key={light.id} gap="sm" wrap="nowrap">
                          <Switch
                            size="xl"
                            color="sun"
                            label={light.name}
                            aria-label={`${room.name}: ${light.name}`}
                            checked={light.isOn}
                            disabled={actions.isBusy}
                            onChange={(event) => {
                              actions.setLight(light.id, event.currentTarget.checked);
                            }}
                          />
                          {light.needsPin ? <NeedsPin /> : null}
                        </Group>
                      ))}
                    </Stack>
                  </Panel>
                ))}
                {data.switches.length > 0 ? (
                  <Panel p="lg">
                    <Stack gap="lg">
                      <Title order={3}>Switches</Title>
                      {data.switches.map((thing) => (
                        <SwitchCard key={thing.id} thing={thing} actions={actions} />
                      ))}
                    </Stack>
                  </Panel>
                ) : null}
                {sheetSensors(data).length > 0 ? (
                  <Panel p="lg">
                    <Stack gap="sm">
                      <Title order={3}>Readings</Title>
                      {sheetSensors(data).map((sensor) => (
                        <Stack key={sensor.id} gap={0}>
                          <Text kind="strong">{sensor.name}</Text>
                          <Text size="sm" tone="quiet">
                            {[sensor.room, sensorWords(sensor)]
                              .filter((word) => word !== undefined)
                              .join(' · ')}
                          </Text>
                        </Stack>
                      ))}
                    </Stack>
                  </Panel>
                ) : null}
              </SimpleGrid>
              <MoreForParentsLine isMore={data.isMoreForParents} />
            </Stack>
          ) : (
            <Notice kind="not-connected" {...NOT_CONNECTED} />
          )
        }
      </QueryState>
    </Sheet>
  );
}

/**
Every speaker, scene or camera in the house, full screen: where a tile's
"+N more" leads. The subject says which.
*/
export function PartsSheet({ subject, onClose }: SheetProperties) {
  const house = useHouse();
  const actions = useHouseActions();
  const part = isPart(subject) ? subject : 'speakers';
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title={partTitles[part]}>
      <QueryState query={house} errorTitle={`Could not load the ${part}`}>
        {(data) =>
          data.isConnected ? (
            <Stack gap="md">
              <FailCallout error={actions.refusal} />
              {part === 'speakers' ? (
                <SimpleGrid cols={{ base: 1, md: 2 }} spacing="md">
                  {data.speakers.map((speaker) => (
                    <SpeakerLine key={speaker.id} speaker={speaker} actions={actions} />
                  ))}
                </SimpleGrid>
              ) : null}
              {part === 'scenes' ? (
                <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md">
                  {data.scenes.map((scene) => (
                    <SceneButton key={scene.id} scene={scene} actions={actions} />
                  ))}
                </SimpleGrid>
              ) : null}
              {part === 'around' ? (
                <Stack gap="sm">
                  {aroundRows(data, actions).map((each) => (
                    <Box key={each.key}>{each.row}</Box>
                  ))}
                </Stack>
              ) : null}
              {part === 'cameras' ? (
                <SimpleGrid cols={{ base: 2, md: 4 }} spacing="md">
                  {data.cameras.map((camera) => (
                    <CameraCard key={camera.id} camera={camera} isLive={data.isConnected} />
                  ))}
                </SimpleGrid>
              ) : null}
              <MoreForParentsLine isMore={data.isMoreForParents} />
            </Stack>
          ) : (
            <Notice kind="not-connected" {...NOT_CONNECTED} />
          )
        }
      </QueryState>
    </Sheet>
  );
}

function vacuumHint(house: House) {
  return house.vacuums.length > 1 ? `${String(house.vacuums.length)} vacuums` : undefined;
}

function VacuumBody({ house, which }: { house: House; which: number }) {
  const actions = useHouseActions();
  const vacuum = house.vacuums[which - 1];
  if (!vacuum) return <Text tone="quiet">No vacuum</Text>;
  return (
    <VacuumCard
      vacuum={vacuum}
      isBusy={actions.isBusy}
      refusal={actions.refusal}
      onRun={(action) => {
        actions.runVacuum(vacuum.id, action);
      }}
      onClean={(roomIds) => {
        actions.cleanVacuumRooms(vacuum.id, roomIds);
      }}
    />
  );
}

/**
One robot vacuum: what it is doing and its three buttons. The setting says
which one, so two vacuums are two cards.
*/
export function VacuumTile({ settings }: WidgetProperties<VacuumSettings>) {
  return (
    <HouseTile
      label="Robot vacuum"
      nameOf={(house) => house.vacuums[settings.which - 1]?.name}
      hint={vacuumHint}
      isEmpty={(house) => house.vacuums[settings.which - 1] === undefined}
      emptyTitle="No vacuum"
    >
      {(house) => <VacuumBody house={house} which={settings.which} />}
    </HouseTile>
  );
}

export function VacuumPreview() {
  return (
    <PreviewTile label="Robot vacuum" hint={() => undefined}>
      {(house) => <VacuumBody house={house} which={1} />}
    </PreviewTile>
  );
}
