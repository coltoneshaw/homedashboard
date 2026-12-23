import { Title as MantineTitle } from '@mantine/core';
import type { TitleProps as MantineTitleProperties } from '@mantine/core';
import { phoneRoleClass } from '../theme/phoneRole';
import type { PhoneRole } from '../theme/phoneRole';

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
}

/**
A heading. `order` is its place in the page's outline, and decides how it
looks; `size="h4"` is for the rare heading that must sit at one level and
look like another. A screen never picks its color, weight or typeface.
*/
export function Title({ phone, className, isWholeOnTap = false, ...rest }: TitleProperties) {
  const own = phone ? phoneRoleClass(phone) : undefined;
  return (
    <MantineTitle
      {...rest}
      {...(isWholeOnTap && rest.lineClamp !== undefined ? { 'data-whole-on-tap': true } : {})}
      className={[own, className].filter(Boolean).join(' ') || undefined}
    />
  );
}
