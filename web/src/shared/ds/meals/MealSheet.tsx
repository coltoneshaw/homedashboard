import { Checkbox, Grid, Group, Stack, Stepper } from '@mantine/core';
import { IconCheck, IconShoppingCart } from '@tabler/icons-react';
import { useState } from 'react';
import { Icon } from '../base/Icon';
import { Callout } from '../base/Callout';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { Notice } from '../layout/Notice';
import { Sheet } from '../layout/Sheet';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { AheadPill } from './AheadPill';
import { MealPicture } from './MealPicture';
import classes from './MealSheet.module.css';

interface Ingredient {
  id: string;
  name: string;
  /**
  "3", "1½ lb"
  */
  amount?: string;
  /**
  Where it usually comes from.
  */
  store?: string;
  /**
  It is in the house. When false it is on the grocery list.
  */
  isHave: boolean;
}

interface SheetMeal {
  title: string;
  /**
  "Tonight", "Tuesday"
  */
  when: string;
  photo?: string;
  sides?: readonly string[];
  /**
  Who is cooking, shown as their face.
  */
  cook?: { name: string; color: string };
  /**
  "30 minutes", "Start at 5:30", "Serves 4"
  */
  facts?: readonly string[];
  ahead?: { note: string; isDone: boolean };
  /**
  Everything the recipe needs.
  */
  ingredients: readonly Ingredient[];
  /**
  The recipe, one step each, with the ingredients a step uses. Empty when there is nothing to cook.
  */
  steps: readonly { text: string; uses?: readonly string[] }[];
}

interface MealSheetProperties {
  /**
  The meal to show. Leave out to keep the sheet closed.
  */
  meal?: SheetMeal;
  onClose: () => void;
  /**
  Says an ingredient is or is not in the house. Not having it puts it on the grocery list.
  */
  onHave: (id: string, isHave: boolean) => void;
  onAheadToggle?: (isDone: boolean) => void;
  /**
  Sends the recipe to a phone.
  */
  onSend?: () => void;
}

/**
One ingredient: the tick, the name, then how much. The number and its unit
each have their own column, so numbers line up down the list and the unit
reads as the smaller word beside it. "1½ lb" splits at the first space.
*/
function IngredientRow({
  item,
  onHave,
}: {
  item: Ingredient;
  onHave: MealSheetProperties['onHave'];
}) {
  const [quantity = '', ...unit] = (item.amount ?? '').split(' ');
  return (
    <Panel kind={item.isHave ? 'lane' : 'surface'} radius="sm" px="sm" py="xs">
      <Group gap="sm" wrap="nowrap">
        <Checkbox
          size="md"
          flex={1}
          checked={item.isHave}
          onChange={(event) => {
            onHave(item.id, event.currentTarget.checked);
          }}
          label={item.name}
        />
        {!item.isHave && item.store ? (
          <Badge size="sm" tone="plain">
            {item.store}
          </Badge>
        ) : null}
        <Text kind="strong" className={pick(classes, 'quantity')}>
          {quantity}
        </Text>
        <Text size="sm" tone="quiet" className={pick(classes, 'unit')}>
          {unit.join(' ')}
        </Text>
      </Group>
    </Panel>
  );
}

/**
One meal, taking the whole screen. A line across the top says where things
stand: ready to cook, or what is missing. On the left, the picture and the
facts. In the middle, every ingredient with a tick for "we have it": what
is missing sits at the top with its store, and unticking something you
thought you had puts it on the grocery list. On the right, the recipe one
step at a time, each step naming what it uses.
*/
export function MealSheet({ meal, onClose, onHave, onAheadToggle, onSend }: MealSheetProperties) {
  const [step, setStep] = useState(0);
  const missing = meal ? meal.ingredients.filter((item) => !item.isHave) : [];
  const have = meal ? meal.ingredients.filter((item) => item.isHave) : [];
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
          {missing.length > 0 ? (
            <Callout
              kind="attention"
              icon={<Icon of={IconShoppingCart} />}
              title={`${missing.length} to buy before you can cook this`}
            >
              {missing.map((item) => item.name).join(', ')}
            </Callout>
          ) : (
            <Callout
              kind="family"
              icon={<Icon of={IconCheck} />}
              title={meal.ingredients.length > 0 ? 'Ready to cook' : 'Nothing to get ready'}
            >
              {meal.ingredients.length > 0
                ? 'Everything it needs is in the house.'
                : 'There is nothing to buy or cook for this one.'}
            </Callout>
          )}

          <Grid
            gap="lg"
            align="stretch"
            flex={1}
            classNames={{ root: pick(classes, 'grid'), inner: pick(classes, 'gridInner') }}
          >
            <Grid.Col span={{ base: 12, lg: 3 }}>
              <Stack gap="md">
                <MealPicture title={meal.title} {...(meal.photo ? { src: meal.photo } : {})} />
                {meal.sides && meal.sides.length > 0 ? (
                  <Text size="lg">with {meal.sides.join(', ')}</Text>
                ) : null}
                <Group gap="xs">
                  {(meal.facts ?? []).map((fact) => (
                    <Badge key={fact} size="lg" tone="plain">
                      {fact}
                    </Badge>
                  ))}
                  {meal.ahead ? (
                    <AheadPill
                      note={meal.ahead.note}
                      isDone={meal.ahead.isDone}
                      {...(onAheadToggle ? { onToggle: onAheadToggle } : {})}
                    />
                  ) : null}
                </Group>
                {onSend ? (
                  <Group>
                    <Button kind="quiet" onClick={onSend}>
                      Send to my phone
                    </Button>
                  </Group>
                ) : null}
              </Stack>
            </Grid.Col>

            <Grid.Col span={{ base: 12, lg: 4 }}>
              <Tile
                label="What it needs"
                hint="Untick anything we are out of"
                count={missing.length}
                countLabel="to buy"
              >
                {meal.ingredients.length === 0 ? (
                  <Notice kind="empty" title="Nothing needed" />
                ) : null}
                {missing.length > 0 ? (
                  <Stack gap="xs">
                    <Text kind="strong" tone="attention">
                      To buy · on the grocery list
                    </Text>
                    {missing.map((item) => (
                      <IngredientRow key={item.id} item={item} onHave={onHave} />
                    ))}
                  </Stack>
                ) : null}
                {have.length > 0 ? (
                  <Stack gap="xs">
                    <Text kind="strong">In the house</Text>
                    {have.map((item) => (
                      <IngredientRow key={item.id} item={item} onHave={onHave} />
                    ))}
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
                {steps.length === 0 ? (
                  <Notice kind="empty" title="Nothing to cook" detail="No recipe for this one." />
                ) : (
                  <>
                    <Stepper active={step} onStepClick={setStep} orientation="vertical" size="lg">
                      {steps.map((entry, index) => (
                        <Stepper.Step
                          key={entry.text}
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
                )}
              </Tile>
            </Grid.Col>
          </Grid>
        </Stack>
      ) : null}
    </Sheet>
  );
}
