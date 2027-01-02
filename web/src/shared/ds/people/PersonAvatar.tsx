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
  The person's color, as stored. Left out, the face is neutral (someone outside the house).
  */
  color?: string;
  size?: 'sm' | 'md' | 'lg' | 'xl' | 'huge';
  /**
  How many things are left for them; shown as a badge when above zero.
  */
  left?: number;
}

/**
A person's face: their initial on their color, or neutral without one.
*/
export function PersonAvatar({ name, color, size = 'md', left }: PersonAvatarProperties) {
  const face = (
    <Avatar
      {...(color !== undefined && { color })}
      size={size === 'huge' ? 'xl' : size}
      {...(size === 'huge' && {
        style: { '--avatar-size': 'calc(var(--avatar-size-xl) * 1.5)', borderRadius: '50%' },
      })}
      alt={name}
    >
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
