import { Box, Group, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { Button } from '../base/Button';
import { ReadWords } from '../base/Reading';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { useDropsWhenCut } from '../layout/useDropsWhenCut';
import { useFitting } from '../layout/useFitting';
import { Tile } from '../layout/Tile';
import fit from '../layout/fit.module.css';
import { DinnerMarks } from './DinnerMarks';
import { MealPicture } from './MealPicture';
import classes from './DinnerBlock.module.css';

/**
A name longer than this steps down a size.
*/
const LONG_TITLE = 22;

interface DinnerBlockProperties {
  /**
  What reading mode says for the tile ("Dinner tonight is pasta."). Left out, no speaker.
  */
  says?: string;
  /**
  The night it is for, as the tile names it: "Sat". Left out, tonight.
  */
  night?: string;
  /**
  Leave out when nothing is planned.
  */
  title?: string;
  /**
  A picture of the meal, from the recipe. The block works without one.
  */
  photo?: { src: string; alt: string };
  /**
  What comes with it: "Rice", "Guacamole".
  */
  sides?: readonly string[];
  /**
  Short facts: "30 minutes", "Serves 4".
  */
  facts?: readonly string[];
  /**
  Who is cooking: their name and face, first in the marks row.
  */
  cook?: { name: string; color: string };
  /**
  When dinner is served, HH:MM. Leave out when no time is set.
  */
  serveTime?: string;
  /**
  Things to do before dinner. `atTime` is HH:MM: "Start" at 09:00 reads "Start by 9:00 AM".
  */
  prep?: readonly { note: string; atTime?: string; isDone: boolean; isLocked?: boolean }[];
  /**
  What is still to buy: the count on the corner, and "Buy buns" or "Buy 3" in the row.
  */
  toBuy?: { count: number; firstName?: string };
  /**
  Ticks a prep step off, by its place in `prep`.
  */
  onPrepToggle?: (index: number, isDone: boolean) => void;
  onRecipe?: () => void;
  onPlan?: () => void;
}

/**
Tonight's dinner: the single most important block on Today, so it is the
dark one. With a photo it leads with the picture. When nothing is planned
it says so and offers to pick.
*/
export function DinnerBlock({
  title,
  says,
  night,
  photo,
  sides = [],
  facts = [],
  cook,
  serveTime,
  prep,
  toBuy,
  onPrepToggle,
  onRecipe,
  onPlan,
}: DinnerBlockProperties) {
  // When the tile is too short, it gives up whole things, not lines: first the
  // button (the tile opens the recipe too), then the name steps down a size, then
  // the gaps close, and last the buy mark goes (the corner still counts it).
  const isPhone = useMediaQuery('(max-width: 48em)', false, { getInitialValueInEffect: false });
  const { ref: columnReference, level } = useDropsWhenCut<HTMLDivElement>(
    [
      title,
      cook?.name,
      serveTime,
      toBuy?.count,
      toBuy?.firstName,
      onRecipe !== undefined,
      ...(prep ?? []).map(
        (step) =>
          `${step.note}|${step.atTime ?? ''}|${String(step.isDone)}|${String(step.isLocked)}`,
      ),
    ].join('/'),
    4,
  );
  const isButtonShown = level < 1;
  const isNameSmall = level >= 2;
  // Last, the gaps between the parts close up: a few pixels, for a marks row that wraps.
  const gap = level >= 3 ? 'xs' : 'sm';
  const isBuyShown = level < 4;
  // What there is room for beside the name: the sides, then the facts.
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    `${title ?? ''}${sides.join(',')}${facts.join(',')}${String(level)}`,
    false,
  );
  const extras = [
    sides.length > 0 ? (
      <Text key="sides" size="lg">
        with {sides.join(', ')}
      </Text>
    ) : null,
    facts.length > 0 ? (
      <Text key="facts" tone="quiet">
        {facts.join(' · ')}
      </Text>
    ) : null,
  ].filter((extra) => extra !== null);
  return (
    <Tile
      tone="dark"
      isRaised
      label={night ? `Dinner ${night}` : 'Dinner tonight'}
      count={title ? (toBuy?.count ?? 0) : 0}
      countLabel="to buy"
      {...(title && onRecipe && { onPress: onRecipe, pressLabel: `Open the recipe for ${title}` })}
      {...(!title &&
        onPlan && { onPress: onPlan, pressLabel: `Pick a dinner for ${night ?? 'tonight'}` })}
    >
      <Box className={pick(classes, 'frame')}>
        <Group
          gap="lg"
          wrap="nowrap"
          align="stretch"
          flex={1}
          mih={0}
          className={pick(classes, 'row')}
        >
          {title ? (
            <Box className={pick(classes, 'photo')}>
              <MealPicture title={photo?.alt ?? title} {...(photo ? { src: photo.src } : {})} />
            </Box>
          ) : null}
          <Stack gap={gap} flex={1} mih={0} miw={0} ref={columnReference}>
            <Group gap="sm" wrap="nowrap" justify="space-between" align="flex-start">
              <Title
                order={2}
                lineClamp={isPhone ? 3 : 2}
                className={`${pick(classes, 'title')} ${title && (isNameSmall || title.length > LONG_TITLE) ? pick(classes, 'long') : ''}`}
              >
                {title ? (
                  <ReadWords says={says} name={title}>
                    {title}
                  </ReadWords>
                ) : (
                  'Not planned yet'
                )}
              </Title>
            </Group>
            <Stack gap="sm" ref={ref} className={pick(fit, 'room')}>
              {extras.slice(0, shown ?? extras.length)}
            </Stack>
            {title ? (
              <DinnerMarks
                {...(cook ? { cook } : {})}
                {...(serveTime ? { serveTime } : {})}
                {...(prep ? { prep } : {})}
                {...(toBuy && isBuyShown ? { toBuy } : {})}
                {...(onPrepToggle ? { onPrepToggle } : {})}
              />
            ) : null}
            {isButtonShown ? (
              <Group gap="sm" align="center">
                {title && onRecipe ? (
                  <Button kind="family" onClick={onRecipe}>
                    Recipe
                  </Button>
                ) : null}
                {!title && onPlan ? (
                  <Button kind="family" onClick={onPlan}>
                    Pick a dinner
                  </Button>
                ) : null}
              </Group>
            ) : null}
          </Stack>
        </Group>
      </Box>
    </Tile>
  );
}
