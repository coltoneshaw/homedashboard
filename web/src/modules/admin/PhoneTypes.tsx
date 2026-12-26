import { Group, Stack, Switch } from '@mantine/core';
import type { PushType } from '@/lib/wire';
import { useModuleSwitches } from '@/shared/board';
import { FailCallout, Panel, Text } from '@/shared/ds';
import { useSwitchPhoneType } from './usePhoneSettings';

/**
Which kinds of notice reach phones, each by the one line a phone shows for it.
A kind is on until a parent turns it off.
*/
export function PhoneTypes({ types }: { types: PushType[] }) {
  return types.length === 0 ? null : <TypeList types={types} />;
}

function TypeList({ types }: { types: PushType[] }) {
  const change = useSwitchPhoneType();
  const modules = useModuleSwitches();
  const nameOf = (id: string) => modules.data?.modules.find((one) => one.id === id)?.name ?? id;
  return (
    <Stack gap="xs">
      <Text kind="strong">Sent to phones</Text>
      <FailCallout error={change.error} />
      {types.map((type) => (
        <Panel key={type.type} kind="outlined" p="md">
          <Group justify="space-between" wrap="nowrap">
            <Stack gap={0}>
              <Text>{type.line}</Text>
              <Text size="sm" tone="quiet">
                {nameOf(type.module)}
              </Text>
            </Stack>
            <Switch
              aria-label={type.line}
              checked={type.phone}
              disabled={change.isPending}
              onChange={(event) => {
                void change.turn(type, event.currentTarget.checked);
              }}
            />
          </Group>
        </Panel>
      ))}
    </Stack>
  );
}
