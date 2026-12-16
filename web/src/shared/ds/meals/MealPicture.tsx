import { Center, Image } from '@mantine/core';
import { IconToolsKitchen2 } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { pick } from '../internal/pick';
import classes from './MealPicture.module.css';

interface MealPictureProperties {
  /**
  The meal's name, read out in place of the picture.
  */
  title: string;
  /**
  The photo or drawing from the recipe. Without one a drawn tile stands in.
  */
  src?: string;
  /**
  The tile colour when there is no picture.
  */
  color?: 'sun' | 'coral' | 'chalk';
}

/**
A meal's picture, always the same shape with the wall's outline, so a row
of meals lines up whether each has a photo, a drawing or nothing yet.
*/
export function MealPicture({ title, src, color = 'chalk' }: MealPictureProperties) {
  if (src) {
    return (
      <Image src={src} alt={title} fit="cover" radius="md" className={pick(classes, 'picture')} />
    );
  }
  return (
    <Center
      role="img"
      aria-label={`${title}, no picture yet`}
      bg={`var(--mantine-color-${color}-light)`}
      className={pick(classes, 'picture')}
    >
      <Icon of={IconToolsKitchen2} className={pick(classes, 'icon')} />
    </Center>
  );
}
