import { Group, ColorSwatch as MantineSwatch, Text } from '@mantine/core';

interface ColorSwatchProperties {
  /**
  A CSS colour.
  */
  color: string;
  /**
  Written beside the swatch; the colour itself when left out.
  */
  label?: string | undefined;
  /**
  Hides the text and keeps only the square, for a row of swatches.
  */
  bare?: boolean;
}

/**
A colour shown as a small square, with what it is: a person's colour in a
table, a theme's four colours in a list.
*/
export function ColorSwatch({ color, label = color, bare = false }: ColorSwatchProperties) {
  const name = label;
  const swatch = <MantineSwatch color={color} size={22} radius="sm" role="img" aria-label={name} />;
  if (bare) return swatch;
  return (
    <Group gap="xs" wrap="nowrap">
      {swatch}
      <Text size="sm">{name}</Text>
    </Group>
  );
}
