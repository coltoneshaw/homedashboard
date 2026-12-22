import { IconCalendar, IconHome, IconHomeHeart } from '@tabler/icons-react';
import type { DockItem } from '@/shared/ds';

/**
The dock the mockups draw: fixed, so a draft needs no server.
*/
export const mockupNav: readonly DockItem[] = [
  { to: '/', label: 'Today', icon: IconHome },
  { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  { to: '/house', label: 'House', icon: IconHomeHeart },
];
