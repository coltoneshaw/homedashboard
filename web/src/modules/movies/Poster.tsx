import { Center, Stack, UnstyledButton } from '@mantine/core';
import {
  IconAnchor,
  IconBike,
  IconFlame,
  IconMoon,
  IconPaw,
  IconRobot,
  IconRocket,
  IconSailboat,
  IconShield,
  IconToolsKitchen2,
  IconTractor,
  IconTrain,
} from '@tabler/icons-react';
import { Badge, Panel, Text, Title } from '@/shared/ds';
import type { Film } from './moviesFixtures';

const pictures = {
  boat: IconSailboat,
  paw: IconPaw,
  bike: IconBike,
  tractor: IconTractor,
  train: IconTrain,
  robot: IconRobot,
  anchor: IconAnchor,
  flame: IconFlame,
  rocket: IconRocket,
  pancake: IconToolsKitchen2,
  shield: IconShield,
  moon: IconMoon,
} as const;

const variants = {
  sun: 'accent',
  dark: 'contrast',
  quiet: 'lane',
  plain: 'surface',
} as const;

interface PosterProperties {
  film: Film;
  /**
  A short word on the corner: "Waiting", "On its way", "Friday".
  */
  word?: string;
  /**
  Tapping the poster. Without it the poster is only a picture.
  */
  onPress?: () => void;
  /**
  Leaves the title and the corner word off, for where the title is written beside it.
  */
  isPictureOnly?: boolean;
  /**
  The title wraps whole instead of clamping, for where pressing the poster does not show the film.
  */
  isTitleWhole?: boolean;
}

/**
A film as a drawn poster block: a simple drawing, the title and who it is
for, on one of the wall's tones. No studio artwork is ever shown.
*/
export function Poster({
  film,
  word,
  onPress,
  isPictureOnly = false,
  isTitleWhole = false,
}: PosterProperties) {
  const Picture = pictures[film.picture];
  const block = (
    <Panel
      kind={variants[film.tone]}
      radius="md"
      p="sm"
      h="100%"
      mih="calc(var(--mantine-spacing-xl) * 3)"
    >
      <Stack gap="xs" h="100%">
        {isPictureOnly ? null : (
          <Badge tone="plain" style={{ visibility: word ? 'visible' : 'hidden' }}>
            {word ?? 'None'}
          </Badge>
        )}
        <Center flex={1} mih={0}>
          <Picture
            aria-hidden
            style={{ width: 'calc(var(--mantine-spacing-xl) * 2)', height: 'auto', opacity: 0.8 }}
          />
        </Center>
        {isPictureOnly ? null : (
          <Stack gap={0}>
            <Title order={4} {...(isTitleWhole ? {} : { lineClamp: 2, isWholeOnTap: true })}>
              {film.title}
            </Title>
            <Text size="sm" tone="quiet">
              {film.rating}
            </Text>
          </Stack>
        )}
      </Stack>
    </Panel>
  );
  if (!onPress) return block;
  return (
    <UnstyledButton
      h="100%"
      w="100%"
      onClick={onPress}
      {...(isPictureOnly ? { 'aria-label': `Open ${film.title}` } : {})}
    >
      {block}
    </UnstyledButton>
  );
}
