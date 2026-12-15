import { Stack } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { DataTable, IconButton, Text, Title } from '@/shared/ds';
import { CrudAdmin, personChoices, PersonCell, rowActions, useAdminPeople } from '@/shared/admin';
import { useRecipeRows } from './recipesStore';
import type { RecipeRow } from './recipesStore';
import { useStock } from './stockStore';

const blank: RecipeRow = { id: '', title: '', personId: '', time: '', ahead: '' };

const stockColumns = [
  { header: 'What', cell: (item: { name: string }) => item.name },
  { header: 'Where', cell: (item: { place: string }) => item.place },
  { header: 'How many', cell: (item: { count: number }) => item.count },
] as const;

/**
Admin, Meals: the dinners the family makes, and what is in the house.
*/
export function MealsAdmin() {
  const [recipes, setRecipes] = useRecipeRows();
  const people = useAdminPeople();
  const { stock, take, more } = useStock();
  return (
    <CrudAdmin
      title="Meals"
      about="Dinners that can go on the week plan, who usually cooks, and what needs a head start."
      addLabel="Add a dinner"
      rows={recipes}
      blank={blank}
      nameOf={(recipe) => recipe.title}
      columns={[
        { header: 'Dinner', cell: (recipe) => recipe.title },
        {
          header: 'Cook',
          cell: (recipe) => (
            <PersonCell
              person={people.find((person) => person.id === recipe.personId)}
              nobody="Anyone"
            />
          ),
        },
        { header: 'How long', cell: (recipe) => recipe.time },
        { header: 'Get ahead', cell: (recipe) => recipe.ahead },
      ]}
      fields={[
        { kind: 'text', key: 'title', label: 'Dinner', isRequired: true },
        {
          kind: 'select',
          key: 'personId',
          label: 'Cook',
          options: personChoices(people, 'Anyone'),
        },
        { kind: 'text', key: 'time', label: 'How long', description: 'Like "30 minutes"' },
        {
          kind: 'text',
          key: 'ahead',
          label: 'Get ahead',
          description: 'What has to start early, like "Start by 9 am"',
        },
      ]}
      {...rowActions(recipes, setRecipes)}
    >
      <Stack gap="xs" mt="lg">
        <Stack gap={0}>
          <Title order={3}>In the house</Title>
          <Text tone="quiet">The same counts the wall shows. At none, it leaves the list.</Text>
        </Stack>
        <DataTable
          columns={stockColumns}
          rows={stock}
          rowKey={(item) => item.id}
          minWidth={420}
          actions={(item) => (
            <>
              <IconButton
                label={`One less ${item.name}`}
                onClick={() => {
                  take(item.id);
                }}
              >
                <IconMinus size={16} />
              </IconButton>
              <IconButton
                label={`One more ${item.name}`}
                onClick={() => {
                  more(item.id);
                }}
              >
                <IconPlus size={16} />
              </IconButton>
            </>
          )}
        />
      </Stack>
    </CrudAdmin>
  );
}
