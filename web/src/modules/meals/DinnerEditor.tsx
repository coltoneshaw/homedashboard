import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { personChoices, useAdminPeople } from '@/shared/admin';
import { Button, Dialog, Form, Notice, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { MealRecipe, SetMealRecipeOurs } from '@/lib/wire';
import { useRecipe, useSetOurs } from './useRecipe';

/**
The most get-ahead steps a dinner keeps.
*/
const MOST_STEPS = 10;

const slots = Array.from({ length: MOST_STEPS }, (_unused, index) => index);

const dayChoices = Array.from({ length: 15 }, (_unused, days) => {
  const words = days === 1 ? '1 day before' : `${days} days before`;
  return { value: String(days), label: days === 0 ? 'The same day' : words };
});

interface Step {
  text: string;
  days: string;
  time: string;
}

/**
The draft is plain words, as the Form wants it: the cook, how many steps, and
each step's text, days and time under its own key.
*/
type Draft = Record<string, string>;

function draftOf(cook: number | undefined, steps: readonly Step[]): Draft {
  const draft: Draft = {
    cook: cook === undefined ? '' : String(cook),
    count: String(steps.length),
  };
  for (const [index, step] of steps.entries()) {
    draft[`text${index}`] = step.text;
    draft[`days${index}`] = step.days;
    draft[`time${index}`] = step.time;
  }
  return draft;
}

function stepsOf(draft: Draft): Step[] {
  return slots.slice(0, Number(draft['count'])).map((index) => ({
    text: draft[`text${index}`] ?? '',
    days: draft[`days${index}`] ?? '0',
    time: draft[`time${index}`] ?? '',
  }));
}

function startingDraft(recipe: MealRecipe): Draft {
  return draftOf(
    recipe.cookPersonId,
    recipe.prep.map((step) => ({
      text: step.text,
      days: String(step.daysBefore),
      time: step.atTime ?? '',
    })),
  );
}

/**
What is sent: the cook and every step. The server replaces both, so a save of the
steps alone would clear the cook.
*/
function oursOf(draft: Draft): SetMealRecipeOurs {
  return {
    ...(draft['cook'] && { cookPersonId: Number(draft['cook']) }),
    prep: stepsOf(draft).map((step) => ({
      text: step.text.trim(),
      daysBefore: Number(step.days),
      ...(step.time && { atTime: step.time }),
    })),
  };
}

function OursForm({ recipe, onClose }: { recipe: MealRecipe; onClose: () => void }) {
  const people = useAdminPeople();
  const save = useSetOurs();
  const [draft, setDraft] = useState(() => startingDraft(recipe));
  const steps = stepsOf(draft);
  const fields: FormField<Draft>[] = [
    { kind: 'select', key: 'cook', label: 'Cook', options: personChoices(people, 'Anyone') },
    ...slots.flatMap((index): FormField<Draft>[] => {
      const isShown = (values: Draft) => Number(values['count']) > index;
      return [
        {
          kind: 'text',
          key: `text${index}`,
          label: `Step ${index + 1}`,
          isRequired: true,
          maxLength: 200,
          isShown,
        },
        {
          kind: 'select',
          key: `days${index}`,
          label: 'Days before',
          options: dayChoices,
          isShown,
        },
        { kind: 'time', key: `time${index}`, label: 'Time of day', isShown },
      ];
    }),
  ];
  const removeStep = (index: number) => {
    setDraft(
      draftOf(
        draft['cook'] ? Number(draft['cook']) : undefined,
        steps.filter((_unused, position) => position !== index),
      ),
    );
  };
  return (
    <Form
      fields={fields}
      value={draft}
      onChange={setDraft}
      submitLabel="Save"
      onCancel={onClose}
      error={save.error?.message}
      isBusy={save.isPending}
      onSubmit={(done) => {
        save.mutate({ id: recipe.id, ours: oursOf(done) }, { onSuccess: onClose });
      }}
    >
      <Stack gap="xs">
        <Group gap="xs">
          <Button
            kind="quiet"
            disabled={steps.length >= MOST_STEPS}
            onClick={() => {
              setDraft(
                draftOf(draft['cook'] ? Number(draft['cook']) : undefined, [
                  ...steps,
                  { text: '', days: '0', time: '' },
                ]),
              );
            }}
          >
            Add a step
          </Button>
          {steps.map((_step, index) => (
            <Button
              key={index}
              kind="quiet"
              onClick={() => {
                removeStep(index);
              }}
            >
              {`Remove step ${index + 1}`}
            </Button>
          ))}
        </Group>
        {steps.length >= MOST_STEPS ? (
          <Text tone="quiet">{`${MOST_STEPS} steps at most.`}</Text>
        ) : null}
      </Stack>
    </Form>
  );
}

/**
Edit one dinner's cook and get-ahead steps, in a dialog. Leave `recipeId` out to keep it closed.
*/
export function DinnerEditor({
  recipeId,
  title,
  onClose,
}: {
  recipeId: number | undefined;
  title: string;
  onClose: () => void;
}) {
  const recipe = useRecipe(recipeId, undefined);
  // Only the recipe asked for: never another dinner's.
  const shown = recipe.data?.id === recipeId ? recipe.data : undefined;
  return (
    <Dialog opened={recipeId !== undefined} onClose={onClose} title={`Edit ${title}`}>
      {recipe.isError ? <Notice kind="error" title="Could not load the dinner" /> : null}
      {recipeId !== undefined && recipe.isPending ? (
        <Notice kind="loading" title="Loading the dinner" />
      ) : null}
      {shown ? <OursForm key={shown.id} recipe={shown} onClose={onClose} /> : null}
    </Dialog>
  );
}
