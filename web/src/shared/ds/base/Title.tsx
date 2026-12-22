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
}

/**
A heading. `order` is its place in the page's outline, and decides how it
looks; `size="h4"` is for the rare heading that must sit at one level and
look like another. A screen never picks its colour, weight or typeface.
*/
export function Title({ phone, className, ...rest }: TitleProperties) {
  const own = phone ? phoneRoleClass(phone) : undefined;
  return (
    <MantineTitle {...rest} className={[own, className].filter(Boolean).join(' ') || undefined} />
  );
}
