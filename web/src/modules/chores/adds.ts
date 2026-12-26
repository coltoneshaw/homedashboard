import { IconSpray } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { ChoreAddSheet } from './ChoreAddSheet';

/**
The dock's Add for chores: a chore.
*/
export const choreAddSheet = defineSheet({ id: 'chores.addJob', Component: ChoreAddSheet });

export const choresAdds: readonly AddAction[] = [
  {
    id: 'chores.job',
    label: 'Chore',
    icon: IconSpray,
    sheet: choreAddSheet.id,
    who: 'parents',
    rank: 50,
  },
];
