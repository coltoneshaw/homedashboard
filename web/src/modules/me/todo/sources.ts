import {
  IconBell,
  IconChecklist,
  IconList,
  IconSquareCheck,
  IconTarget,
  IconToolsKitchen2,
} from '@tabler/icons-react';
import type { IconPicture } from '@/shared/ds';
import type { Todo } from '@/lib/wire';

/**
Where a to-do came from, in a word, and the mark its module uses.
*/
export const sourceOf: Record<Todo['source'], { word: string; icon: IconPicture }> = {
  chore: { word: 'Chore', icon: IconChecklist },
  goal: { word: 'Goal', icon: IconTarget },
  task: { word: 'To-do', icon: IconSquareCheck },
  mealPrep: { word: 'Meal prep', icon: IconToolsKitchen2 },
  list: { word: 'List', icon: IconList },
};

/**
The mark and word of a notice.
*/
export const noticeSource = { word: 'Notice', icon: IconBell };
