import { Box } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { Icon, PersonAvatar } from '@/shared/ds';
import { css } from './css';
import type { Cook } from './mealsSample';
import { isPhone } from './shape';
import type { Shape } from './shape';

export function Big({ value, shape }: { value: string; shape: Shape }) {
  return (
    <Box className={css('big')} mod={{ phone: isPhone(shape) }}>
      {value}
    </Box>
  );
}

export function Head({
  children,
  shape,
  lines = 1,
}: {
  children: ReactNode;
  shape: Shape;
  lines?: 1 | 2;
}) {
  return (
    <Box className={css('head', lines === 2 ? 'two' : 'cut')} mod={{ phone: isPhone(shape) }}>
      {children}
    </Box>
  );
}

/**
A dinner's picture, or its first letter on a soft block when it has none.
*/
export function Picture({
  src,
  title,
  className,
}: {
  src?: string | undefined;
  title: string;
  className: string;
}) {
  return (
    <Box className={className}>
      {src ? (
        <img src={src} alt={title} className={css('picture')} />
      ) : (
        <Box className={css('noPicture')} aria-label={title}>
          {title.slice(0, 1)}
        </Box>
      )}
    </Box>
  );
}

/**
The cook's face. With `keepsPlace`, a dinner nobody cooks keeps the same
room, so its neighbours' pictures and lines stay level with it.
*/
export function Face({
  cook,
  size = 'sm',
  keepsPlace = false,
}: {
  cook?: Cook | undefined;
  size?: 'sm' | 'md';
  keepsPlace?: boolean;
}) {
  if (cook) return <PersonAvatar name={cook.name} color={cook.color} size={size} />;
  if (!keepsPlace) return null;
  return (
    <Box className={css('noCook')} aria-hidden>
      <PersonAvatar name="-" color="gray" size={size} />
    </Box>
  );
}

export function Tick({ isDone }: { isDone: boolean }) {
  return (
    <Box className={css('tick')} mod={{ done: isDone }}>
      {isDone ? <Icon of={IconCheck} size="xs" /> : null}
    </Box>
  );
}
