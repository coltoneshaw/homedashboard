import { Box, Group, rem, Stack, UnstyledButton } from '@mantine/core';
import { Button } from '../base/Button';
import { ReadWords } from '../base/Reading';
import { isReadable, useReading } from '../base/readingContext';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { controlPx } from '../theme/tokens';
import { pick } from '../internal/pick';
import { DinnerMarks } from './DinnerMarks';
import { clockWords } from './clockWords';
import classes from './MealCard.module.css';
import { MealPicture } from './MealPicture';

// The last row of a card's foot is as tall as a cook row (a small face) when empty.
const footHeight = rem(controlPx.avatar.sm);

interface PlannedMeal {
  title: string;
  /**
  The photo or drawing from the recipe.
  */
  photo?: string;
  sides?: readonly string[];
  /**
  Who is cooking, shown as their face.
  */
  cook?: { name: string; color: string };
  /**
  The one fact for the glance: "30 minutes", "Nothing to cook".
  */
  note?: string;
  /**
  When dinner is served, HH:MM. Leave out when no time is set.
  */
  serveTime?: string;
  /**
  Things to do before dinner: "Start" at 09:00 reads "Start by 9:00 AM" (`atTime` is HH:MM).
  */
  prep?: readonly { note: string; atTime?: string; isDone: boolean; isLocked?: boolean }[];
  /**
  What is still to buy: the count on the tile's corner, and "Buy buns" or "Buy 3" in the row.
  */
  toBuy?: { count: number; firstName?: string };
}

interface MealCardProperties {
  /**
  "Tue 15"
  */
  day: string;
  isToday?: boolean;
  /**
  A day gone by with no dinner: it says so in words and offers nothing.
  */
  isPast?: boolean;
  /**
  Leave out when nothing is planned for the day.
  */
  meal?: PlannedMeal;
  /**
  Opens the meal full screen. The whole card above the pills is the button.
  */
  onOpen?: () => void;
  onPick?: () => void;
  /**
  Changes the dinner or takes it off the plan. Shows a Change button.
  */
  onChange?: () => void;
  onPrepToggle?: (index: number, isDone: boolean) => void;
  /**
  What reading mode says for the card ("On Tuesday, dinner is pasta."). Left out, no speaker.
  */
  says?: string;
}

/**
One day's dinner on the Meals screen, as a glance: the picture, the name,
how long it takes and who cooks. The count on its corner is what still has
to be bought. Tapping it opens the meal full screen (MealSheet). An empty
day is a plain outlined tile that offers to pick, with no picture.

Every planned card keeps its picture. It is drawn at the size its box (a
DayCards) gives it: roomy with the picture on top, medium with a square
picture beside the words, compact with a small thumbnail beside them.
*/
export function MealCard({
  day,
  isToday = false,
  isPast = false,
  meal,
  onOpen,
  onPick,
  onChange,
  onPrepToggle,
  says,
}: MealCardProperties) {
  const reading = useReading();
  if (!meal) {
    return (
      <Tile tone="plain">
        <Box className={pick(classes, 'card')}>
          <Title order={5} className={pick(classes, 'day')}>
            {day}
          </Title>
          <Box className={pick(classes, 'picture')}>
            <MealPicture title="" />
          </Box>
          <Text tone="quiet" className={pick(classes, 'words')}>
            <ReadWords says={says} name={`${day}: nothing planned`}>
              {isPast ? 'Nothing was planned' : 'Not planned yet'}
            </ReadWords>
          </Text>
          {onPick ? (
            // On the cook line, where Change is on a planned day.
            <Group justify="flex-end" mih={footHeight} className={pick(classes, 'meta')}>
              <Button kind="family" size="xs" onClick={onPick}>
                Pick a dinner
              </Button>
            </Group>
          ) : null}
        </Box>
      </Tile>
    );
  }
  const hasToDo = (meal.prep?.length ?? 0) > 0 || meal.toBuy !== undefined;
  const words = (
    <Stack gap={0}>
      <Title order={4} lineClamp={3} isWholeOnTap>
        <ReadWords says={says} name={`${day}: ${meal.title}`}>
          {meal.title}
        </ReadWords>
      </Title>
      {meal.sides && meal.sides.length > 0 ? (
        <Text size="sm">with {meal.sides.join(', ')}</Text>
      ) : null}
      {meal.note ? (
        <Text size="sm" tone="quiet">
          {meal.note}
        </Text>
      ) : null}
    </Stack>
  );
  return (
    <Tile
      tone={isToday ? 'sun' : 'plain'}

      count={meal.toBuy?.count ?? 0}
      countLabel={`to buy for ${meal.title}`}
    >
      <Box className={pick(classes, 'card')}>
        {/* The day and the time dinner is on the table, so the last line has room for Change. */}
        <Title order={5} className={pick(classes, 'day')}>
          {[isToday ? 'Tonight' : day, meal.serveTime ? clockWords(meal.serveTime) : undefined]
            .filter(Boolean)
            .join(' · ')}
        </Title>
        <Box className={pick(classes, 'picture')}>
          <MealPicture title={meal.title} {...(meal.photo ? { src: meal.photo } : {})} />
        </Box>
        <Box className={pick(classes, 'words')}>
          {onOpen ? (
            <UnstyledButton
              // Read on: the words read, so the open button is a div around them (a button inside
              // a button is not allowed); it is drawn the same.
              {...(isReadable(reading, says) && { component: 'div' })}
              aria-label={`Open ${meal.title}`}
              onClick={onOpen}
              className={pick(classes, 'open')}
            >
              {words}
            </UnstyledButton>
          ) : (
            words
          )}
        </Box>
        {/* Who cooks and when is the last row, kept even when empty, so it and Change sit on one line across the week. */}
        <Stack gap="xs" className={pick(classes, 'meta')} data-rows>
          {/* What is to be done stacks right over Change, so the last note sits on one line across the week. */}
          {hasToDo ? (
            <DinnerMarks
              isStacked
              {...(meal.prep ? { prep: meal.prep } : {})}
              {...(meal.toBuy ? { toBuy: meal.toBuy } : {})}
              {...(onPrepToggle ? { onPrepToggle } : {})}
            />
          ) : null}
          {/* Who cooks, with Change at the end of the same line. */}
          <Group justify="space-between" wrap="nowrap" gap="xs" mih={footHeight}>
            {meal.cook ? <DinnerMarks isOneLine cook={meal.cook} /> : <span />}
            {onChange ? (
              <Button kind="quiet" size="xs" onClick={onChange}>
                Change
              </Button>
            ) : null}
          </Group>
        </Stack>
      </Box>
    </Tile>
  );
}
