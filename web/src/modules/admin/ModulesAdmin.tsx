import { Group, Stack, Switch } from '@mantine/core';
import { useState } from 'react';
import type { Uses } from '@/lib/wire';
import { Badge, FailCallout, Panel, Text } from '@/shared/ds';
import { SectionHeader } from '@/shared/admin';
import { useModuleSwitches, useSwitchModule } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { UsesConfirm } from './UsesConfirm';
import { isUsed } from './uses';
import { useAskUses } from './useUses';

/**
Admin, Modules: which parts of the dashboard this family has. A module that
is off leaves the dock, its pages do not open and its tiles are not drawn;
what it holds is kept for when it comes back. Before one goes off the server
is asked what uses it, and when goals or tiles do the parent is asked first.
*/
export function ModulesAdmin() {
  const switches = useModuleSwitches();
  const change = useSwitchModule();
  const ask = useAskUses();
  const [asking, setAsking] = useState<{ id: string; name: string; uses: Uses }>();
  const [isReading, setReading] = useState(false);
  const [readError, setReadError] = useState<Error>();
  const switchOff = async (id: string, name: string) => {
    setReadError(undefined);
    setReading(true);
    try {
      const uses = await ask.ofModule(id);
      if (isUsed(uses)) setAsking({ id, name, uses });
      else change.mutate({ id, isEnabled: false });
    } catch (error: unknown) {
      setReadError(error instanceof Error ? error : new Error('That did not work.'));
    } finally {
      setReading(false);
    }
  };
  return (
    <Stack gap="md">
      <SectionHeader
        title="Modules"
        about="Switch off what this family does not use. It leaves the wall; nothing it holds is lost."
      />
      <FailCallout error={change.error ?? readError} />
      <QueryState query={switches} errorTitle="Could not load the modules">
        {(list) => (
          <Stack gap="xs">
            {list.modules.map((module) => (
              <Panel key={module.id} kind="outlined" p="md">
                <Group justify="space-between" wrap="nowrap">
                  <Stack gap={2}>
                    <Group gap="xs">
                      <Text kind="strong">{module.name}</Text>
                      {module.isCore ? <Badge tone="plain">Always on</Badge> : null}
                    </Group>
                    <Text size="sm" tone="quiet">
                      {module.about}
                    </Text>
                  </Stack>
                  <Switch
                    aria-label={module.name}
                    checked={module.isEnabled}
                    disabled={module.isCore || change.isPending || isReading}
                    onChange={(event) => {
                      if (event.currentTarget.checked) {
                        change.mutate({ id: module.id, isEnabled: true });
                      } else void switchOff(module.id, module.name);
                    }}
                  />
                </Group>
              </Panel>
            ))}
          </Stack>
        )}
      </QueryState>
      {asking ? (
        <UsesConfirm
          opened
          title={`Switch off ${asking.name}?`}
          uses={asking.uses}
          effect="off"
          confirmLabel="Switch off"
          onConfirm={() => {
            change.mutate({ id: asking.id, isEnabled: false });
            setAsking(undefined);
          }}
          onClose={() => {
            setAsking(undefined);
          }}
        />
      ) : null}
    </Stack>
  );
}
