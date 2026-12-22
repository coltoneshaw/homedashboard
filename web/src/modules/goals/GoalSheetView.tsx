import type { SheetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import { Notice } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { GoalDetail, GoalEntry } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import { useGoalEntries } from './api/useGoalEntries';
import { useGoalSeries } from './api/useGoalSeries';
import { GoalSheet, GoalSheetBody } from './parts/GoalSheet';

/**
What was logged, as a line: the note when there is one, else the amount. Money
never shows an amount in a log.
*/
function entryText(entry: GoalEntry, goal: GoalDetail): string {
  if (entry.note) return entry.note;
  if (entry.stepId !== undefined) return 'Ticked a step';
  if (goal.unit.kind === 'money') return 'Logged';
  const amount = entry.valueMilli / 1000;
  return goal.unit.label ? `${goal.unit.label}: ${amount}` : `Logged ${amount}`;
}

/**
One goal full screen, opened from its tile on any board: where it stands, how
it moved and what was logged, all from the server. The subject is the goal's
series id. Logging, editing and removing come with their own forms.
*/
export function GoalSheetView({ subject, onClose }: SheetProperties) {
  const asked = subject === undefined || subject === '' ? undefined : Number(subject);
  const id = asked !== undefined && Number.isSafeInteger(asked) ? asked : undefined;
  const series = useGoalSeries(id);
  const entries = useGoalEntries(series.data?.id);
  const { people } = useFamily();
  const shown = series.data;
  return (
    <GoalSheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title={shown?.title ?? ''}
      {...(shown ? { aside: shown.containerPath.at(-1)?.name ?? '' } : {})}
    >
      {id === undefined ? (
        <Notice kind="empty" title="No such goal" />
      ) : (
        <QueryState query={series} errorTitle="Could not load the goal">
          {(goal) => (
            <QueryState query={entries} errorTitle="Could not load what was logged">
              {(list) => {
                const [track] = goal.tracks;
                if (!track)
                  return <Notice kind="empty" title="Nothing to show for this goal yet" />;
                return (
                  <GoalSheetBody
                    goal={{
                      goal,
                      track,
                      owners: people.filter((person) => goal.ownerIds.includes(person.id)),
                      ...(goal.why && { why: goal.why }),
                      ...(goal.dueOn && { due: shortDay(goal.dueOn) }),
                      history: track.series
                        .filter((point) => point.fraction !== undefined)
                        .map((point) => ({
                          label: shortDay(point.on),
                          value: Math.round((point.fraction ?? 0) * 100),
                        })),
                      log: list.entries
                        .filter((entry) => !entry.isVoided)
                        .map((entry) => ({
                          id: String(entry.id),
                          when: shortDay(entry.on),
                          text: entryText(entry, goal),
                        })),
                    }}
                  />
                );
              }}
            </QueryState>
          )}
        </QueryState>
      )}
    </GoalSheet>
  );
}
