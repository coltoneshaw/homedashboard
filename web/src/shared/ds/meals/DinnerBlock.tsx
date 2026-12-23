import { Box, Group, Stack } from '@mantine/core';
import { Button } from '../base/Button';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { useFitting } from '../layout/useFitting';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import fit from '../layout/fit.module.css';
import scale from '../layout/tileType.module.css';
import { MealPicture } from './MealPicture';
import classes from './DinnerBlock.module.css';

interface DinnerBlockProperties {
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
  Short facts: "30 minutes", "Start at 5:30".
  */
  facts?: readonly string[];
  /**
  Who is cooking, shown as their face. A face on something means that person owns it.
  */
  cook?: { name: string; color: string };
  /**
  How many things for it still have to be bought. Shown in coral when above zero.
  */
  toBuy?: number;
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
  photo,
  sides = [],
  facts = [],
  cook,
  toBuy = 0,
  onRecipe,
  onPlan,
}: DinnerBlockProperties) {
  // What there is room for beside the name: the sides, then the facts.
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    `${title ?? ''}${sides.join(',')}${facts.join(',')}`,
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
      label="Dinner tonight"
      count={title ? toBuy : 0}
      countLabel="to buy"
      {...(title && onRecipe && { onPress: onRecipe, pressLabel: `Open the recipe for ${title}` })}
      {...(!title && onPlan && { onPress: onPlan, pressLabel: 'Pick a dinner for tonight' })}
    >
      <Group gap="lg" wrap="nowrap" align="stretch" flex={1} mih={0}>
        {title ? (
          <Box className={pick(classes, 'photo')}>
            <MealPicture
              title={photo?.alt ?? title}
              {...(photo ? { src: photo.src } : {})}
              color="sun"
            />
          </Box>
        ) : null}
        <Stack gap="sm" flex={1} mih={0} miw={0} className={pick(classes, 'words')}>
          <Group gap="sm" wrap="nowrap" justify="space-between" align="flex-start">
            <Title order={2} className={`${pick(scale, 'headline')} ${pick(classes, 'headline')}`}>
              {title ?? 'Not planned yet'}
            </Title>
            {cook ? <PersonAvatar name={cook.name} color={cook.color} size="md" /> : null}
          </Group>
          <Stack gap="sm" ref={ref} className={pick(fit, 'room')}>
            {extras.slice(0, shown ?? extras.length)}
          </Stack>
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
        </Stack>
      </Group>
    </Tile>
  );
}
