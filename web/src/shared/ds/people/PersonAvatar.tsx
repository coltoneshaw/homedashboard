import { Avatar, Indicator } from '@mantine/core';

const graphemes = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

/**
The first letter as a reader sees it, so an accented or joined character stays whole.
*/
function initial(name: string): string {
  const [first] = graphemes.segment(name.trim());
  return first?.segment.toUpperCase() ?? '';
}

interface PersonAvatarProperties {
  name: string;
  /**
  The person's colour, as stored.
  */
  color: string;
  size?: 'sm' | 'md' | 'lg' | 'xl';
  /**
  How many things are left for them; shown as a badge when above zero.
  */
  left?: number;
}

/**
A person's face: their initial on their colour.
*/
export function PersonAvatar({ name, color, size = 'md', left }: PersonAvatarProperties) {
  const face = (
    <Avatar color={color} size={size} alt={name}>
      {initial(name)}
    </Avatar>
  );
  if (left === undefined) return face;
  return (
    <Indicator label={left} disabled={left === 0} aria-label={`${name}, ${left} left`}>
      {face}
    </Indicator>
  );
}
