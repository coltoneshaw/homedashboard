import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { IconPencil, IconPlus } from '@tabler/icons-react';
import {
  Badge,
  Button,
  ConfirmDialog,
  DataTable,
  Dialog,
  FailCallout,
  Form,
  Icon,
  IconButton,
  Text,
  Title,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { GoalContainer, GoalContainerList } from '@/lib/wire';
import { useBringBackContainer } from './api/useBringBackContainer';
import { useChangeGoalContainer, wholeContainer } from './api/useChangeGoalContainer';
import { useGoalContainers } from './api/useGoalContainers';
import { useMakeGoalContainer } from './api/useMakeGoalContainer';
import { usePutAwayContainer } from './api/usePutAwayContainer';
import { treeOrder } from './yearContainers';

const TOP = 'top';

function goalCount(part: GoalContainer): number {
  const counts = part.rollup.counts;
  return counts.onTrack + counts.push + counts.behind + counts.over + counts.none;
}

function goesWith(part: GoalContainer): string {
  const count = goalCount(part);
  if (count === 0) return 'No goals are in it.';
  return count === 1 ? '1 goal goes with it.' : `${String(count)} goals go with it.`;
}

function PartName({ part, isYear = false }: { part: GoalContainer; isYear?: boolean }) {
  return (
    <Group
      gap="sm"
      wrap="nowrap"
      pl={`calc(${String(Math.max(part.depth - 1, 0))} * var(--mantine-spacing-xl))`}
    >
      <Text kind="strong" lineClamp={1}>
        {part.name}
      </Text>
      {isYear ? <Badge tone="plain">The year</Badge> : null}
    </Group>
  );
}

interface NewPart {
  id: string;
  name: string;
  inside: string;
}

export function AddPart({ list }: { list: GoalContainerList }) {
  const making = useMakeGoalContainer();
  const [draft, setDraft] = useState<NewPart>();
  const fields: readonly FormField<NewPart>[] = [
    { kind: 'text', key: 'name', label: 'Name', isRequired: true },
    {
      kind: 'select',
      key: 'inside',
      label: 'Inside',
      options: [
        { value: TOP, label: 'Nothing, on its own' },
        ...treeOrder(list.containers).map((container) => ({
          value: String(container.id),
          label: container.path.map((step) => step.name).join(' / '),
        })),
      ],
    },
  ];
  return (
    <>
      <Button
        leftSection={<Icon of={IconPlus} size="sm" />}
        onClick={() => {
          making.reset();
          setDraft({ id: '', name: '', inside: TOP });
        }}
      >
        Add a part
      </Button>
      <Dialog
        opened={draft !== undefined}
        title="Add a part"
        onClose={() => {
          setDraft(undefined);
        }}
      >
        {draft === undefined ? null : (
          <Form
            fields={fields}
            value={draft}
            onChange={setDraft}
            submitLabel="Add"
            isBusy={making.isPending}
            error={making.error?.message}
            onSubmit={(done) => {
              void making
                .mutateAsync({
                  name: done.name,
                  ...(done.inside !== TOP && { parentId: Number(done.inside) }),
                })
                .then(() => {
                  setDraft(undefined);
                })
                .catch(() => undefined);
            }}
          />
        )}
      </Dialog>
    </>
  );
}

interface Renamed {
  name: string;
}

const renameFields: readonly FormField<Renamed>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
];

function RenamePart({ part, onClose }: { part: GoalContainer | undefined; onClose: () => void }) {
  const change = useChangeGoalContainer();
  const [draft, setDraft] = useState<Renamed>({ name: part?.name ?? '' });
  return (
    <Dialog opened={part !== undefined} title={`Rename ${part?.name ?? ''}`} onClose={onClose}>
      {part === undefined ? null : (
        <Form
          fields={renameFields}
          value={draft}
          onChange={setDraft}
          submitLabel="Save"
          isBusy={change.isPending}
          error={change.error?.message}
          onSubmit={(done) => {
            void change
              .mutateAsync({ id: part.id, change: wholeContainer(part, { name: done.name }) })
              .then(onClose)
              .catch(() => undefined);
          }}
        />
      )}
    </Dialog>
  );
}

function Live({ list }: { list: GoalContainerList }) {
  const putAway = usePutAwayContainer();
  const [asking, setAsking] = useState<GoalContainer>();
  const [renaming, setRenaming] = useState<GoalContainer>();
  const yearId = list.containers.find((container) => container.parentId === undefined)?.id;
  return (
    <Stack gap="xs">
      <Title order={3}>On the wall</Title>
      <DataTable<GoalContainer>
        rows={treeOrder(list.containers)}
        rowKey={(part) => part.id}
        minWidth={320}
        columns={[
          {
            header: 'Part',
            isRowHeader: true,
            cell: (part) => <PartName part={part} isYear={part.id === yearId} />,
          },
          { header: 'Goals', cell: (part) => String(goalCount(part)) },
        ]}
        actions={(part) =>
          part.id === yearId ? null : (
            <>
              <IconButton
                kind="soft"
                label={`Rename ${part.name}`}
                icon={IconPencil}
                onClick={() => {
                  setRenaming(part);
                }}
              />
              <Button
                kind="quiet"
                onClick={() => {
                  setAsking(part);
                }}
              >
                Take off
              </Button>
            </>
          )
        }
      />
      <RenamePart
        key={renaming?.id ?? 'none'}
        part={renaming}
        onClose={() => {
          setRenaming(undefined);
        }}
      />
      <ConfirmDialog
        opened={asking !== undefined}
        title={`Take ${asking?.name ?? 'this'} off the wall?`}
        confirmLabel="Take off"
        kind="primary"
        onClose={() => {
          setAsking(undefined);
        }}
        onConfirm={() => (asking === undefined ? undefined : putAway.mutateAsync(asking.id))}
      >
        {asking === undefined ? '' : goesWith(asking)}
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
      <Title order={3}>Off the wall</Title>
      <DataTable<GoalContainer>
        rows={own}
        rowKey={(part) => part.id}
        minWidth={320}
        columns={[
          {
            header: 'Part',
            isRowHeader: true,
            cell: (part) => <PartName part={{ ...part, depth: 1 }} />,
          },
          {
            header: 'Taken off',
            cell: (part) => (part.putAwayOn === undefined ? '' : shortDay(part.putAwayOn)),
          },
        ]}
        actions={(part) => (
          <Button
            kind="quiet"
            loading={bringBack.isPending && bringBack.variables === part.id}
            disabled={bringBack.isPending}
            onClick={() => {
              bringBack.mutate(part.id);
            }}
          >
            Put back
          </Button>
        )}
      />
      <FailCallout error={bringBack.error} />
    </Stack>
  );
}

/**
Admin, Our year: what is on the wall under Goals as one tree a parent adds to and takes from,
and what was taken off, which they can put back.
*/
export function PutAwayParts() {
  const live = useGoalContainers();
  const away = useGoalContainers('put_away');
  return (
    <Stack gap="xl">
      <QueryState query={live} errorTitle="Could not load what is on the wall">
        {(list) => <Live list={list} />}
      </QueryState>
      <QueryState query={away} errorTitle="Could not load what was taken off">
        {(list) => <Away list={list} />}
      </QueryState>
    </Stack>
  );
}
