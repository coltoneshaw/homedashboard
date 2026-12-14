import type { IconName } from '@/shared/wall/iconPaths';

/**
The dock's navigation, in order. A fixed list: every wall area is here from
the start, so no feature ever appends to it.
*/
export interface DockItem {
  key: Extract<
    IconName,
    'today' | 'calendar' | 'chores' | 'meals' | 'goals' | 'house' | 'movies' | 'money'
  >;
  label: string;
  to: string;
}

export const dockItems: DockItem[] = [
  { key: 'today', label: 'Today', to: '/' },
  { key: 'calendar', label: 'Calendar', to: '/calendar' },
  { key: 'chores', label: 'Chores', to: '/chores' },
  { key: 'meals', label: 'Meals', to: '/meals' },
  { key: 'goals', label: 'Goals', to: '/goals' },
  { key: 'house', label: 'House', to: '/house' },
  { key: 'movies', label: 'Movies', to: '/movies' },
  { key: 'money', label: 'Money', to: '/money' },
];

/**
Which dock item a wall address lights up, if any. A personal dashboard lights
none (that person's face is ringed instead), and neither does the Sunday
reset.
*/
export function activeDockItem(pathname: string): DockItem['key'] | undefined {
  if (pathname === '/') return 'today';
  if (pathname === '/goals/reset') return undefined;
  return dockItems.find(
    (item) => item.to !== '/' && (pathname === item.to || pathname.startsWith(`${item.to}/`)),
  )?.key;
}
