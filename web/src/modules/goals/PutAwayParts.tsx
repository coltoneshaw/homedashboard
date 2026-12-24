import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, Callout, ConfirmDialog, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { GoalContainer, GoalContainerList } from '@/lib/wire';
import { useBringBackContainer } from './api/useBringBackContainer';
import { useGoalContainers } from './api/useGoalContainers';
import { usePutAwayContainer } from './api/usePutAwayContainer';
import { partsOf } from './yearContainers';

function PartRow({ part, children }: { part: GoalContainer; children: React.ReactNode }) {
  return (
    <Group justify="space-between" gap="sm" wrap="nowrap" align="center">
      <Stack gap={0} miw={0}>
        <Text kind="strong" lineClamp={1}>
          {part.name}
        </Text>
        {part.putAwayOn ? (
          <Text tone="quiet" size="sm">
            Put away {shortDay(part.putAwayOn)}
          </Text>
        ) : null}
      </Stack>
      {children}
    </Group>
  );
}

function Live({ list }: { list: GoalContainerList }) {
  const putAway = usePutAwayContainer();
  const [asking, setAsking] = useState<GoalContainer>();
  const parts = partsOf(list);
  if (parts.length === 0) return null;
  return (
    <Stack gap="xs">
      <Title order={3}>Parts of the year</Title>
      {parts.map((part) => (
        <PartRow key={part.id} part={part}>
          <Button
            kind="quiet"
            onClick={() => {
              setAsking(part);
            }}
          >
            Put away
          </Button>
        </PartRow>
      ))}
      <ConfirmDialog
        opened={asking !== undefined}
        title={`Put away ${asking?.name ?? 'this part'}?`}
        confirmLabel="Put away"
        kind="primary"
        onClose={() => {
          setAsking(undefined);
        }}
        onConfirm={() => (asking === undefined ? undefined : putAway.mutateAsync(asking.id))}
      >
        It and everything in it leave the wall. You can bring it back.
      </ConfirmDialog>
    </Stack>
  );
}

function Away({ list }: { list: GoalContainerList }) {
  const bringBack = useBringBackContainer();
  const own = list.containers.filter((container) => container.putAwayOn !== undefined);
  if (own.length === 0) return null;
  return (
    <Stack gap="xs">
      <Title order={3}>Put away</Title>
      {own.map((part) => (
        <PartRow key={part.id} part={part}>
          <Button
            kind="quiet"
            loading={bringBack.isPending && bringBack.variables === part.id}
            disabled={bringBack.isPending}
            onClick={() => {
              bringBack.mutate(part.id);
            }}
          >
            Bring back
          </Button>
        </PartRow>
      ))}
      {bringBack.error ? <Callout kind="error" title={bringBack.error.message} /> : null}
    </Stack>
  );
}

/**
Admin, Our year: the parts of the year a parent can put away, and the ones put away that they can bring back.
*/
export function PutAwayParts() {
  const live = useGoalContainers();
  const away = useGoalContainers('put_away');
  return (
    <Stack gap="lg">
      <QueryState query={live} errorTitle="Could not load the parts of the year">
        {(list) => <Live list={list} />}
      </QueryState>
      <QueryState query={away} errorTitle="Could not load what is put away">
        {(list) => <Away list={list} />}
      </QueryState>
    </Stack>
  );
}
