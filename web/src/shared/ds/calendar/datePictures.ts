import {
  IconCalendarEvent,
  IconClipboardList,
  IconPlane,
  IconStar,
  IconTarget,
} from '@tabler/icons-react';
import type { PlanItem } from '@/lib/wire';

/**
What kind of date that matters a line is, which picks its icon: a special
date (a birthday, a holiday), someone traveling, a project's day, a goal's
night, or any other all-day event.
*/
export type DateKind = 'special' | 'travel' | 'project' | 'goal' | 'allDay';

/**
The icon of each kind of date that matters, one table for every list that draws one.
*/
export const datePictures = {
  special: IconStar,
  travel: IconPlane,
  project: IconClipboardList,
  goal: IconTarget,
  allDay: IconCalendarEvent,
} as const;

/**
The date picture of a kind of line on Today or the calendar: a contact's date
is a special date and an ordinary event is an all-day one.
*/
export function dateKindOf(kind: PlanItem['kind']): DateKind {
  if (kind === 'special_date') return 'special';
  if (kind === 'event') return 'allDay';
  return kind;
}
