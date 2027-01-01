import type { Project, ProjectChange } from '@/lib/wire';

/**
What the Day dialog edits: the day (empty is no day) and its hours (both
empty is the whole day).
*/
export interface DayDraft {
  day: string;
  start: string;
  end: string;
}

/**
The draft a project's Day dialog opens with.
*/
export function dayDraftOf(project: Project): DayDraft {
  return { day: project.day ?? '', start: project.startTime ?? '', end: project.endTime ?? '' };
}

/**
Only a project that is "On" its day has hours; one "Done by" a day has none.
A project with no day yet may have them once it has one.
*/
export function hasHours(project: Project, draft: DayDraft): boolean {
  return draft.day !== '' && project.dayLabel !== 'Done by';
}

/**
What the dialog sends: only what changed, or nothing. Clearing the day takes
its hours with it, so no hours go beside it.
*/
export function dayChangeOf(project: Project, draft: DayDraft): ProjectChange | undefined {
  if (draft.day === '') return project.day === undefined ? undefined : { clearDay: true };
  const change: ProjectChange = draft.day === project.day ? {} : { day: draft.day };
  if (hasHours(project, draft)) {
    const isTimed = draft.start !== '' && draft.end !== '';
    const wasTimed = project.startTime !== undefined;
    if (isTimed && (draft.start !== project.startTime || draft.end !== project.endTime)) {
      change.startTime = draft.start;
      change.endTime = draft.end;
    } else if (!isTimed && wasTimed) {
      change.clearTime = true;
    }
  }
  return Object.keys(change).length === 0 ? undefined : change;
}
