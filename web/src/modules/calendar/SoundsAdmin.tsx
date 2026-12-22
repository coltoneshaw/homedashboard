import { Group, Stack, Switch, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { Sounds, SoundsInput } from '@/lib/wire';
import { Button, Panel, Text, Title } from '@/shared/ds';
import { useSaveSounds, useSounds } from '@/shared/sounds';
import { QueryState } from '@/shared/ui/QueryState';

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;

/**
What the server holds, as the input that would save it unchanged.
*/
function inputOf(sounds: Sounds): SoundsInput {
  return {
    muted: sounds.muted,
    quietHours: sounds.quietHours,
    calendars: sounds.calendars.map(({ feedId, chime, minutesBefore }) => ({
      feedId,
      chime,
      minutesBefore,
    })),
  };
}

function Toggle({
  label,
  detail,
  isOn,
  onChange,
}: {
  label: string;
  detail?: string;
  isOn: boolean;
  onChange: (isOn: boolean) => void;
}) {
  return (
    <Group justify="space-between" wrap="nowrap" align="flex-start">
      <Stack gap={0}>
        <Text kind="strong">{label}</Text>
        {detail ? (
          <Text size="sm" tone="quiet">
            {detail}
          </Text>
        ) : null}
      </Stack>
      <Switch
        checked={isOn}
        size="lg"
        aria-label={label}
        onChange={(event) => {
          onChange(event.currentTarget.checked);
        }}
      />
    </Group>
  );
}

function Time({
  label,
  value,
  onSave,
}: {
  label: string;
  value: string;
  onSave: (value: string) => void;
}) {
  const [draft, setDraft] = useState(value);
  const [seen, setSeen] = useState(value);
  if (seen !== value) {
    setSeen(value);
    setDraft(value);
  }
  return (
    <TextInput
      type="time"
      label={label}
      value={draft}
      error={TIME.test(draft) ? undefined : 'Use a time like 21:00'}
      onChange={(event) => {
        const next = event.currentTarget.value;
        setDraft(next);
        if (next !== value && TIME.test(next)) onSave(next);
      }}
    />
  );
}

function Form({ sounds }: { sounds: Sounds }) {
  const save = useSaveSounds();
  const change = (edit: (input: SoundsInput) => SoundsInput) => {
    save.mutate(edit(inputOf(sounds)));
  };
  return (
    <Stack gap="md" maw={1100}>
      <Panel kind="plain" p="lg">
        <Stack gap="md">
          <Title order={3}>Mute the wall</Title>
          <Toggle
            label="Sounds are on"
            detail="Turn off to silence every chime and alarm. Banners and the screen alert still show."
            isOn={!sounds.muted}
            onChange={(on) => {
              change((input) => ({ ...input, muted: !on }));
            }}
          />
        </Stack>
      </Panel>
      <Panel kind="plain" p="lg">
        <Stack gap="md">
          <Title order={3}>Quiet hours</Title>
          <Toggle
            label="No sound at night"
            detail="Nothing sounds between these times. A timer alarm still flashes on screen."
            isOn={sounds.quietHours.enabled}
            onChange={(on) => {
              change((input) => ({ ...input, quietHours: { ...input.quietHours, enabled: on } }));
            }}
          />
          <Group gap="lg" align="flex-start">
            <Time
              label="From"
              value={sounds.quietHours.start}
              onSave={(start) => {
                change((input) => ({ ...input, quietHours: { ...input.quietHours, start } }));
              }}
            />
            <Time
              label="To"
              value={sounds.quietHours.end}
              onSave={(end) => {
                change((input) => ({ ...input, quietHours: { ...input.quietHours, end } }));
              }}
            />
          </Group>
        </Stack>
      </Panel>
      <Panel kind="plain" p="lg">
        <Stack gap="md">
          <Title order={3}>Chime before an event</Title>
          {sounds.calendars.length === 0 ? (
            <Text tone="quiet">No calendars are on the wall yet. Show one under Calendar.</Text>
          ) : null}
          {sounds.calendars.map((feed) => (
            <Group
              key={feed.feedId}
              justify="space-between"
              wrap="wrap"
              role="group"
              aria-label={feed.name}
            >
              <Toggle
                label={`Chime for ${feed.name}`}
                isOn={feed.chime}
                onChange={(on) => {
                  change((input) => ({
                    ...input,
                    calendars: input.calendars.map((each) =>
                      each.feedId === feed.feedId ? { ...each, chime: on } : each,
                    ),
                  }));
                }}
              />
              <Group gap="xs">
                {([5, 10] as const).map((minutes) => (
                  <Button
                    key={minutes}
                    kind={feed.minutesBefore === minutes ? 'primary' : 'quiet'}
                    aria-pressed={feed.minutesBefore === minutes}
                    aria-label={`${String(minutes)} minutes before, ${feed.name}`}
                    onClick={() => {
                      change((input) => ({
                        ...input,
                        calendars: input.calendars.map((each) =>
                          each.feedId === feed.feedId ? { ...each, minutesBefore: minutes } : each,
                        ),
                      }));
                    }}
                  >
                    {minutes} minutes
                  </Button>
                ))}
              </Group>
            </Group>
          ))}
        </Stack>
      </Panel>
      {save.isError ? <Text tone="urgent">{save.error.message}</Text> : null}
    </Stack>
  );
}

/**
Admin, Sounds: mute, quiet hours, and how long before an event each
calendar chimes. Every change is saved at once.
*/
export function SoundsAdmin() {
  const sounds = useSounds();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Sounds</Title>
        <Text tone="quiet">
          What the wall plays: a chime before an event and the timer's alarm. The picture always
          shows; these only decide the sound.
        </Text>
      </Stack>
      <QueryState query={sounds} errorTitle="Could not load the sound settings">
        {(data) => <Form sounds={data} />}
      </QueryState>
    </Stack>
  );
}
