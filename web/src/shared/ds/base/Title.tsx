import { Title as MantineTitle } from '@mantine/core';
import type { TitleProps as MantineTitleProperties } from '@mantine/core';

type TitleProperties = Omit<MantineTitleProperties, 'c' | 'color' | 'fw' | 'ff' | 'variant'>;

/**
A heading. `order` is its place in the page's outline, and decides how it
looks; `size="h4"` is for the rare heading that must sit at one level and
look like another. A screen never picks its colour, weight or typeface.
*/
export function Title(properties: TitleProperties) {
  return <MantineTitle {...properties} />;
}
