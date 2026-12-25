import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { Button, Callout, Dialog, IconButton, Notice, Text, TickRow } from '@/shared/ds';
import { ApiError } from '@/lib/api';
import type { MealRecipeAdded } from '@/lib/wire';
import { ingredientRow } from './ingredientWords';
import { useAddFromRecipe } from './useGroceries';
import { useRecipe } from './useRecipe';

/**
The problem type of the 409 that says the recipe changed under the dialog.
*/
const RECIPE_CHANGED = 'recipe_changed';

/**
The most servings the server scales to is 200; the sheet stops at 99, and so does this.
*/
const MOST_SERVINGS = 99;

interface AddNeededProperties {
  opened: boolean;
  onClose: () => void;
  recipeId: number;
  /**
  The day the dinner is on, so the list says what it is for.
  */
  date: string;
  /**
  How many the sheet behind is showing amounts for.
  */
  shownServings: number | undefined;
}

/**
What the add left on the list: each item it made or grew, with the amount as the
list now has it, so a combined total shows. Any line it added as
written follows.
*/
function Done({ added }: { added: MealRecipeAdded }) {
  return (
    <Stack gap="xs">
      <Text kind="strong">On the list now</Text>
      {added.items.map((item) => (
        <Group key={item.id} justify="space-between" wrap="nowrap">
          <Text>{item.name}</Text>
          <Text tone="quiet">{[item.quantity, item.unit].filter(Boolean).join(' ')}</Text>
        </Group>
      ))}
      {added.unscaled.length > 0 ? (
        <Text tone="quiet">{`Added as written: ${added.unscaled.join(', ')}`}</Text>
      ) : null}
    </Stack>
  );
}

/**
"Add what we need": the recipe's ingredient lines with ticks, all ticked to start,
and "Add to groceries" for the ticked ones. The amounts are for the servings
the dialog shows, which start as the sheet's and a person can change, and the
request sends those servings. A recipe whose servings are not known has no such
control and sends none. With every line ticked it leaves the ids out, so the server takes all. The button
is held while the save runs, because the server adds again for every request.
*/
export function AddNeeded({ opened, onClose, recipeId, date, shownServings }: AddNeededProperties) {
  const add = useAddFromRecipe();
  // Asked for here; left alone, what the sheet behind shows.
  const [asked = shownServings, setAsked] = useState<number>();
  const own = useRecipe(opened ? recipeId : undefined, asked);
  const recipe = own.data?.id === recipeId ? own.data : undefined;
  const [unticked, setUnticked] = useState<ReadonlySet<number>>(new Set());
  const [added, setAdded] = useState<MealRecipeAdded>();
  const lines = (recipe?.ingredients ?? []).map((item) => ({
    ...ingredientRow(item),
    id: item.id,
  }));
  const isLoading = !added && !own.isError && !recipe;
  const ticked = lines.filter((line) => !unticked.has(line.id));
  const close = () => {
    add.reset();
    setUnticked(new Set());
    setAdded(undefined);
    setAsked(undefined);
    onClose();
  };
  // The recipe changed under the dialog: read it again and pick again from the new lines.
  const reload = () => {
    add.reset();
    setUnticked(new Set());
    void own.refetch();
  };
  const send = () => {
    if (ticked.length === 0) return;
    add.mutate(
      {
        recipeId,
        date,
        ...(recipe?.servings !== undefined && { servings: recipe.servings }),
        ...(ticked.length < lines.length && { ingredientIds: ticked.map((line) => line.id) }),
      },
      { onSuccess: setAdded },
    );
  };
  return (
    <Dialog opened={opened} onClose={close} title="Add what we need">
      {added ? (
        <Stack gap="md">
          <Done added={added} />
          <Group>
            <Button onClick={close}>Close</Button>
          </Group>
        </Stack>
      ) : null}
      {!added && own.isError ? <Notice kind="error" title="Could not load the recipe" /> : null}
      {isLoading ? <Notice kind="loading" title="Loading the recipe" /> : null}
      {!added && recipe ? (
        <Stack gap="md">
          {recipe.servings === undefined ? null : (
            <Group gap="sm" wrap="nowrap">
              <IconButton
                kind="soft"
                isTouchSized
                label="Fewer servings"
                icon={IconMinus}
                disabled={recipe.servings <= 1}
                onClick={() => {
                  setAsked(Math.max(1, (recipe.servings ?? 1) - 1));
                }}
              />
              <Text kind="strong">{`Serves ${String(recipe.servings)}`}</Text>
              <IconButton
                kind="soft"
                isTouchSized
                label="More servings"
                icon={IconPlus}
                disabled={recipe.servings >= MOST_SERVINGS}
                onClick={() => {
                  setAsked(Math.min(MOST_SERVINGS, (recipe.servings ?? 1) + 1));
                }}
              />
            </Group>
          )}
          <Stack gap="sm">
            {lines.map((line) => (
              <TickRow
                key={line.id}
                isChoice
                label={[line.quantity, line.unit, line.lead].filter(Boolean).join(' ')}
                isDone={!unticked.has(line.id)}
                onChange={(isOn) => {
                  setUnticked((current) => {
                    const next = new Set(current);
                    if (isOn) next.delete(line.id);
                    else next.add(line.id);
                    return next;
                  });
                }}
              />
            ))}
          </Stack>
          {add.error ? <Callout kind="error" title={add.error.message} /> : null}
          {add.error instanceof ApiError && add.error.problemType === RECIPE_CHANGED ? (
            <Button kind="quiet" onClick={reload}>
              Reload
            </Button>
          ) : null}
          <Group>
            <Button onClick={send} disabled={ticked.length === 0 || add.isPending}>
              Add to groceries
            </Button>
            <Button kind="quiet" onClick={close}>
              Close
            </Button>
          </Group>
        </Stack>
      ) : null}
    </Dialog>
  );
}
