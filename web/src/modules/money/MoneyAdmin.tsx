import { Stack } from '@mantine/core';
import { IconPencil } from '@tabler/icons-react';
import { useState } from 'react';
import type { MoneyCategoryKind } from '@/lib/wire';
import { DataTable, Dialog, Form, IconButton, Text, Title } from '@/shared/ds';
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
        { value: 'target', label: `As its target says: ${draft ? words[draft.byTarget] : ''}` },
        { value: 'spending', label: words.spending },
        { value: 'building', label: words.building },
      ],
    },
  ];
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Money</Title>
        <Text tone="quiet">
          Which categories are this month&apos;s spending money and which build up, like a sinking
          fund for the escrow or Christmas. What builds up shows as a pot and is left out of what is
          left to spend. A target in the budget app that falls due less often than every month
          builds up on its own.
        </Text>
      </Stack>
      <QueryState query={kinds} errorTitle="Could not load the budget's categories">
        {(list) => (
          <DataTable<MoneyCategoryKind>
            rows={list.categories}
            rowKey={(category) => category.id}
            minWidth={640}
            empty="No categories yet. Connect the budget under Integrations."
            columns={[
              { header: 'Category', cell: (category) => category.name, isRowHeader: true },
              { header: 'Group', cell: (category) => category.group },
              { header: 'Is', cell: (category) => words[category.is] },
              {
                header: 'Why',
                cell: (category) =>
                  category.chosen === 'target' ? category.target : 'A parent said so',
              },
            ]}
            actions={(category) => (
              <IconButton
                kind="soft"
                label={`Edit ${category.name}`}
                onClick={() => {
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
        )}
      </QueryState>
      <Dialog
        opened={draft !== undefined}
        onClose={() => {
          setDraft(undefined);
        }}
        title={`Edit ${draft?.name ?? ''}`}
      >
        {draft ? (
          <Form
            fields={fields}
            value={draft}
            onChange={setDraft}
            error={save.error?.message}
            onSubmit={(done) => {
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
        ) : null}
      </Dialog>
    </Stack>
  );
}
