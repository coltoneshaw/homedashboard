import { Title as MantineTitle } from '@mantine/core';
import type { TitleProps as MantineTitleProperties } from '@mantine/core';
import { phoneRoleClass } from '../theme/phoneRole';
import type { PhoneRole } from '../theme/phoneRole';
import { pick } from '../internal/pick';
import classes from './Title.module.css';

interface TitleProperties extends Omit<
  MantineTitleProperties,
  'c' | 'color' | 'fw' | 'ff' | 'variant'
> {
  /**
  What the heading is on a phone: its size below the phone breakpoint comes from this role.
  */
  phone?: Exclude<PhoneRole, 'body'>;
  /**
  The words are clamped (`lineClamp`) and the whole of them is one press away:
  the button or link around them opens the thing, where they are whole. Marked
  `data-whole-on-tap`, so the layout report does not count the clamp as cut.
  Without `lineClamp` it does nothing. Only inside something pressable; the
  layout report counts it as cut anywhere else.
  */
  isWholeOnTap?: boolean;
  /**
  False for a big number or a word that is drawn at a heading's size and is
  not one: a span with the same look at `order`, left out of the page's
  outline. A heading is anything a reader would jump to; a figure on a tile
  is not.
  */
  isHeading?: boolean;
}

/**
A heading. `order` is its place in the page's outline, and decides how it
looks; `size="h4"` is for the rare heading that must sit at one level and
look like another. `isHeading={false}` keeps the look and leaves it out of the
outline, for a number drawn big. A screen never picks its color, weight or typeface.
*/
export function Title({
  phone,
  className,
  isWholeOnTap = false,
  isHeading = true,
  ...rest
}: TitleProperties) {
  const own = phone ? phoneRoleClass(phone) : undefined;
  return (
    <MantineTitle
      {...rest}
      {...(isHeading ? {} : { component: 'span' })}
      {...(isWholeOnTap && rest.lineClamp !== undefined ? { 'data-whole-on-tap': true } : {})}
      className={
        [own, rest.lineClamp === undefined ? undefined : pick(classes, 'clamped'), className]
          .filter(Boolean)
          .join(' ') || undefined
      }
    />
  );
}
