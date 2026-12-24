import { Grid, Group, Stack, Stepper } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { IconButton } from '../base/IconButton';
import { TextLink } from '../base/TextLink';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { Notice } from '../layout/Notice';
import { Sheet } from '../layout/Sheet';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { AheadPill } from './AheadPill';
import { MealPicture } from './MealPicture';
import classes from './MealSheet.module.css';

/**
The most servings the control goes to.
*/
const MOST_SERVINGS = 99;

interface Ingredient {
  id: string;
  /**
  What the row leads with: the line as the recipe wrote it, or the name.
  */
  lead: string;
  /**
  "3", "1.5". With it the row shows the amount and its unit in their own columns.
  */
  quantity?: string;
  unit?: string;
  /**
  A quieter line under the lead.
  */
  detail?: string;
}

interface SheetMeal {
  title: string;
  /**
  "Tonight", "Tuesday"
  */
  when: string;
  photo?: string;
  /**
  Who is cooking, shown as their face.
  */
  cook?: { name: string; color: string };
  /**
  "30 minutes", "Start at 5:30"
  */
  facts?: readonly string[];
  /**
  How many it is cooked for, and a way to change it.
  */
  servings?: {
    value: number;
    onChange: (value: number) => void;
    /**
    Given when the number differs from the day's: keeps it for this dinner.
    */
    onSave?: () => void;
    isSaving?: boolean;
  };
  /**
  Things to do ahead of the dinner. `onToggle` ticks one; `who` says who does
  it, with a button to change that for someone who may.
  */
  ahead?: readonly {
    note: string;
    isDone: boolean;
    onToggle?: (isDone: boolean) => void;
    isLocked?: boolean;
    who?: { words: string; onChange?: () => void };
  }[];
  /**
  The recipe is on its way or did not come: the tiles say so, not "nothing".
  */
  recipeState?: 'loading' | 'failed';
  /**
  Where the recipe is edited. Only for someone who may.
  */
  editUrl?: string;
  /**
  Everything the recipe needs.
  */
  ingredients: readonly Ingredient[];
  /**
  Opens the choice of what to put on the grocery list. Leave out when nobody may.
  */
  onAddNeeded?: () => void;
  /**
  The recipe, one step each, with the names of the ingredients a step uses. Empty when there is nothing to cook.
  */
  steps: readonly { id: string; text: string; uses?: readonly string[] }[];
}

interface MealSheetProperties {
  /**
  The meal to show. Leave out to keep the sheet closed.
  */
  meal?: SheetMeal;
  onClose: () => void;
}

/**
One ingredient: what it is, then how much. The number and its unit each have
their own column, so numbers line up down the list and the unit reads as the
smaller word beside it.
*/
function IngredientRow({ item }: { item: Ingredient }) {
  return (
    <Panel kind="surface" radius="sm" px="sm" py="xs">
      <Group gap="sm" wrap="nowrap" align="flex-start">
        <Stack gap={0} flex={1}>
          <Text>{item.lead}</Text>
          {item.detail ? (
            <Text size="sm" tone="quiet">
              {item.detail}
            </Text>
          ) : null}
        </Stack>
        {item.quantity ? (
          <Group gap={0} wrap="nowrap" align="baseline">
            <Text kind="strong" className={pick(classes, 'quantity')}>
              {item.quantity}
            </Text>
            <Text size="sm" tone="quiet" className={pick(classes, 'unit')}>
              {item.unit ?? ''}
            </Text>
          </Group>
        ) : null}
      </Group>
    </Panel>
  );
}

function RecipeState({ state }: { state: 'loading' | 'failed' }) {
  return state === 'loading' ? (
    <Notice kind="loading" title="Loading the recipe" />
  ) : (
    <Notice kind="error" title="Could not load the recipe" />
  );
}

/**
One meal, taking the whole screen. On the left, the picture and the facts.
In the middle, everything it needs. On the right, the recipe one step at a
time, each step naming what it uses.
*/
export function MealSheet({ meal, onClose }: MealSheetProperties) {
  const [step, setStep] = useState(0);
  const steps = meal ? meal.steps : [];
  return (
    <Sheet
      isOpen={meal !== undefined}
      onClose={() => {
        setStep(0);
        onClose();
      }}
      title={meal?.title ?? ''}
      {...(meal ? { aside: meal.when } : {})}
      {...(meal?.cook
        ? { lead: <PersonAvatar name={meal.cook.name} color={meal.cook.color} size="md" /> }
        : {})}
    >
      {meal ? (
        <Stack gap="md" h="100%">
          <Grid
            gap="lg"
            align="stretch"
            flex={1}
            classNames={{ root: pick(classes, 'grid'), inner: pick(classes, 'gridInner') }}
          >
            <Grid.Col span={{ base: 12, lg: 3 }}>
              <Stack gap="md">
                <MealPicture title="" {...(meal.photo ? { src: meal.photo } : {})} />
                <Group gap="xs">
                  {(meal.facts ?? []).map((fact) => (
                    <Badge key={fact} size="lg" tone="plain">
                      {fact}
                    </Badge>
                  ))}
                </Group>
                {(meal.ahead ?? []).length > 0 ? (
                  <Stack gap={0} align="flex-start">
                    {/* Each row is as tall as a finger, so a pill's hit area stays inside its own row. */}
                    {(meal.ahead ?? []).map((entry) => (
                      <Group
                        key={entry.note}
                        gap="xs"
                        align="center"
                        className={pick(press, 'press')}
                      >
                        <AheadPill
                          note={entry.note}
                          isDone={entry.isDone}
                          {...(entry.onToggle && { onToggle: entry.onToggle })}
                          {...(entry.isLocked && { isLocked: true })}
                        />
                        {entry.who ? (
                          entry.who.onChange ? (
                            <Button
                              kind="quiet"
                              size="compact-sm"
                              aria-label={`Who does ${entry.note}`}
                              onClick={entry.who.onChange}
                            >
                              {entry.who.words}
                            </Button>
                          ) : (
                            <Text size="sm" tone="quiet">
                              {entry.who.words}
                            </Text>
                          )
                        ) : null}
                      </Group>
                    ))}
                  </Stack>
                ) : null}
                {meal.servings ? (
                  <Group gap="sm" wrap="nowrap">
                    <IconButton
                      kind="soft"
                      label="Fewer servings"
                      icon={IconMinus}
                      disabled={meal.servings.value <= 1}
                      onClick={() => {
                        meal.servings?.onChange(meal.servings.value - 1);
                      }}
                    />
                    <Text kind="strong">{`Serves ${String(meal.servings.value)}`}</Text>
                    <IconButton
                      kind="soft"
                      label="More servings"
                      icon={IconPlus}
                      disabled={meal.servings.value >= MOST_SERVINGS}
                      onClick={() => {
                        meal.servings?.onChange(meal.servings.value + 1);
                      }}
                    />
                    {meal.servings.onSave ? (
                      <Button
                        kind="quiet"
                        size="compact-sm"
                        disabled={meal.servings.isSaving === true}
                        onClick={meal.servings.onSave}
                      >
                        Save for this dinner
                      </Button>
                    ) : null}
                  </Group>
                ) : null}
                {meal.editUrl ? (
                  <TextLink href={meal.editUrl} target="_blank" rel="noreferrer">
                    Edit in Mealie
                  </TextLink>
                ) : null}
              </Stack>
            </Grid.Col>

            <Grid.Col span={{ base: 12, lg: 4 }}>
              <Tile label="What it needs">
                {meal.recipeState ? <RecipeState state={meal.recipeState} /> : null}
                {!meal.recipeState && meal.ingredients.length === 0 ? (
                  <Notice kind="empty" title="Nothing needed" />
                ) : null}
                {!meal.recipeState && meal.ingredients.length > 0 ? (
                  <Stack gap="xs">
                    {meal.ingredients.map((item) => (
                      <IngredientRow key={item.id} item={item} />
                    ))}
                    {meal.onAddNeeded ? (
                      <Button kind="family" onClick={meal.onAddNeeded}>
                        Add what we need
                      </Button>
                    ) : null}
                  </Stack>
                ) : null}
              </Tile>
            </Grid.Col>

            <Grid.Col span={{ base: 12, lg: 5 }}>
              <Tile
                label="How to make it"
                {...(steps.length > 0
                  ? { hint: `Step ${Math.min(step + 1, steps.length)} of ${steps.length}` }
                  : {})}
                isRaised
              >
                {meal.recipeState ? <RecipeState state={meal.recipeState} /> : null}
                {!meal.recipeState && steps.length === 0 ? (
                  <Notice kind="empty" title="Nothing to cook" detail="No recipe for this one." />
                ) : null}
                {!meal.recipeState && steps.length > 0 ? (
                  <>
                    <Stepper active={step} onStepClick={setStep} orientation="vertical" size="lg">
                      {steps.map((entry, index) => (
                        <Stepper.Step
                          key={entry.id}
                          label={<Text size="lg">{entry.text}</Text>}
                          {...(entry.uses && entry.uses.length > 0
                            ? { description: `Uses ${entry.uses.join(', ').toLowerCase()}` }
                            : {})}
                          aria-label={`Step ${index + 1}`}
                        />
                      ))}
                    </Stepper>
                    <Group mt="auto" gap="sm">
                      <Button
                        kind="quiet"
                        size="lg"
                        disabled={step === 0}
                        onClick={() => {
                          setStep((current) => Math.max(current - 1, 0));
                        }}
                      >
                        Back a step
                      </Button>
                      <Button
                        kind="family"
                        size="lg"
                        disabled={step >= steps.length}
                        onClick={() => {
                          setStep((current) => Math.min(current + 1, steps.length));
                        }}
                      >
                        {step >= steps.length - 1 ? 'Dinner is ready' : 'Done, next step'}
                      </Button>
                    </Group>
                  </>
                ) : null}
              </Tile>
            </Grid.Col>
          </Grid>
        </Stack>
      ) : null}
    </Sheet>
  );
}
