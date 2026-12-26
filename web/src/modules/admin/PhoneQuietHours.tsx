import { Group, Stack, Switch, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { PhoneQuietHours as Hours, Settings } from '@/lib/wire';
import { Button, FailCallout, Panel, Text } from '@/shared/ds';
import { useSaveQuietHours } from './usePhoneSettings';

/**
The household's quiet hours for phones: inside the window only urgent notices
are sent. It may pass midnight. The server keeps no times while they are off,
so off shows the usual night, grayed, and only the switch counts as a change.
*/
const USUAL = { start: '22:00', end: '06:00' };

export function PhoneQuietHours({ settings, hours }: { settings: Settings; hours: Hours }) {
  const save = useSaveQuietHours();
  const [enabled, setEnabled] = useState(hours.enabled);
  const [start, setStart] = useState(hours.start);
  const [end, setEnd] = useState(hours.end);
  const isChanged =
    enabled !== hours.enabled || (enabled && (start !== hours.start || end !== hours.end));
  return (
    <Panel kind="outlined" p="md">
      <form
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate({
            held: settings,
            hours: enabled ? { enabled, start, end } : { enabled, ...USUAL },
          });
        }}
      >
        <Stack gap="sm">
          <Group justify="space-between" wrap="nowrap">
            <Stack gap={0}>
              <Text kind="strong">Quiet hours</Text>
              <Text size="sm" tone="quiet">
                Only urgent notices reach phones.
              </Text>
            </Stack>
            <Switch
              aria-label="Quiet hours"
              checked={enabled}
              onChange={(event) => {
                const isOn = event.currentTarget.checked;
                setEnabled(isOn);
                if (isOn) return;
                setStart(USUAL.start);
                setEnd(USUAL.end);
              }}
            />
          </Group>
          <Group gap="sm" align="end">
            <TextInput
              type="time"
              label="From"
              required
              disabled={!enabled}
              value={start}
              onChange={(event) => {
                setStart(event.currentTarget.value);
              }}
            />
            <TextInput
              type="time"
              label="To"
              required
              disabled={!enabled}
              value={end}
              onChange={(event) => {
                setEnd(event.currentTarget.value);
              }}
            />
            <Button type="submit" disabled={!isChanged || save.isPending}>
              Save
            </Button>
          </Group>
          <FailCallout error={save.error} />
        </Stack>
      </form>
    </Panel>
  );
}
