import {
  ActionIcon,
  Box,
  Button,
  Grid,
  Group,
  Paper,
  SimpleGrid,
  Stack,
  Switch,
  Text,
  Title,
} from '@mantine/core';
import {
  IconDoor,
  IconCarGarage,
  IconLock,
  IconLockOpen,
  IconMinus,
  IconMoon,
  IconMovie,
  IconPlus,
  IconPower,
  IconSun,
  IconTemperature,
  IconTrash,
  IconVideoOff,
  IconWashMachine,
  IconWind,
} from '@tabler/icons-react';
import { useState } from 'react';
import { Notice, PageBar, samplePeople, SchemeToggle, Sheet, Tile } from '@/shared/ds';
import { Screen } from '@/shared/board';
import {
  sampleCameras,
  sampleInside,
  sampleLights,
  sampleLightsOn,
  sampleRooms,
  sampleScenes,
  sampleSignals,
  sampleSpeakers,
} from './houseFixtures';
import type { HouseSignals, Scene, SceneId, Speaker } from './houseFixtures';
import { RoomSwitch } from './RoomSwitch';
import { SignalRow } from './SignalRow';
import { SpeakerRow } from './SpeakerRow';

const sceneIcons = {
  movie: <IconMovie size="1.75em" aria-hidden />,
  bedtime: <IconMoon size="1.75em" aria-hidden />,
  morning: <IconSun size="1.75em" aria-hidden />,
  off: <IconPower size="1.75em" aria-hidden />,
} as const;

const fillHeight = {
  root: { display: 'flex', flexDirection: 'column' },
  inner: { flex: 1 },
} as const;
const evenRows = { gridAutoRows: '1fr' } as const;

/**
The House screen, drafted on sample data: a switch per room, scenes that set
the whole house in one tap, what each speaker is playing, the cameras, and
the things a family checks on the way out or up to bed. Nothing here reaches
a real light or lock until Home Assistant is connected; every change lasts
only on this screen.
*/
export function HousePage() {
  const [lightsOn, setLightsOn] = useState<readonly string[]>(sampleLightsOn);
  const [scene, setScene] = useState<SceneId>();
  const [speakers, setSpeakers] = useState<readonly Speaker[]>(sampleSpeakers);
  const [signals, setSignals] = useState<HouseSignals>(sampleSignals);
  const [isDryerRunning, setIsDryerRunning] = useState(false);
  const [isLightsOpen, setIsLightsOpen] = useState(false);

  const setLights = (ids: readonly string[], isOn: boolean) => {
    setScene(undefined);
    setLightsOn((previous) => {
      const others = previous.filter((id) => !ids.includes(id));
      return isOn ? [...others, ...ids] : others;
    });
  };

  const run = (chosen: Scene) => {
    setScene(chosen.id);
    setLightsOn(chosen.lightsOn);
    if (chosen.isQuiet) {
      setSpeakers((previous) => previous.map((speaker) => ({ ...speaker, isPlaying: false })));
    }
    if (chosen.isLockingUp) {
      setSignals((previous) => ({
        ...previous,
        isFrontLocked: true,
        isBackLocked: true,
        isGarageOpen: false,
      }));
    }
  };

  const changeSpeaker = (id: string, change: Partial<Speaker>) => {
    setSpeakers((previous) =>
      previous.map((speaker) => (speaker.id === id ? { ...speaker, ...change } : speaker)),
    );
  };

  const change = (next: Partial<HouseSignals>) => {
    setSignals((previous) => ({ ...previous, ...next }));
  };

  const needLook = [
    !signals.isFrontLocked,
    !signals.isBackLocked,
    signals.isGarageOpen,
    signals.isWasherWaiting,
  ].filter(Boolean).length;
  const playing = speakers.filter((speaker) => speaker.isPlaying).length;

  return (
    <Screen
      active="/house"
      people={samplePeople}
      header={<PageBar title="House" actions={<SchemeToggle />} />}
    >
      <Grid columns={24} gap="md" align="stretch" flex={1} styles={fillHeight}>
        <Grid.Col span={{ base: 24, lg: 9 }}>
          <Stack gap="md" h="100%">
            <Box flex={3}>
              <Tile
                label="Lights"
                hint={`${lightsOn.length} of ${sampleLights.length} on`}
                onOpen={() => {
                  setIsLightsOpen(true);
                }}
              >
                <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="sm" flex={1} style={evenRows}>
                  {sampleRooms.map((room) => (
                    <RoomSwitch
                      key={room.id}
                      name={room.name}
                      on={room.lights.filter((light) => lightsOn.includes(light.id)).length}
                      total={room.lights.length}
                      onChange={(isOn) => {
                        setLights(
                          room.lights.map((light) => light.id),
                          isOn,
                        );
                      }}
                    />
                  ))}
                </SimpleGrid>
              </Tile>
            </Box>
            <Box flex={2}>
              <Tile label="Scenes" hint="One tap sets the house">
                <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="sm" flex={1} style={evenRows}>
                  {sampleScenes.map((each) => (
                    <Button
                      key={each.id}
                      size="lg"
                      h="100%"
                      mih="4em"
                      {...(scene === each.id
                        ? { color: 'sun', variant: 'filled' }
                        : { variant: 'default' })}
                      aria-pressed={scene === each.id}
                      leftSection={sceneIcons[each.id]}
                      onClick={() => {
                        run(each);
                      }}
                    >
                      {each.name}
                    </Button>
                  ))}
                </SimpleGrid>
              </Tile>
            </Box>
          </Stack>
        </Grid.Col>

        <Grid.Col span={{ base: 24, lg: 8 }}>
          <Stack gap="md" h="100%">
            <Box flex={3}>
              <Tile label="Speakers" hint={playing === 0 ? 'All quiet' : `${playing} playing`}>
                <Stack gap="sm" flex={1}>
                  {speakers.map((speaker) => (
                    <SpeakerRow
                      key={speaker.id}
                      speaker={speaker}
                      onToggle={() => {
                        changeSpeaker(speaker.id, { isPlaying: !speaker.isPlaying });
                      }}
                      onVolume={(volume) => {
                        changeSpeaker(speaker.id, { volume });
                      }}
                    />
                  ))}
                </Stack>
              </Tile>
            </Box>
            <Box flex={2}>
              <Tile label="Cameras" hint="No pictures yet">
                <SimpleGrid cols={2} spacing="sm" flex={1} style={evenRows}>
                  {sampleCameras.map((camera) => (
                    <Paper key={camera} variant="contrast" p="md" mih="5em">
                      <Stack gap="xs" h="100%" align="center" justify="center">
                        <IconVideoOff size="1.75em" aria-hidden />
                        <Text fw={700}>{camera}</Text>
                      </Stack>
                    </Paper>
                  ))}
                </SimpleGrid>
              </Tile>
            </Box>
          </Stack>
        </Grid.Col>

        <Grid.Col span={{ base: 24, lg: 7 }}>
          <Stack gap="md" h="100%">
            <Box flex={1}>
              <Tile
                label="Around the house"
                hint={needLook === 0 ? 'All good' : `${needLook} need a look`}
              >
                <Stack gap="sm" flex={1}>
                  <SignalRow
                    icon={
                      signals.isFrontLocked ? (
                        <IconLock size="1.75em" aria-hidden />
                      ) : (
                        <IconLockOpen size="1.75em" aria-hidden />
                      )
                    }
                    title="Front door"
                    status={signals.isFrontLocked ? 'Locked' : 'Unlocked'}
                    isUrgent={!signals.isFrontLocked}
                    action={
                      <Button
                        variant="default"
                        aria-label={
                          signals.isFrontLocked ? 'Unlock the front door' : 'Lock the front door'
                        }
                        onClick={() => {
                          change({ isFrontLocked: !signals.isFrontLocked });
                        }}
                      >
                        {signals.isFrontLocked ? 'Unlock' : 'Lock'}
                      </Button>
                    }
                  />
                  <SignalRow
                    icon={<IconDoor size="1.75em" aria-hidden />}
                    title="Back door"
                    status={signals.isBackLocked ? 'Locked' : 'Unlocked'}
                    isUrgent={!signals.isBackLocked}
                    action={
                      <Button
                        variant="default"
                        aria-label={
                          signals.isBackLocked ? 'Unlock the back door' : 'Lock the back door'
                        }
                        onClick={() => {
                          change({ isBackLocked: !signals.isBackLocked });
                        }}
                      >
                        {signals.isBackLocked ? 'Unlock' : 'Lock'}
                      </Button>
                    }
                  />
                  <SignalRow
                    icon={<IconCarGarage size="1.75em" aria-hidden />}
                    title="Garage"
                    status={signals.isGarageOpen ? 'Open for 40 minutes' : 'Closed'}
                    isUrgent={signals.isGarageOpen}
                    action={
                      <Button
                        variant="default"
                        aria-label={signals.isGarageOpen ? 'Close the garage' : 'Open the garage'}
                        onClick={() => {
                          change({ isGarageOpen: !signals.isGarageOpen });
                        }}
                      >
                        {signals.isGarageOpen ? 'Close' : 'Open'}
                      </Button>
                    }
                  />
                  <SignalRow
                    icon={<IconTemperature size="1.75em" aria-hidden />}
                    title={`${sampleInside}° inside`}
                    status={`Heating to ${signals.heatTo}°`}
                    action={
                      <Group gap="xs" wrap="nowrap">
                        <ActionIcon
                          variant="default"
                          aria-label="Cooler"
                          onClick={() => {
                            change({ heatTo: signals.heatTo - 1 });
                          }}
                        >
                          <IconMinus aria-hidden />
                        </ActionIcon>
                        <ActionIcon
                          variant="default"
                          aria-label="Warmer"
                          onClick={() => {
                            change({ heatTo: signals.heatTo + 1 });
                          }}
                        >
                          <IconPlus aria-hidden />
                        </ActionIcon>
                      </Group>
                    }
                  />
                  <SignalRow
                    icon={<IconWashMachine size="1.75em" aria-hidden />}
                    title="Washer"
                    status={signals.isWasherWaiting ? 'Finished. Move it to the dryer' : 'Empty'}
                    isUrgent={signals.isWasherWaiting}
                    {...(signals.isWasherWaiting
                      ? {
                          action: (
                            <Button
                              variant="default"
                              onClick={() => {
                                change({ isWasherWaiting: false });
                                setIsDryerRunning(true);
                              }}
                            >
                              Moved it
                            </Button>
                          ),
                        }
                      : {})}
                  />
                  <SignalRow
                    icon={<IconWind size="1.75em" aria-hidden />}
                    title="Dryer"
                    status={isDryerRunning ? 'Running. 50 minutes left' : 'Empty'}
                  />
                  <SignalRow
                    icon={<IconTrash size="1.75em" aria-hidden />}
                    title="Bins day"
                    status={
                      signals.areBinsOut ? 'Out at the curb' : 'Trash and recycling, tomorrow'
                    }
                    {...(signals.areBinsOut
                      ? {}
                      : {
                          action: (
                            <Button
                              variant="default"
                              onClick={() => {
                                change({ areBinsOut: true });
                              }}
                            >
                              They are out
                            </Button>
                          ),
                        })}
                  />
                </Stack>
              </Tile>
            </Box>
            <Notice
              kind="not-connected"
              title="This is sample content"
              detail="The real lights, locks, speakers and cameras show up here once Home Assistant is connected."
            />
          </Stack>
        </Grid.Col>
      </Grid>

      <Sheet
        isOpen={isLightsOpen}
        onClose={() => {
          setIsLightsOpen(false);
        }}
        title="Lights"
        aside={`${lightsOn.length} of ${sampleLights.length} on`}
      >
        <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md">
          {sampleRooms.map((room) => (
            <Paper key={room.id} p="lg">
              <Stack gap="lg">
                <Title order={3}>{room.name}</Title>
                {room.lights.map((light) => (
                  <Switch
                    key={light.id}
                    size="xl"
                    color="sun"
                    label={light.name}
                    aria-label={`${room.name}: ${light.name}`}
                    checked={lightsOn.includes(light.id)}
                    onChange={(event) => {
                      setLights([light.id], event.currentTarget.checked);
                    }}
                  />
                ))}
              </Stack>
            </Paper>
          ))}
        </SimpleGrid>
      </Sheet>
    </Screen>
  );
}
