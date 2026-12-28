import type { ChoreItem } from '@/lib/wire';

/**
A made-up job for the gallery, never the family's own: a daily job worth one star, due today and not done, changed by what is given.
*/
export function previewJobOf(job: Partial<ChoreItem> & Pick<ChoreItem, 'id' | 'title'>): ChoreItem {
  return {
    note: '',
    cadence: 'daily',
    repeatLabel: 'Every day',
    stretchLabel: '',
    stretchName: '',
    isEveryDay: true,
    stars: 1,
    dayPart: 'anytime',
    sortOrder: job.id,
    due: 'today',
    isDone: false,
    canUntick: false,
    ...job,
  };
}
