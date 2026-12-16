import { Rating } from '@mantine/core';
import { IconStarFilled } from '@tabler/icons-react';
import { pick } from '../internal/pick';
import classes from './StarRow.module.css';

interface StarRowProperties {
  /**
  The colour of each star earned, in the order earned: the colour of whoever did the job.
  */
  earned: readonly string[];
  /**
  How many places the row has; the rest are drawn empty.
  */
  total: number;
}

/**
The family's stars. Each one is the colour of the person who earned it, so
everyone can see their part in the bank.
*/
export function StarRow({ earned, total }: StarRowProperties) {
  const count = Math.min(earned.length, total);
  return (
    <Rating
      readOnly
      value={count}
      count={total}
      aria-label={`${count} of ${total} stars`}
      classNames={{ root: pick(classes, 'root') }}
      // A star is filled with the colour of whoever earned it, which is data and
      // not a state, so these two are drawn by hand.
      // eslint-disable-next-line no-restricted-syntax -- a person's colour, not a tone
      emptySymbol={<IconStarFilled className={pick(classes, 'star')} aria-hidden />}
      fullSymbol={(place) => (
        // eslint-disable-next-line no-restricted-syntax -- a person's colour, not a tone
        <IconStarFilled
          className={pick(classes, 'star')}
          data-earned
          color={earned[place - 1] ?? 'currentColor'}
          aria-hidden
        />
      )}
    />
  );
}
