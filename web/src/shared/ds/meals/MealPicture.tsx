import { Center, Image } from '@mantine/core';
import { useState } from 'react';
import { IconToolsKitchen2 } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { pick } from '../internal/pick';
import classes from './MealPicture.module.css';

interface MealPictureProperties {
  /**
  The meal's name, read out in place of the picture. Empty where the name is written beside the
  picture: it is then left out for a screen reader, not said twice.
  */
  title: string;
  /**
  The photo or drawing from the recipe. Without one a drawn tile stands in.
  */
  src?: string;
  /**
  The tile color when there is no picture. `quiet` is the page's own lane tone, which reads on a white card and on a yellow one. `onDark` is a light tint of the words' color, for a dark tile.
  */
  color?: 'sun' | 'quiet' | 'onDark' | 'chalk';
}

/**
A meal's picture, always the same shape with the wall's outline, so a row
of meals lines up whether each has a photo, a drawing or nothing yet.
*/
export function MealPicture({ title, src, color = 'chalk' }: MealPictureProperties) {
  // The address that failed, so a new picture gets its own try.
  const [failed, setFailed] = useState<string>();
  if (src && failed !== src) {
    return (
      <Image
        src={src}
        alt={title}
        fit="cover"
        radius="md"
        loading="lazy"
        onError={() => {
          setFailed(src);
        }}
        className={pick(classes, 'picture')}
      />
    );
  }
  return (
    <Center
      {...(title === ''
        ? { 'aria-hidden': true }
        : { role: 'img', 'aria-label': `${title}, no picture yet` })}
      {...(color !== 'quiet' &&
        color !== 'onDark' && { bg: `var(--mantine-color-${color}-light)` })}
      className={`${pick(classes, 'picture')} ${color === 'quiet' || color === 'onDark' ? pick(classes, color) : ''}`}
    >
      <Icon
        of={IconToolsKitchen2}
        tone={color === 'onDark' ? 'inherit' : 'quiet'}
        className={pick(classes, 'icon')}
      />
    </Center>
  );
}
