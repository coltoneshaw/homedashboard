import { ColorSwatch, Group } from '@mantine/core';

interface PersonDotsProperties {
  /**
  One colour per person involved. Leave empty for the whole family.
  */
  colors: readonly string[];
}

/**
Who something is for, as small dots: one per person, or one yellow dot for everyone.
*/
export function PersonDots({ colors }: PersonDotsProperties) {
  const dots = colors.length === 0 ? ['var(--mantine-color-sun-filled)'] : colors;
  return (
    <Group gap="xs" wrap="nowrap" aria-hidden>
      {dots.map((color) => (
        <ColorSwatch key={color} color={color} />
      ))}
    </Group>
  );
}
