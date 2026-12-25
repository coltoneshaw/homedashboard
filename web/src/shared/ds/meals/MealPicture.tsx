import { Image } from '@mantine/core';
import { useState } from 'react';
import { EmptyArt } from '../base/EmptyArt';
import { pick } from '../internal/pick';
import classes from './MealPicture.module.css';

interface MealPictureProperties {
  /**
  The meal's name, read out in place of the picture. Empty where the name is written beside the
  picture: it is then left out for a screen reader, not said twice.
  */
  title: string;
  /**
  The photo or drawing from the recipe. Without one a light shadow drawing of a lifted dome lid stands in.
  */
  src?: string;
}

/**
A meal's picture, always the same shape with the wall's outline, so a row
of meals lines up whether each has a photo, a drawing or nothing yet.
*/
export function MealPicture({ title, src }: MealPictureProperties) {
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
    <EmptyArt
      of="cloche"
      className={pick(classes, 'nothing')}
      {...(title === ''
        ? {}
        : { role: 'img', 'aria-hidden': false, 'aria-label': `${title}, no picture yet` })}
    />
  );
}
