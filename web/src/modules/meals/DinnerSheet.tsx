import { useState } from 'react';
import { ApiError } from '@/lib/api';
import { OffBoard, useFamily, useNow, useShouldShowParentButtons } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Button, Dialog, MealSheet, Text } from '@/shared/ds';
import { AddNeeded } from './AddNeeded';
import { ingredientRow } from './ingredientWords';
import { dinnerOf, minutesWords, whenWords } from './planDays';
import { PrepWho } from './PrepWho';
import { usePlan, useSetServings } from './usePlan';
import { usePrep } from './usePrep';
import { useRecipe } from './useRecipe';

/**
One day's dinner, full screen. Its subject is the date. It shows what the day
has, and for a day with a recipe the recipe too: what it needs, the steps and
how many it is cooked for. A day with only a name has none of those, and never
another dinner's. A closed sheet is unmounted, so the step it was on and the
servings asked are lost on close: right for a sheet used while cooking.
*/
export function DinnerSheet({ subject, onClose }: SheetProperties) {
  const { today } = useNow();
  const { people } = useFamily();
  // The dinner's own week, so a dinner on a week stepped to opens too.
  const plan = usePlan(subject ?? today);
  const prep = usePrep();
  const canGive = useShouldShowParentButtons();
  const [giving, setGiving] = useState<number>();
  const day = plan.data?.find((candidate) => candidate.date === subject);
  // Asked for; left alone, the recipe's own number.
  const [isAdding, setAdding] = useState(false);
  const [asked, setAsked] = useState<{ date: string | undefined; servings: number }>();
  const own = asked && asked.date === subject ? asked.servings : undefined;
  const recipe = useRecipe(day?.recipeId, own ?? day?.servings);
  const save = useSetServings();
  const [saveError, setSaveError] = useState<string>();
  const dinner = day?.planned ? dinnerOf(day, people) : undefined;
  const minutes = minutesWords(day?.totalMin);
  const full = recipe.data;
  const photo = full?.photoFullUrl ?? full?.photoUrl ?? dinner?.photo;
  const names = new Map(full?.ingredients.map((item) => [item.id, ingredientRow(item).lead]));
  return (
    <>
      <MealSheet
        {...(day && dinner
          ? {
              meal: {
                title: dinner.title,
                when: whenWords(day.date, today),
                ...(photo && { photo }),
                ...(dinner.cook && { cook: dinner.cook }),
                facts: minutes ? [minutes] : [],
                ...(full?.servings !== undefined && {
                  servings: {
                    value: own ?? full.servings,
                    onChange: (servings: number) => {
                      setAsked({ date: subject, servings });
                    },
                    // Only when the number is not the day's already. Anyone steps it to read
                    // the recipe scaled; keeping it is a parent's, and the server says so.
                    ...(own !== undefined &&
                      own !== day.servings && {
                        onSave: () => {
                          setSaveError(undefined);
                          save.mutate(
                            { date: day.date, servings: own },
                            {
                              onError: (failed: Error) => {
                                // A parent's PIN asked for and not given, on a bare wall or a locked
                                // screen, is not a failure to show.
                                if (
                                  failed instanceof ApiError &&
                                  (failed.problemType === 'parent_needed' || failed.status === 423)
                                )
                                  return;
                                setSaveError(failed.message);
                              },
                            },
                          );
                        },
                        isSaving: save.isPending,
                      }),
                  },
                }),
                ...(full?.editUrl && { editUrl: full.editUrl }),
                ...(day.recipeId !== undefined &&
                  recipe.isPending && { recipeState: 'loading' as const }),
                ...(recipe.isError && { recipeState: 'failed' as const }),
                ahead: dinner.prep.map((step) => {
                  const person = people.find((each) => each.id === step.personId);
                  const words = person ? `${person.name} does it` : 'Anyone';
                  return {
                    note: step.note,
                    isDone: step.isDone,
                    ...(step.isLocked && { isLocked: true }),
                    ...(!step.isLocked && {
                      onToggle: () => {
                        prep.toggle(step);
                      },
                    }),
                    ...((person !== undefined || canGive) && {
                      who: {
                        words,
                        ...(canGive && {
                          onChange: () => {
                            setGiving(step.id);
                          },
                        }),
                      },
                    }),
                  };
                }),
                ingredients: full ? full.ingredients.map((item) => ingredientRow(item)) : [],
                ...(full &&
                  full.ingredients.length > 0 && {
                    onAddNeeded: () => {
                      setAdding(true);
                    },
                  }),
                steps: full
                  ? full.steps.map((step) => ({
                      id: String(step.id),
                      text: step.text,
                      uses: step.uses.map((id) => names.get(id) ?? '').filter(Boolean),
                    }))
                  : [],
              },
            }
          : {})}
        onClose={onClose}
      />
      <PrepWho
        step={dinner?.prep.find((step) => step.id === giving)}
        onGive={prep.give}
        onClose={() => {
          setGiving(undefined);
        }}
      />
      {prep.dialogs}
      <OffBoard>
        <Dialog
          opened={saveError !== undefined}
          onClose={() => {
            setSaveError(undefined);
          }}
          title="Not changed"
          centered
        >
          <Text>{saveError ?? ''}</Text>
          <Button
            kind="quiet"
            onClick={() => {
              setSaveError(undefined);
            }}
          >
            Close
          </Button>
        </Dialog>
      </OffBoard>
      {full && day?.recipeId !== undefined ? (
        <AddNeeded
          opened={isAdding}
          onClose={() => {
            setAdding(false);
          }}
          recipeId={day.recipeId}
          date={day.date}
          shownServings={full.servings}
        />
      ) : null}
    </>
  );
}
