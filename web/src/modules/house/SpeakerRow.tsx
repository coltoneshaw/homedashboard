import { ActionIcon, Group, Slider, Stack } from '@mantine/core';
import { IconPlayerPauseFilled, IconPlayerPlayFilled, IconVolume } from '@tabler/icons-react';
import { Badge, Panel, Text } from '@/shared/ds';
import type { Speaker } from './houseFixtures';

interface SpeakerRowProperties {
  speaker: Speaker;
  onToggle: () => void;
  onVolume: (volume: number) => void;
}

/**
One speaker: the room it is in, what is on it, a big play or pause button
and its volume.
*/
export function SpeakerRow({ speaker, onToggle, onVolume }: SpeakerRowProperties) {
  const { room, track, artist, isPlaying, volume } = speaker;
  return (
    <Panel kind={isPlaying ? 'surface' : 'lane'} p="md" flex={1}>
      <Stack gap="md" h="100%" justify="center">
        <Group wrap="nowrap" gap="md">
          <ActionIcon
            size="lg"
            variant={isPlaying ? 'filled' : 'default'}
            aria-label={isPlaying ? `Pause ${room}` : `Play ${room}`}
            onClick={onToggle}
          >
            {isPlaying ? (
              <IconPlayerPauseFilled aria-hidden />
            ) : (
              <IconPlayerPlayFilled aria-hidden />
            )}
          </ActionIcon>
          <Stack gap={0} flex={1} miw={0}>
            <Text size="sm" tone="quiet">
              {room}
            </Text>
            <Text size="lg" kind="strong" truncate>
              {track}
            </Text>
            <Text size="sm" tone="quiet" truncate>
              {artist}
            </Text>
          </Stack>
          <Badge tone={isPlaying ? 'strong' : 'plain'}>{isPlaying ? 'Playing' : 'Paused'}</Badge>
        </Group>
        <Group wrap="nowrap" gap="md">
          <IconVolume size="1.5em" aria-hidden />
          <Slider
            flex={1}
            size="lg"
            min={0}
            max={100}
            step={5}
            value={volume}
            onChange={onVolume}
            label={null}
            thumbLabel={`${room} volume`}
          />
          <Text size="sm" kind="strong" miw="2em" ta="end">
            {volume}
          </Text>
        </Group>
      </Stack>
    </Panel>
  );
}
