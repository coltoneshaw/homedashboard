import { Checkbox, Group, Stack } from '@mantine/core';
import { useRef, useState } from 'react';
import { Button, Callout, Dialog, Text } from '@/shared/ds';
import type { MealIngredient, MealRecipeAdded } from '@/lib/wire';
import { ingredientRow } from './ingredientWords';
import { useAddFromRecipe } from './useGroceries';

interface AddNeededProperties {
  opened: boolean;
  onClose: () => void;
  recipeId: number;
  /**
  The day the dinner is on, so the list says what it is for.
  */
  date: string;
  ingredients: readonly MealIngredient[];
}

/**
What the server did, in its words: how many list items the add made or grew, and
any line it added as written.
*/
function Done({ added }: { added: MealRecipeAdded }) {
  const count = added.items.length;
  return (
    <Stack gap="xs">
      <Text kind="strong">{`${count} ${count === 1 ? 'item' : 'items'} added`}</Text>
      {added.items.map((item) => (
        <Text key={item.id}>{item.name}</Text>
      ))}
      {added.unscaled.length > 0 ? (
        <Text tone="quiet">{`Added as written: ${added.unscaled.join(', ')}`}</Text>
      ) : null}
    </Stack>
  );
}

/**
"Add what we need": the recipe's ingredient lines with ticks, all ticked to start,
and "Add to groceries" for the ticked ones. With every line ticked it leaves the
ids out, so the server takes all. The button is held while the save runs, because
the server adds again for every request.
*/
export function AddNeeded({ opened, onClose, recipeId, date, ingredients }: AddNeededProperties) {
  const add = useAddFromRecipe();
  const [unticked, setUnticked] = useState<ReadonlySet<number>>(new Set());
  const [added, setAdded] = useState<MealRecipeAdded>();
  // A second tap before the first answer is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);
  const lines = ingredients.map((item) => ({ ...ingredientRow(item), id: item.id }));
  const ticked = lines.filter((line) => !unticked.has(line.id));
  const close = () => {
    add.reset();
    setUnticked(new Set());
    setAdded(undefined);
    onClose();
  };
  const send = () => {
    if (sending.current || ticked.length === 0) return;
    sending.current = true;
    add.mutate(
      {
        recipeId,
        date,
        ...(ticked.length < lines.length && { ingredientIds: ticked.map((line) => line.id) }),
      },
      {
        onSuccess: setAdded,
        onSettled: () => {
          sending.current = false;
        },
      },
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
      ) : (
        <Stack gap="md">
          <Stack gap="xs">
            {lines.map((line) => (
              <Checkbox
                key={line.id}
                label={[line.quantity, line.unit, line.lead].filter(Boolean).join(' ')}
                checked={!unticked.has(line.id)}
                onChange={(event) => {
                  const isOn = event.currentTarget.checked;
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
          <Group>
            <Button onClick={send} disabled={ticked.length === 0 || add.isPending}>
              Add to groceries
            </Button>
            <Button kind="quiet" onClick={close}>
              Close
            </Button>
          </Group>
        </Stack>
      )}
    </Dialog>
  );
}
