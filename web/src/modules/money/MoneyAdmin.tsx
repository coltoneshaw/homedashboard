import { Group, Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import { useState } from 'react';
import { countOf } from '@/lib/words';
import type { MoneyCategoryKind } from '@/lib/wire';
import {
  Badge,
  Button,
  DataTable,
  Dialog,
  Form,
  IconButton,
  Panel,
  Text,
  Title,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useMoneyKinds, useSetMoneyKind } from './useMoneyKinds';

const words = { spending: 'Spending', building: 'Building up' } as const;

interface Draft {
  id: string;
  name: string;
  byTarget: MoneyCategoryKind['byTarget'];
  chosen: MoneyCategoryKind['chosen'];
}

/**
Categories that look like a sinking fund: nothing spent for months, yet
money set aside. One tap says it builds up, or keeps it as spending money.
*/
function Suggestions({ categories }: { categories: readonly MoneyCategoryKind[] }) {
  const save = useSetMoneyKind();
  const quiet = categories.filter((category) => category.quiet);
  if (quiet.length === 0) return null;
  return (
    <Stack gap="xs">
      <Title order={3}>Looks like a sinking fund</Title>
      {quiet.map((category) => (
        <Panel key={category.id} kind="fill" p="md">
          <Group justify="space-between" wrap="wrap" gap="sm">
            <Stack gap={0}>
              <Text kind="strong">{category.name}</Text>
              <Text tone="quiet">{`Nothing spent for ${countOf(category.quietMonths, 'month')}`}</Text>
            </Stack>
            <Group gap="sm">
              <Button
                disabled={save.isPending}
                onClick={() => {
                  save.mutate({ id: category.id, kind: 'building' });
                }}
              >
                Building up
              </Button>
              <Button
                kind="quiet"
                disabled={save.isPending}
                onClick={() => {
                  save.mutate({ id: category.id, kind: 'spending' });
                }}
              >
                Spending
              </Button>
            </Group>
          </Group>
        </Panel>
      ))}
      {save.error ? <Text tone="attention">{save.error.message}</Text> : null}
    </Stack>
  );
}

/**
Admin, Money: each category as spending money or money that builds up. A
category that builds up (a sinking fund like the escrow, savings) is a pot
on the screens and is left out of what is left to spend. Its target in the
budget app says which for most; a parent says it for the rest.
*/
export function MoneyAdmin() {
  const kinds = useMoneyKinds();
  const save = useSetMoneyKind();
  const [draft, setDraft] = useState<Draft>();
  const fields: readonly FormField<Draft>[] = [
    {
      kind: 'select',
      key: 'chosen',
      label: 'This category is',
      options: [
        {
          value: 'target',
          label: `Automatic: ${draft ? words[draft.byTarget] : ''}`,
        },
        { value: 'spending', label: words.spending },
        { value: 'building', label: words.building },
      ],
    },
  ];
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Money</Title>
        <Text tone="quiet">Say for each category of this month what kind of money it is.</Text>
      </Stack>
      <Panel kind="fill" p="md">
        <Stack gap="xs">
          <Text>
            <Text kind="strong" span>
              Spending
            </Text>{' '}
            is money for this month. It counts in what is left to spend.
          </Text>
          <Text>
            <Text kind="strong" span>
              Building up
            </Text>{' '}
            is a pot that grows from month to month, like the escrow, Christmas or savings. It shows
            as a pot and is left out of what is left to spend.
          </Text>
          <Text tone="quiet">
            Until a parent chooses, a target in the budget app that falls due less often than every
            month builds up, and everything else is spending.
          </Text>
        </Stack>
      </Panel>
      <QueryState query={kinds} errorTitle="Could not load the budget's categories">
        {(list) => (
          <Stack gap="md">
            <Suggestions categories={list.categories} />
            <DataTable<MoneyCategoryKind>
              rows={list.categories}
              rowKey={(category) => category.id}
              minWidth={640}
              empty="No categories yet. Connect the budget under Integrations."
              columns={[
                {
                  header: 'Category',
                  cell: (category) => category.name,
                  isRowHeader: true,
                },
                { header: 'Group', cell: (category) => category.group },
                {
                  header: 'Is',
                  cell: (category) => (
                    <Badge tone={category.is === 'building' ? 'strong' : 'plain'}>
                      {words[category.is]}
                    </Badge>
                  ),
                },
                {
                  header: 'Chosen by',
                  cell: (category) =>
                    category.chosen === 'target' ? `Automatic: ${category.target}` : 'A parent',
                },
              ]}
              actions={(category) => (
                <IconButton
                  kind="soft"
                  label={`Edit ${category.name}`}
                  onClick={() => {
                    save.reset();
                    setDraft({
                      id: category.id,
                      name: category.name,
                      byTarget: category.byTarget,
                      chosen: category.chosen,
                    });
                  }}
                  icon={IconPencil}
                />
              )}
            />
          </Stack>
        )}
      </QueryState>
      <Dialog
        opened={draft !== undefined}
        onClose={() => {
          save.reset();
          setDraft(undefined);
        }}
        title={`Edit ${draft?.name ?? ''}`}
      >
        {draft ? (
          <Stack gap="md">
            <Text tone="quiet">
              Spending counts in what is left to spend. Building up is a pot that grows from month
              to month and is left out. Automatic follows the budget app&apos;s target.
            </Text>
            <Form
              fields={fields}
              value={draft}
              onChange={setDraft}
              error={save.error?.message}
              isBusy={save.isPending}
              onSubmit={(done) => {
                if (save.isPending) return;
                save.mutate(
                  { id: done.id, kind: done.chosen },
                  {
                    onSuccess: () => {
                      setDraft(undefined);
                    },
                  },
                );
              }}
            />
          </Stack>
        ) : null}
      </Dialog>
    </Stack>
  );
}
