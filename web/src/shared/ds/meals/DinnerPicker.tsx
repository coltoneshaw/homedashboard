import { Group, SimpleGrid, Stack, TextInput, UnstyledButton } from '@mantine/core';
import { useState } from 'react';
import { Button } from '../base/Button';
import { Callout } from '../base/Callout';
import { Dialog } from '../base/Dialog';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';

interface DinnerOption {
  id: number;
  title: string;
  /**
  "45 minutes"
  */
  note?: string;
}

interface DinnerPickerProperties {
  /**
  The day being planned, in words: "Sunday". Leave out to keep the picker closed.
  */
  day?: string;
  /**
  The family's recipes.
  */
  recipes: readonly DinnerOption[];
  /**
  What is planned for the day now, when changing a day that already has a dinner.
  */
  current?: string;
  onPickRecipe: (id: number) => void;
  /**
  A dinner with no recipe: "Leftovers", "Pizza night".
  */
  onPickTitle: (title: string) => void;
  /**
  Takes the current dinner off the plan.
  */
  onClear?: () => void;
  /**
  Why the last change did not go through, in a sentence.
  */
  error?: string;
  /**
  A change is on its way: the buttons wait.
  */
  isBusy?: boolean;
  onClose: () => void;
}

/**
Picks a dinner for a day: one of the family's recipes, or a name of its own
("Leftovers"). One tap on a recipe chooses it. For a day that already has a
dinner it also offers to take it off the plan.
*/
export function DinnerPicker({
  day,
  recipes,
  current,
  onPickRecipe,
  onPickTitle,
  onClear,
  error,
  isBusy = false,
  onClose,
}: DinnerPickerProperties) {
  const [title, setTitle] = useState('');
  const own = title.trim();
  const pickOwn = () => {
    if (own === '' || isBusy) return;
    onPickTitle(own);
  };
  return (
    <Dialog
      opened={day !== undefined}
      onClose={onClose}
      title={day ? `Pick a dinner for ${day}` : ''}
      size="80%"
      centered
    >
      <Stack gap="md">
        {error ? (
          <Callout kind="error" title="Could not save">
            {error}
          </Callout>
        ) : null}
        {current && onClear ? (
          <Panel kind="lane" radius="sm" px="sm" py="xs">
            <Group gap="sm" justify="space-between">
              <Text>
                Planned now: <b>{current}</b>
              </Text>
              <Button kind="quiet" size="sm" disabled={isBusy} onClick={onClear}>
                Take it off the plan
              </Button>
            </Group>
          </Panel>
        ) : null}
        <Stack gap="xs">
          <Text kind="label">Something else</Text>
          <Group gap="xs" wrap="nowrap" align="flex-end">
            <TextInput
              flex={1}
              aria-label="Something else"
              placeholder="Leftovers"
              maxLength={120}
              value={title}
              onChange={(event) => {
                setTitle(event.currentTarget.value);
              }}
              onKeyDown={(event) => {
                if (event.key === 'Enter') pickOwn();
              }}
            />
            <Button kind="family" onClick={pickOwn} disabled={own === '' || isBusy}>
              Set
            </Button>
          </Group>
        </Stack>
        <Stack gap="xs">
          <Text kind="label">Our dinners</Text>
          {recipes.length === 0 ? <Text tone="quiet">No dinners saved yet.</Text> : null}
          <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} spacing="xs">
            {recipes.map((recipe) => (
              <UnstyledButton
                key={recipe.id}
                disabled={isBusy}
                onClick={() => {
                  onPickRecipe(recipe.id);
                }}
              >
                <Panel p="sm" h="100%">
                  <Stack gap={0}>
                    <Text kind="strong">{recipe.title}</Text>
                    {recipe.note ? (
                      <Text size="sm" tone="quiet">
                        {recipe.note}
                      </Text>
                    ) : null}
                  </Stack>
                </Panel>
              </UnstyledButton>
            ))}
          </SimpleGrid>
        </Stack>
      </Stack>
    </Dialog>
  );
}
