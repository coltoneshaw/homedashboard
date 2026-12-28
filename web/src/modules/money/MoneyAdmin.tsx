import { Group, Stack } from '@mantine/core';
import { countOf } from '@/lib/words';
import type { MoneyCategoryKind } from '@/lib/wire';
import { Button, DataTable, FailCallout, Title } from '@/shared/ds';
import { AdminColumns, SectionHeader } from '@/shared/admin';
import { QueryState } from '@/shared/ui/QueryState';
import { useMoneyKinds, useSetMoneyKind } from './useMoneyKinds';

type Kind = MoneyCategoryKind['is'];

/**
The choice to save: back to automatic when the target already says it.
*/
function choiceFor(category: MoneyCategoryKind, kind: Kind) {
  return category.byTarget === kind ? 'target' : kind;
}

function setBy(category: MoneyCategoryKind) {
  return category.chosen === 'target' ? 'Automatic' : 'A parent';
}

/**
Admin, Money: each category is spending money or a pot. A pot (a sinking
fund like the escrow, savings) is left out of what is left to spend. Its
target in the budget app says which for most; one tap moves a category to
the other list, and moving it back to what its target says makes it
automatic again.
*/
export function MoneyAdmin() {
  const kinds = useMoneyKinds();
  const save = useSetMoneyKind();
  const move = (category: MoneyCategoryKind, kind: Kind) => {
    save.mutate({ id: category.id, kind: choiceFor(category, kind) });
  };
  return (
    <Stack gap="md">
      <SectionHeader title="Money" />
      <QueryState query={kinds} errorTitle="Could not load the budget's categories">
        {(list) => {
          const quiet = list.categories.filter(
            (category) => category.quiet && category.is === 'spending',
          );
          const spending = list.categories.filter(
            (category) => category.is === 'spending' && !quiet.includes(category),
          );
          const pots = list.categories.filter((category) => category.is === 'building');
          return (
            <AdminColumns
              aside={
                <Stack gap="xs">
                  <Title order={3}>{`Pots ${pots.length}`}</Title>
                  <DataTable<MoneyCategoryKind>
                    rows={pots}
                    rowKey={(category) => category.id}
                    minWidth={300}
                    empty="No pots."
                    columns={[
                      { header: 'Category', cell: (category) => category.name, isRowHeader: true },
                      { header: 'Set by', cell: setBy },
                    ]}
                    actions={(category) => (
                      <Button
                        kind="soft"
                        disabled={save.isPending}
                        onClick={() => {
                          move(category, 'spending');
                        }}
                      >
                        To spending
                      </Button>
                    )}
                  />
                </Stack>
              }
            >
              {quiet.length > 0 ? (
                <Stack gap="xs">
                  <Title order={3}>Pot or spending?</Title>
                  <DataTable<MoneyCategoryKind>
                    rows={quiet}
                    rowKey={(category) => category.id}
                    minWidth={300}
                    columns={[
                      { header: 'Category', cell: (category) => category.name, isRowHeader: true },
                      {
                        header: 'Spent',
                        cell: (category) => `Nothing for ${countOf(category.quietMonths, 'month')}`,
                      },
                    ]}
                    actions={(category) => (
                      <Group gap="sm" wrap="nowrap">
                        <Button
                          disabled={save.isPending}
                          onClick={() => {
                            move(category, 'building');
                          }}
                        >
                          Pot
                        </Button>
                        <Button
                          kind="soft"
                          disabled={save.isPending}
                          onClick={() => {
                            save.mutate({ id: category.id, kind: 'spending' });
                          }}
                        >
                          Spending
                        </Button>
                      </Group>
                    )}
                  />
                </Stack>
              ) : null}
              <Stack gap="xs">
                <Title order={3}>{`Spending ${spending.length}`}</Title>
                <DataTable<MoneyCategoryKind>
                  rows={spending}
                  rowKey={(category) => category.id}
                  minWidth={300}
                  empty="No categories yet. Connect the budget under Integrations."
                  columns={[
                    { header: 'Category', cell: (category) => category.name, isRowHeader: true },
                    { header: 'Group', cell: (category) => category.group },
                    { header: 'Set by', cell: setBy },
                  ]}
                  actions={(category) => (
                    <Button
                      kind="soft"
                      disabled={save.isPending}
                      onClick={() => {
                        move(category, 'building');
                      }}
                    >
                      To pots
                    </Button>
                  )}
                />
              </Stack>
              <FailCallout error={save.error} />
            </AdminColumns>
          );
        }}
      </QueryState>
    </Stack>
  );
}
