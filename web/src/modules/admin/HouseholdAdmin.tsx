import { Group, NativeSelect, NumberInput, Stack, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { Settings } from '@/lib/wire';
import { Button, Callout, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHousehold, useSaveHousehold } from './useHousehold';

const weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

/**
A coordinate as the field shows it: empty when there is none.
*/
const shown = (value: number | null | undefined) =>
  typeof value === 'number' ? String(value) : '';

/**
What was typed, as a number, or undefined when it is empty or not a number.
*/
function parsed(text: string): number | undefined {
  const trimmed = text.trim();
  if (trimmed === '') return undefined;
  const value = Number(trimmed);
  return Number.isFinite(value) ? value : undefined;
}

interface HouseholdFormProperties {
  settings: Settings;
}

function HouseholdForm({ settings }: HouseholdFormProperties) {
  const save = useSaveHousehold();
  const [timezone, setTimezone] = useState(settings.timezone);
  const [resetWeekday, setResetWeekday] = useState(settings.resetWeekday);
  const [dinnerTime, setDinnerTime] = useState(settings.dinnerTime);
  const [idleSeconds, setIdleSeconds] = useState(settings.idleSeconds);
  const [latitude, setLatitude] = useState(shown(settings.latitude));
  const [longitude, setLongitude] = useState(shown(settings.longitude));

  const lat = parsed(latitude);
  const lon = parsed(longitude);
  const hasLat = latitude.trim() !== '';
  const hasLon = longitude.trim() !== '';
  const hasPlace = typeof settings.latitude === 'number' && typeof settings.longitude === 'number';
  let problem: string | undefined;
  if (hasLat !== hasLon) {
    problem = 'Fill in both the latitude and the longitude, or leave both empty.';
  } else if (hasLat && (lat === undefined || lon === undefined)) {
    problem = 'The latitude and longitude are numbers, such as 40 and -90.';
  }

  const submit = () => {
    if (problem !== undefined) return;
    save.mutate({
      timezone,
      resetWeekday,
      dinnerTime,
      idleSeconds,
      // Always the current place: the server keeps it only when it is left out,
      // and an empty pair clears it on purpose.
      ...(lat === undefined || lon === undefined
        ? { clearPlace: hasPlace }
        : { latitude: lat, longitude: lon }),
    });
  };

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        submit();
      }}
    >
      <Stack gap="md" maw={480}>
        <TextInput
          label="Time zone"
          description="An IANA name, such as America/Chicago."
          value={timezone}
          onChange={(event) => {
            setTimezone(event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Weekly reset"
          data={weekdays.map((name, index) => ({ value: String(index + 1), label: name }))}
          value={String(resetWeekday)}
          onChange={(event) => {
            setResetWeekday(Number(event.currentTarget.value));
          }}
        />
        <TextInput
          label="Dinner time"
          description="As HH:MM."
          value={dinnerTime}
          onChange={(event) => {
            setDinnerTime(event.currentTarget.value);
          }}
        />
        <NumberInput
          label="Idle seconds"
          min={1}
          allowDecimal={false}
          value={idleSeconds}
          onChange={(value) => {
            if (typeof value === 'number') setIdleSeconds(value);
          }}
        />
        <Stack gap="xs">
          <Text size="sm" tone="quiet">
            The household’s place, for the Clock’s sunrise and sunset. Both fields, or neither.
          </Text>
          <Group gap="sm" align="flex-start" grow>
            <TextInput
              label="Latitude"
              placeholder="40"
              inputMode="decimal"
              value={latitude}
              onChange={(event) => {
                setLatitude(event.currentTarget.value);
              }}
            />
            <TextInput
              label="Longitude"
              placeholder="-90"
              inputMode="decimal"
              value={longitude}
              onChange={(event) => {
                setLongitude(event.currentTarget.value);
              }}
            />
          </Group>
        </Stack>
        {problem ? (
          <Callout kind="error" title="Check the place">
            {problem}
          </Callout>
        ) : null}
        {save.error ? (
          <Callout kind="error" title="That did not save">
            {save.error.message}
          </Callout>
        ) : null}
        {save.isSuccess ? <Text size="sm">Saved.</Text> : null}
        <Group>
          <Button type="submit" disabled={save.isPending || problem !== undefined}>
            Save
          </Button>
        </Group>
      </Stack>
    </form>
  );
}

/**
Admin, Household: the settings the whole house shares, and where it is.
*/
export function HouseholdAdmin() {
  const household = useHousehold();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Household</Title>
        <Text tone="quiet">
          Time zone, the weekly reset, dinner time and the household’s place.
        </Text>
      </Stack>
      <QueryState query={household} errorTitle="Could not load the settings">
        {(settings) => <HouseholdForm settings={settings} />}
      </QueryState>
    </Stack>
  );
}
