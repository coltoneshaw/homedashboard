import { useState } from 'react';
import { personChoices, useAdminPeople } from '@/shared/admin';
import { Dialog, Form, Notice } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { MealRecipe, SetMealRecipeOurs } from '@/lib/wire';
import { useRecipe, useSetOurs } from './useRecipe';

/**
The most get-ahead steps a dinner keeps.
*/
const MOST_STEPS = 10;

const dayChoices = Array.from({ length: 15 }, (_unused, days) => {
  const words = days === 1 ? '1 day before' : `${days} days before`;
  return { value: String(days), label: days === 0 ? 'The same day' : words };
});

type Step = Record<'text' | 'days' | 'time', string>;

/**
The draft is plain words, as the Form wants it: the cook and the list of steps.
*/
interface Draft {
  cook: string;
  steps: Step[];
}

const blankStep: Step = { text: '', days: '0', time: '' };

const fields = (people: ReturnType<typeof useAdminPeople>): FormField<Draft>[] => [
  { kind: 'select', key: 'cook', label: 'Cook', options: personChoices(people, 'Anyone') },
  {
    kind: 'group',
    key: 'steps',
    label: 'Get-ahead steps',
    description: 'Shown as to-dos on the days before the dinner',
    rowName: 'step',
    addLabel: 'Add a step',
    max: MOST_STEPS,
    maxNote: 'Ten steps at most',
    blank: blankStep,
    fields: [
      { kind: 'text', key: 'text', label: 'What to do', isRequired: true, maxLength: 200 },
      { kind: 'select', key: 'days', label: 'Days before', options: dayChoices },
      { kind: 'time', key: 'time', label: 'Time of day' },
    ],
  },
];

function startingDraft(recipe: MealRecipe): Draft {
  return {
    cook: recipe.cookPersonId === undefined ? '' : String(recipe.cookPersonId),
    steps: recipe.prep.map((step) => ({
      text: step.text,
      days: String(step.daysBefore),
      time: step.atTime ?? '',
    })),
  };
}

/**
What is sent: the cook and every step. The server replaces both, so a save of the
steps alone would clear the cook.
*/
function oursOf(draft: Draft): SetMealRecipeOurs {
  return {
    ...(draft.cook && { cookPersonId: Number(draft.cook) }),
    prep: draft.steps.map((step) => ({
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
  return (
    <Form
      fields={fields(people)}
      value={draft}
      onChange={setDraft}
      submitLabel="Save"
      onCancel={onClose}
      error={save.error?.message}
      isBusy={save.isPending}
      onSubmit={(done) => {
        save.mutate({ id: recipe.id, ours: oursOf(done) }, { onSuccess: onClose });
      }}
    />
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
    <Dialog opened={recipeId !== undefined} onClose={onClose} title={`Edit ${title}`} size="xl">
      {recipe.isError ? <Notice kind="error" title="Could not load the dinner" /> : null}
      {recipeId !== undefined && recipe.isPending ? (
        <Notice kind="loading" title="Loading the dinner" />
      ) : null}
      {shown ? <OursForm key={shown.id} recipe={shown} onClose={onClose} /> : null}
    </Dialog>
  );
}
