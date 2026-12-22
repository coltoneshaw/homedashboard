import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { pick } from '../internal/pick';
import { AheadPill } from './AheadPill';
import fit from './fit.module.css';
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
  The card without its picture, for a place too short for pictures: the day,
  the name and the pills.
  */
  isCompact?: boolean;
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
day is a dashed tile that offers to pick.
*/
export function MealCard({
  day,
  isToday = false,
  isCompact = false,
  meal,
  onOpen,
  onPick,
  onChange,
  onAheadToggle,
}: MealCardProperties) {
  if (isCompact) {
    const pills = (
      <>
        {meal?.cook ? (
          <PersonAvatar name={meal.cook.name} color={meal.cook.color} size="sm" />
        ) : null}
        {meal?.ahead ? (
          <AheadPill
            note={meal.ahead.note}
            isDone={meal.ahead.isDone}
            {...(onAheadToggle ? { onToggle: onAheadToggle } : {})}
          />
        ) : null}
        {meal?.toBuy ? <Text size="sm" tone="attention">{`${meal.toBuy} to buy`}</Text> : null}
        {!meal && onPick ? (
          <Button kind="family" size="xs" onClick={onPick}>
            Pick a dinner
          </Button>
        ) : null}
        {meal && onChange ? (
          <Button kind="quiet" size="xs" onClick={onChange}>
            Change
          </Button>
        ) : null}
      </>
    );
    const words = (
      <Group gap="sm" wrap="nowrap" align="baseline" miw={0} className={pick(fit, 'name')}>
        <Title order={5} className={pick(fit, 'day')}>
          {meal && isToday ? 'Tonight' : day}
        </Title>
        {meal ? <Title order={4}>{meal.title}</Title> : <Text tone="quiet">Not planned yet</Text>}
      </Group>
    );
    return (
      <Panel
        kind={meal ? (isToday ? 'accent' : 'surface') : 'dashed'}
        radius="md"
        px="md"
        py="xs"
        className={pick(fit, 'row')}
      >
        <Group gap="sm" justify="space-between" h="100%">
          {meal && onOpen ? (
            <UnstyledButton
              aria-label={`Open ${meal.title}`}
              onClick={onOpen}
              miw={0}
              className={pick(fit, 'name')}
            >
              {words}
            </UnstyledButton>
          ) : (
            words
          )}
          <Group gap="xs" className={pick(fit, 'pills')}>
            {pills}
          </Group>
        </Group>
      </Panel>
    );
  }
  if (!meal) {
    return (
      <Tile tone="empty">
        <Title order={5}>{day}</Title>
        <Text tone="quiet">Not planned yet</Text>
        {onPick ? (
          <Group mt="auto">
            <Button kind="family" size="sm" onClick={onPick}>
              Pick a dinner
            </Button>
          </Group>
        ) : null}
      </Tile>
    );
  }
  const glance = (
    <Stack gap="sm" h="100%">
      <Title order={5}>{isToday ? `${day} · Tonight` : day}</Title>
      <Box className={pick(fit, 'picture')}>
        <MealPicture title={meal.title} {...(meal.photo ? { src: meal.photo } : {})} />
      </Box>
      <Stack gap={0}>
        <Title order={4}>{meal.title}</Title>
        {meal.sides && meal.sides.length > 0 ? (
          <Text size="sm">with {meal.sides.join(', ')}</Text>
        ) : null}
        {meal.note ? (
          <Text size="sm" tone="quiet">
            {meal.note}
          </Text>
        ) : null}
      </Stack>
    </Stack>
  );
  return (
    <Tile
      tone={isToday ? 'sun' : 'plain'}
      count={meal.toBuy ?? 0}
      countLabel={`to buy for ${meal.title}`}
    >
      {onOpen ? (
        <UnstyledButton
          aria-label={`Open ${meal.title}`}
          onClick={onOpen}
          className={pick(fit, 'glance')}
        >
          {glance}
        </UnstyledButton>
      ) : (
        <Box className={pick(fit, 'glance')}>{glance}</Box>
      )}
      <Group gap="xs" mt="auto">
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
    </Tile>
  );
}
