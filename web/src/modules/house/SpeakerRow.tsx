import { Group, Slider, Stack } from '@mantine/core';
import { useState } from 'react';
import { IconPlayerPauseFilled, IconPlayerPlayFilled, IconVolume } from '@tabler/icons-react';
import { Badge, IconButton, Panel, Text, Icon } from '@/shared/ds';
import type { HouseSpeaker } from '@/lib/wire';
import { NeedsPin } from './NeedsPin';

interface SpeakerRowProperties {
  speaker: HouseSpeaker;
  /**
  A change is on its way: the controls wait.
  */
  isBusy: boolean;
  onToggle: () => void;
  onVolume: (volume: number) => void;
  /**
  A short tile: the room, what is on and play or pause, without the artist,
  the badge or the volume.
  */
  isCompact?: boolean;
}

/**
One speaker: the room it is in, what is on it, a big play or pause button
and its volume.
*/
export function SpeakerRow({
  speaker,
  isBusy,
  onToggle,
  onVolume,
  isCompact = false,
}: SpeakerRowProperties) {
  const { room, track, artist, isPlaying, volume, needsPin } = speaker;
  // Where the slider is while a finger is on it; the server's volume the rest of the time.
  const [dragged, setDragged] = useState<number | null>(null);
  return (
    <Panel kind={isPlaying ? 'surface' : 'lane'} p={isCompact ? 'sm' : 'md'} flex={1}>
      <Stack gap="md" h="100%" justify="center">
        <Group wrap={isCompact ? 'nowrap' : 'wrap'} gap="md">
          <IconButton
            size="lg"
            kind={isPlaying ? 'primary' : 'quiet'}
            label={isPlaying ? `Pause ${room}` : `Play ${room}`}
            disabled={isBusy}
            onClick={onToggle}
          >
            {isPlaying ? <Icon of={IconPlayerPauseFilled} /> : <Icon of={IconPlayerPlayFilled} />}
          </IconButton>
          <Stack gap={0} flex={1} miw={isCompact ? 0 : '7em'}>
            <Group gap="xs" wrap="nowrap">
              <Text size="sm" tone="quiet" lineClamp={1} isWholeOnTap>
                {room}
              </Text>
              {needsPin ? <NeedsPin /> : null}
            </Group>
            <Text size="lg" kind="strong" lineClamp={isCompact ? 1 : 2} isWholeOnTap>
              {track ?? speaker.name}
            </Text>
            {artist && !isCompact ? (
              <Text size="sm" tone="quiet" lineClamp={1} isWholeOnTap>
                {artist}
              </Text>
            ) : null}
          </Stack>
          {isCompact ? null : (
            <Badge tone={isPlaying ? 'strong' : 'plain'}>{isPlaying ? 'Playing' : 'Paused'}</Badge>
          )}
        </Group>
        {isCompact ? null : (
          <Group wrap="nowrap" gap="md">
            <Icon of={IconVolume} size="lg" />
            <Slider
              flex={1}
              size="lg"
              min={0}
              max={100}
              step={5}
              value={dragged ?? volume}
              disabled={isBusy}
              onChange={setDragged}
              onChangeEnd={(next) => {
                onVolume(next);
                setDragged(null);
              }}
              label={null}
              thumbLabel={`${room} volume`}
            />
            <Text size="sm" kind="strong" miw="2em" ta="end">
              {dragged ?? volume}
            </Text>
          </Group>
        )}
      </Stack>
    </Panel>
  );
}
