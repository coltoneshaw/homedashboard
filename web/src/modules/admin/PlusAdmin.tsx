import { Group, Stack, Switch } from '@mantine/core';
import { IconArrowDown, IconArrowUp } from '@tabler/icons-react';
import { SectionHeader } from '@/shared/admin';
import {
  fullPlusList,
  movedPlusList,
  switchedPlusList,
  usePlusList,
  useRegistry,
  useSavePlusList,
} from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { Badge, FailCallout, Icon, IconButton, Panel, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';

/**
Admin, Plus button: what the dock's Add list offers, in its order. One list
for the household. It shows the actions of the modules that are on; a save
sends back every entry the server holds, those it does not show included,
each in its place.
*/
export function PlusAdmin() {
  const plus = usePlusList();
  const save = useSavePlusList();
  const { adds, modules } = useRegistry();
  const nameOf = (action: AddAction) =>
    modules.find((module) => module.id === action.id.split('.', 1)[0])?.name ?? '';
  return (
    <Stack gap="md">
      <SectionHeader title="Plus button" about="What Add in the dock offers, in this order." />
      <FailCallout error={save.error} />
      <QueryState query={plus} errorTitle="Could not load the plus button">
        {(held) => {
          const list = fullPlusList(held.actions, adds);
          const byId = new Map(adds.map((action) => [action.id, action]));
          const shown = list
            .map((entry) => ({ action: byId.get(entry.id), isOn: entry.on }))
            .filter((row): row is { action: AddAction; isOn: boolean } => row.action !== undefined);
          const drawn = new Set(shown.map(({ action }) => action.id));
          return (
            <Stack gap="xs">
              {shown.map(({ action, isOn }, index) => (
                <Panel key={action.id} kind="outlined" p="md">
                  <Group justify="space-between" wrap="nowrap">
                    <Group gap="md" wrap="nowrap">
                      <Text tone="quiet">{index + 1}</Text>
                      <Icon of={action.icon} size="md" tone="quiet" />
                      <Stack gap={2}>
                        <Group gap="xs">
                          <Text kind="strong">{action.label}</Text>
                          {action.who === 'parents' ? <Badge tone="plain">Parents</Badge> : null}
                        </Group>
                        <Text size="sm" tone="quiet">
                          {nameOf(action)}
                        </Text>
                      </Stack>
                    </Group>
                    <Group gap="xs" wrap="nowrap">
                      <IconButton
                        kind="soft"
                        label={`Move ${action.label} up`}
                        icon={IconArrowUp}
                        disabled={save.isPending || index === 0}
                        onClick={() => {
                          save.mutate(movedPlusList(list, drawn, action.id, -1));
                        }}
                      />
                      <IconButton
                        kind="soft"
                        label={`Move ${action.label} down`}
                        icon={IconArrowDown}
                        disabled={save.isPending || index === shown.length - 1}
                        onClick={() => {
                          save.mutate(movedPlusList(list, drawn, action.id, 1));
                        }}
                      />
                      <Switch
                        aria-label={action.label}
                        checked={isOn}
                        disabled={save.isPending}
                        onChange={(event) => {
                          save.mutate(
                            switchedPlusList(list, action.id, event.currentTarget.checked),
                          );
                        }}
                      />
                    </Group>
                  </Group>
                </Panel>
              ))}
            </Stack>
          );
        }}
      </QueryState>
    </Stack>
  );
}
