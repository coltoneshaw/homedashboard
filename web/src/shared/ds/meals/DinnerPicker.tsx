import { Box, Group, Loader, SimpleGrid, Stack, TextInput, UnstyledButton } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button } from '../base/Button';
import { Callout } from '../base/Callout';
import { ConfirmDialog, Dialog } from '../base/Dialog';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { MealPicture } from './MealPicture';
import classes from './DinnerPicker.module.css';
import press from '../internal/press.module.css';

interface DinnerOption {
  id: number;
  title: string;
  /**
  "45 minutes"
  */
  note?: string;
  /**
  The recipe's picture, as the server sent its address. A drawn tile stands in without one.
  */
  photo?: string;
}

interface DinnerPickerProperties {
  /**
  The day being planned, in words: "Sunday". Leave out to keep the picker closed.
  */
  day?: string;
  /**
  The family's recipes. Left out while they load.
  */
  recipes?: readonly DinnerOption[];
  /**
  Why the recipes could not be read, in a sentence.
  */
  recipesError?: string;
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
  Takes the current dinner off the plan, after asking. Return the request's
  promise so the question waits for it and says why if it is refused.
  */
  onClear?: () => unknown;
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
  recipesError,
  current,
  onPickRecipe,
  onPickTitle,
  onClear,
  error,
  isBusy = false,
  onClose,
}: DinnerPickerProperties) {
  const [title, setTitle] = useState('');
  const [isAsking, setAsking] = useState(false);
  const own = title.trim();
  const pickOwn = () => {
    if (own === '' || isBusy) return;
    onPickTitle(own);
  };
  let recipesNote: ReactNode = null;
  if (recipesError) {
    recipesNote = (
      <Callout kind="error" title="Could not load our dinners">
        {recipesError}
      </Callout>
    );
  } else if (recipes === undefined) {
    recipesNote = <Loader size="sm" aria-label="Loading" />;
  } else if (recipes.length === 0) {
    recipesNote = <Text tone="quiet">No dinners saved yet.</Text>;
  }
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
              <Button
                kind="quiet"
                size="sm"
                className={pick(press, 'tall')}
                disabled={isBusy}
                onClick={() => {
                  setAsking(true);
                }}
              >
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
          {recipesNote}
          <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} spacing="xs">
            {(recipes ?? []).map((recipe) => (
              <UnstyledButton
                key={recipe.id}
                disabled={isBusy}
                onClick={() => {
                  onPickRecipe(recipe.id);
                }}
              >
                <Panel p="sm" h="100%">
                  <Group gap="sm" wrap="nowrap">
                    <Box className={pick(classes, 'thumb')}>
                      <MealPicture title="" {...(recipe.photo ? { src: recipe.photo } : {})} />
                    </Box>
                    <Stack gap={0} miw={0}>
                      <Text kind="strong">{recipe.title}</Text>
                      {recipe.note ? (
                        <Text size="sm" tone="quiet">
                          {recipe.note}
                        </Text>
                      ) : null}
                    </Stack>
                  </Group>
                </Panel>
              </UnstyledButton>
            ))}
          </SimpleGrid>
        </Stack>
      </Stack>
      {current && onClear ? (
        <ConfirmDialog
          opened={isAsking}
          title={`Take ${day ?? 'that day'}'s dinner off the plan?`}
          confirmLabel="Take it off"
          onConfirm={async () => {
            await onClear();
            setAsking(false);
          }}
          onClose={() => {
            setAsking(false);
          }}
        >
          {current} goes off the plan.
        </ConfirmDialog>
      ) : null}
    </Dialog>
  );
}
