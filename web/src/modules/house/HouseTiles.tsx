import { Group, SimpleGrid, Stack, Switch } from '@mantine/core';
import {
  IconCarGarage,
  IconBulb,
  IconLock,
  IconLockOpen,
  IconMinus,
  IconPlayerPlay,
  IconPlus,
  IconTemperature,
  IconTrash,
  IconVideoOff,
  IconWashMachine,
  IconWind,
} from '@tabler/icons-react';
import type { ReactNode } from 'react';
import type { UseQueryResult } from '@tanstack/react-query';
import { MoreForParentsLine, useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Button, Callout, Icon, IconButton, Panel, Sheet, Text, Title } from '@/shared/ds';
import type { House } from '@/lib/wire';
import { NeedsPin } from './NeedsPin';
import { RoomSwitch } from './RoomSwitch';
import { SignalRow } from './SignalRow';
import { SpeakerRow } from './SpeakerRow';
import { useHouse } from './useHouse';
import { useHouseActions } from './useHouseActions';
import { roomsOf } from './rooms';

/**
The id the lights' sheet goes by.
*/
const LIGHTS = 'house.lights';

const evenRows = { gridAutoRows: '1fr' } as const;

interface HouseTileProperties {
  label: string;
  hint?: (house: House) => string;
  onOpen?: () => void;
  children: (house: House) => ReactNode;
}

/**
A House tile: the one read of the house, drawn when Home Assistant is
connected, and the notice that says it is not when it is not.
*/
function HouseTile({ label, hint, onOpen, children }: HouseTileProperties) {
  const query: UseQueryResult<House> = useHouse();
  const frame = { label, ...(onOpen && { onOpen }) };
  if (query.data && !query.data.isConnected) {
    return (
      <WidgetTile
        {...frame}
        notConnected={{
          title: 'Home Assistant is not connected',
          detail: 'A parent connects it in Admin.',
        }}
      />
    );
  }
  return (
    <WidgetTile
      {...frame}
      {...(hint && query.data ? { hint: hint(query.data) } : {})}
      query={query}
    >
      {children}
    </WidgetTile>
  );
}

/**
The server's sentence when a change did not take.
*/
function Refusal({ sentence }: { sentence: string | undefined }) {
  return sentence ? <Callout kind="error" title={sentence} /> : null;
}

/**
A switch per room. It opens every light in the room.
*/
export function LightsTile() {
  const { open } = useOpenSheet();
  const actions = useHouseActions();
  return (
    <HouseTile
      label="Lights"
      hint={(house) =>
        `${String(house.lights.filter((light) => light.isOn).length)} of ${String(house.lights.length)} on`
      }
      onOpen={() => {
        open(LIGHTS);
      }}
    >
      {(house) => (
        <Stack gap="sm" flex={1}>
          <Refusal sentence={actions.refusal} />
          <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="sm" flex={1} style={evenRows}>
            {roomsOf(house.lights).map((room) => (
              <RoomSwitch
                key={room.id}
                name={room.name}
                on={room.lights.filter((light) => light.isOn).length}
                total={room.lights.length}
                needsPin={room.lights.some((light) => light.needsPin)}
                isBusy={actions.isBusy}
                onChange={(isOn) => {
                  actions.setRoom(room.id, isOn);
                }}
              />
            ))}
          </SimpleGrid>
        </Stack>
      )}
    </HouseTile>
  );
}

/**
Scenes: one tap sets the house the way Home Assistant says the scene does.
*/
export function ScenesTile() {
  const actions = useHouseActions();
  return (
    <HouseTile label="Scenes" hint={() => 'One tap sets the house'}>
      {(house) => (
        <Stack gap="sm" flex={1}>
          <Refusal sentence={actions.refusal} />
          <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="sm" flex={1} style={evenRows}>
            {house.scenes.map((scene) => (
              <Button
                key={scene.id}
                size="lg"
                h="100%"
                mih="4em"
                kind="quiet"
                disabled={actions.isBusy}
                leftSection={<Icon of={IconPlayerPlay} size="xl" />}
                {...(scene.needsPin ? { rightSection: <NeedsPin /> } : {})}
                onClick={() => {
                  actions.runScene(scene.id);
                }}
              >
                {scene.name}
              </Button>
            ))}
          </SimpleGrid>
        </Stack>
      )}
    </HouseTile>
  );
}

/**
What each speaker is playing, and how loud.
*/
export function SpeakersTile() {
  const actions = useHouseActions();
  return (
    <HouseTile
      label="Speakers"
      hint={(house) => {
        const playing = house.speakers.filter((speaker) => speaker.isPlaying).length;
        return playing === 0 ? 'All quiet' : `${String(playing)} playing`;
      }}
    >
      {(house) => (
        <Stack gap="sm" flex={1}>
          <Refusal sentence={actions.refusal} />
          {house.speakers.map((speaker) => (
            <SpeakerRow
              key={speaker.id}
              speaker={speaker}
              isBusy={actions.isBusy}
              onToggle={() => {
                actions.changeSpeaker(speaker.id, { isPlaying: !speaker.isPlaying });
              }}
              onVolume={(volume) => {
                actions.changeSpeaker(speaker.id, { volume });
              }}
            />
          ))}
        </Stack>
      )}
    </HouseTile>
  );
}

/**
The cameras by name: no picture ever leaves the server.
*/
export function CamerasTile() {
  return (
    <HouseTile label="Cameras" hint={() => 'No pictures yet'}>
      {(house) => (
        <SimpleGrid cols={2} spacing="sm" flex={1} style={evenRows}>
          {house.cameras.map((camera) => (
            <Panel key={camera.id} kind="contrast" p="sm" mih={0}>
              <Stack gap="xs" h="100%" align="center" justify="center">
                <Icon of={IconVideoOff} size="xl" />
                <Text kind="strong">{camera.name}</Text>
              </Stack>
            </Panel>
          ))}
        </SimpleGrid>
      )}
    </HouseTile>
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

/**
What the dryer says: empty, or running with the minutes the server knows.
*/
function dryerStatus({ isDryerRunning, minutesLeft }: NonNullable<House['laundry']>): string {
  if (!isDryerRunning) return 'Empty';
  return minutesLeft === undefined ? 'Running' : `Running. ${String(minutesLeft)} minutes left`;
}

/**
What a family checks on the way out or up to bed: doors, the garage, the
lights, the heat, the wash and the bins. The wash and the bins are read only.
*/
export function AroundTile() {
  const actions = useHouseActions();
  return (
    <HouseTile
      label="Around the house"
      hint={(house) => {
        const count = needLook(house);
        return count === 0 ? 'All good' : `${String(count)} need a look`;
      }}
    >
      {(house) => {
        const { doors, garage, thermostat, lightsLeftOn } = house.signals;
        const { laundry, bins } = house;
        return (
          <Stack gap="sm" flex={1}>
            <Refusal sentence={actions.refusal} />
            {doors.map((door) => (
              <SignalRow
                key={door.id}
                icon={<Icon of={door.isLocked ? IconLock : IconLockOpen} size="xl" />}
                title={door.name}
                mark={door.needsPin ? <NeedsPin /> : undefined}
                status={door.isLocked ? 'Locked' : 'Unlocked'}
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
            ))}
            {garage ? (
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
            ) : null}
            {lightsLeftOn > 0 ? (
              <SignalRow
                icon={<Icon of={IconBulb} size="xl" />}
                title="Lights left on"
                status={`${String(lightsLeftOn)} on`}
                isUrgent
              />
            ) : null}
            {thermostat ? (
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
            ) : null}
            {laundry ? (
              <>
                <SignalRow
                  icon={<Icon of={IconWashMachine} size="xl" />}
                  title="Washer"
                  status={laundry.isWasherWaiting ? 'Finished. Waiting to be emptied' : 'Empty'}
                  isUrgent={laundry.isWasherWaiting}
                />
                <SignalRow
                  icon={<Icon of={IconWind} size="xl" />}
                  title="Dryer"
                  status={dryerStatus(laundry)}
                />
              </>
            ) : null}
            {bins ? (
              <SignalRow
                icon={<Icon of={IconTrash} size="xl" />}
                title="Bins day"
                status={bins.areOut ? 'Out at the curb' : 'Not out'}
              />
            ) : null}
            <MoreForParentsLine isMore={house.isMoreForParents} />
          </Stack>
        );
      }}
    </HouseTile>
  );
}

/**
Every light in the house, room by room, full screen.
*/
export function LightsSheet({ subject, onClose }: SheetProperties) {
  const house = useHouse();
  const actions = useHouseActions();
  const lights = house.data?.lights ?? [];
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title="Lights"
      aside={`${String(lights.filter((light) => light.isOn).length)} of ${String(lights.length)} on`}
    >
      <Stack gap="md">
        <Refusal sentence={actions.refusal} />
        <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md">
          {roomsOf(lights).map((room) => (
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
        </SimpleGrid>
      </Stack>
    </Sheet>
  );
}
