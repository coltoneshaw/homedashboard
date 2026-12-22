import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { Button } from '../base/Button';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { pick } from '../internal/pick';
import { AheadPill } from './AheadPill';
import classes from './MealCard.module.css';
import { MealPicture } from './MealPicture';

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
  Something to do ahead: "Start by 9 am".
  */
  ahead?: { note: string; isDone: boolean };
  /**
  How many things for it still have to be bought: the count on the tile's corner.
  */
  toBuy?: number;
}

interface MealCardProperties {
  /**
  "Tue 15"
  */
  day: string;
  isToday?: boolean;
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
  onAheadToggle?: (isDone: boolean) => void;
}

/**
One day's dinner on the Meals screen, as a glance: the picture, the name,
how long it takes and who cooks. The count on its corner is what still has
to be bought. Tapping it opens the meal full screen (MealSheet). An empty
day is a dashed tile that offers to pick, with no picture.

Every planned card keeps its picture. It is drawn at the size its box (a
DayCards) gives it: roomy with the picture on top, medium with a square
picture beside the words, compact with a small thumbnail beside them.
*/
export function MealCard({
  day,
  isToday = false,
  meal,
  onOpen,
  onPick,
  onChange,
  onAheadToggle,
}: MealCardProperties) {
  if (!meal) {
    return (
      <Tile tone="empty">
        <Box className={`${pick(classes, 'card')} ${pick(classes, 'empty')}`}>
          <Title order={5} className={pick(classes, 'day')}>
            {day}
          </Title>
          <Text tone="quiet" className={pick(classes, 'words')}>
            Not planned yet
          </Text>
          {onPick ? (
            <Group className={pick(classes, 'meta')}>
              <Button kind="family" size="sm" onClick={onPick}>
                Pick a dinner
              </Button>
            </Group>
          ) : null}
        </Box>
      </Tile>
    );
  }
  const words = (
    <Stack gap={0}>
      <Title order={4} lineClamp={2}>
        {meal.title}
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

      count={meal.toBuy ?? 0}
      countLabel={`to buy for ${meal.title}`}
    >
      <Box className={pick(classes, 'card')}>
        <Title order={5} className={pick(classes, 'day')}>
          {isToday ? `${day} · Tonight` : day}
        </Title>
        <Box className={pick(classes, 'picture')}>
          <MealPicture title={meal.title} {...(meal.photo ? { src: meal.photo } : {})} />
        </Box>
        <Box className={pick(classes, 'words')}>
          {onOpen ? (
            <UnstyledButton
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
        <Group gap="xs" className={pick(classes, 'meta')}>
          {meal.cook ? (
            <PersonAvatar name={meal.cook.name} color={meal.cook.color} size="sm" />
          ) : null}
          {meal.ahead ? (
            <AheadPill
              note={meal.ahead.note}
              isDone={meal.ahead.isDone}
              {...(onAheadToggle ? { onToggle: onAheadToggle } : {})}
            />
          ) : null}
          {onChange ? (
            <Button kind="quiet" size="xs" ml="auto" onClick={onChange}>
              Change
            </Button>
          ) : null}
        </Group>
      </Box>
    </Tile>
  );
}
