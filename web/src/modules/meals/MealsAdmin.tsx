import { Stack } from '@mantine/core';
import { IconMinus, IconPencil, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { countOf } from '@/lib/words';
import { FailCallout, DataTable, IconButton, Text, TextLink, Title } from '@/shared/ds';
import { AdminColumns, PersonCell, useAdminPeople, SectionHeader } from '@/shared/admin';
import { QueryState } from '@/shared/ui/QueryState';
import { minutesWords } from './planDays';
import { DinnerEditor } from './DinnerEditor';
import { useStock, useStockActions } from './useStock';
import { useRecipes } from './usePlan';

const stockColumns = [
  { header: 'What', cell: (item: { name: string }) => item.name },
  { header: 'Where', cell: (item: { place: string }) => item.place },
  { header: 'How many', cell: (item: { count: number }) => item.count },
] as const;

/**
Admin, Meals: the dinners the family makes, read from Mealie, and what is in the house.
*/
export function MealsAdmin() {
  const recipes = useRecipes(true);
  const [editing, setEditing] = useState<{ id: number; title: string }>();
  const people = useAdminPeople();
  const stock = useStock();
  const { use, more, failure } = useStockActions();
  return (
    <Stack gap="md">
      <SectionHeader title="Meals" about="Recipes come from Mealie." />
      <AdminColumns
        aside={
          <Stack gap="xs">
            <Title order={3}>In the house</Title>
            <FailCallout error={failure} />
            <QueryState query={stock} errorTitle="Could not load what is in the house">
              {(items) => (
                <DataTable
                  columns={stockColumns}
                  rows={items}
                  rowKey={(item) => item.id}
                  minWidth={0}
                  empty="Nothing in the house."
                  actions={(item) => (
                    <>
                      <IconButton
                        isTouchSized
                        label={`One less ${item.name}`}
                        onClick={() => {
                          use(String(item.id));
                        }}
                        icon={IconMinus}
                      />
                      <IconButton
                        isTouchSized
                        label={`One more ${item.name}`}
                        onClick={() => {
                          more(String(item.id));
                        }}
                        icon={IconPlus}
                      />
                    </>
                  )}
                />
              )}
            </QueryState>
          </Stack>
        }
      >
        <Title order={3}>Dinners</Title>
        <QueryState query={recipes} errorTitle="Could not load the dinners">
          {(rows) => (
            <DataTable
              columns={[
                { header: 'Dinner', cell: (recipe) => recipe.title },
                {
                  header: 'Cook',
                  cell: (recipe) => (
                    <PersonCell
                      person={people.find((person) => person.id === String(recipe.cookPersonId))}
                      nobody="Anyone"
                    />
                  ),
                },
                {
                  header: 'How long',
                  cell: (recipe) => minutesWords(recipe.prepMin + recipe.cookMin),
                },
                {
                  header: 'Get ahead',
                  cell: (recipe) =>
                    recipe.prepCount === 0 ? 'None' : countOf(recipe.prepCount, 'step'),
                },
                { header: 'Serves', cell: (recipe) => recipe.servings },
              ]}
              rows={rows}
              rowKey={(recipe) => recipe.id}
              minWidth={520}
              empty="No dinners yet."
              actions={(recipe) => (
                <>
                  <IconButton
                    kind="soft"
                    isTouchSized
                    label={`Edit ${recipe.title}`}
                    onClick={() => {
                      setEditing({ id: recipe.id, title: recipe.title });
                    }}
                    icon={IconPencil}
                  />
                  {recipe.editUrl ? (
                    <TextLink href={recipe.editUrl} target="_blank" rel="noreferrer" isStandalone>
                      Edit in Mealie
                    </TextLink>
                  ) : null}
                </>
              )}
            />
          )}
        </QueryState>
      </AdminColumns>

      <DinnerEditor
        recipeId={editing?.id}
        title={editing?.title ?? ''}
        onClose={() => {
          setEditing(undefined);
        }}
      />
    </Stack>
  );
}
