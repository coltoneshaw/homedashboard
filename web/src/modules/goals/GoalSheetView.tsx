import { useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import { useFamily, useNow, useShouldShowParentButtons } from '@/shared/board';
import { FailCallout, Notice } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { GoalDetail, GoalEntry, GoalStep, GoalType } from '@/lib/wire';
import { addDays, shortDay } from '@/lib/dates';
import { useChangeGoal } from './api/useChangeGoal';
import { useGoalEntries } from './api/useGoalEntries';
import { useGoalSeries } from './api/useGoalSeries';
import { useGoalTypes } from './api/useGoalTypes';
import { useTickGoalStep } from './api/useTickGoalStep';
import { useVoidEntry } from './api/useVoidEntry';
import { EndGoalDialog } from './forms/EndGoalDialog';
import { GoalFormDialog } from './forms/GoalFormDialog';
import { GoalSheet, GoalSheetBody } from './parts/GoalSheet';
import { LogButton } from './parts/LogButton';
import { shouldShowGoalEdits } from './parts/goalEdits';
import { isMonthMark } from './parts/monthMarks';
import { trackOrBare } from './parts/trackOf';
import { counted, inUnits, leftWords } from './oneGoal/goalFacts';
import { YearSection } from './oneGoal/YearSection';
import { FollowerActions } from './oneGoal/FollowerActions';
import { SkipsTile } from './skips/SkipsTile';
import { helpersOf, ownersOf } from './parts/owners';

/**
The most days of entries the server answers for at once.
*/
const MOST_DAYS = 399;

/**
The later of a day that may be missing and another.
*/
function laterOf(first: string | undefined, second: string): string {
  return first !== undefined && first > second ? first : second;
}

/**
What was logged, as a line: the note when there is one, else the amount. A
Money goal's log shows amounts to parents only (owner, q449, 2026-12-25): the
server sends the amount to a reader who may see it, and without one the row
says only that something was logged.
*/
function entryText(entry: GoalEntry, goal: GoalDetail): string {
  if (entry.note) return entry.note;
  if (entry.stepId !== undefined) return 'Ticked a step';
  if (goal.unit.kind === 'money')
    return entry.amount === undefined ? 'Logged' : `${entry.amount} logged`;
  const amount = inUnits(entry.valueMilli, goal.unit.decimals);
  return goal.unit.label
    ? `Logged ${counted(Number(amount), goal.unit.label)}`
    : `Logged ${amount}`;
}

/**
Says an entry that is no longer counted was taken back, and by whom when the server says. An entry a
later one replaced says only that.
*/
function takenBackWords(
  entry: GoalEntry,
  people: readonly { id: number; name: string }[],
): string | undefined {
  if (entry.isSuperseded === true) return 'Replaced';
  if (!entry.isVoided) return undefined;
  const by = people.find((person) => person.id === entry.voidedById)?.name;
  return by === undefined ? 'Taken back' : `Taken back by ${by}`;
}

/**
The plain words for a kind of goal, from the same list the add form names the kinds from.
*/
function blurbOf(types: readonly GoalType[] | undefined, key: string): string | undefined {
  const words = types?.find((type) => type.key === key)?.blurb;
  return words === '' ? undefined : words;
}

/**
One goal full screen, opened from its tile on any board: where it stands, how
it moved and what was logged, all from the server. The subject is the goal's
series id. Edit and close show only where the server says the reader may manage the goal; it still decides, and its refusal shows in the form.
*/
export function GoalSheetView({ subject, onClose }: SheetProperties) {
  const asked = subject === undefined || subject === '' ? undefined : Number(subject);
  const id = asked !== undefined && Number.isSafeInteger(asked) ? asked : undefined;
  const series = useGoalSeries(id);
  const types = useGoalTypes();
  const { today } = useNow();
  // Everything since the goal began (the server takes at most 400 days), not just today.
  const from = laterOf(series.data?.startOn, addDays(today, -MOST_DAYS));
  // A goal that has not begun has nothing before its start; the server refuses a range that ends before it starts.
  const entries = useGoalEntries(series.data?.id, { from, to: laterOf(today, from) });
  const { people } = useFamily();
  const shown = series.data;
  const reopen = useChangeGoal();
  const pause = useChangeGoal();
  const tickStep = useTickGoalStep();
  const voidEntry = useVoidEntry();
  const isShowingParentButtons = useShouldShowParentButtons();
  const [open, setOpen] = useState<'edit' | 'end' | undefined>(undefined);
  const stop = () => {
    setOpen(undefined);
  };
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
                const track = trackOrBare(goal, undefined);
                const kind = blurbOf(types.data?.types, goal.typeKey);
                return (
                  <GoalSheetBody
                    {...(kind && { about: kind })}
                    {...(goal.state !== 'closed' &&
                      track.can.canLog && {
                        onTick: (step: GoalStep) => {
                          if (tickStep.isPending) return;
                          tickStep.mutate({ id: goal.id, stepId: step.id, isDone: true });
                        },
                        isGateTickable: shouldShowGoalEdits(goal.can, isShowingParentButtons),
                      })}
                    onUndo={(entryId: string) => {
                      if (voidEntry.isPending) return;
                      voidEntry.mutate(Number(entryId));
                    }}
                    {...(shouldShowGoalEdits(goal.can, isShowingParentButtons) && {
                      ...(goal.state !== 'closed' && {
                        onEdit: () => {
                          setOpen('edit');
                        },
                        // Nothing is lost by a pause, so it asks nothing.
                        onPause: {
                          label: goal.pausedOn === undefined ? 'Pause' : 'Resume',
                          isBusy: pause.isPending,
                          run: () => {
                            if (pause.isPending) return;
                            pause.mutate({
                              id: goal.id,
                              change: { state: goal.pausedOn === undefined ? 'paused' : 'active' },
                            });
                          },
                        },
                      }),
                      onEnd:
                        goal.state === 'closed'
                          ? {
                              label: 'Open again',
                              isBusy: reopen.isPending,
                              run: () => {
                                if (reopen.isPending) return;
                                reopen.mutate({ id: goal.id, change: { state: 'active' } });
                              },
                            }
                          : {
                              label: 'End goal',
                              run: () => {
                                setOpen('end');
                              },
                            },
                    })}
                    more={
                      <SkipsTile
                        goal={goal}
                        isManaged={shouldShowGoalEdits(goal.can, isShowingParentButtons)}
                      />
                    }
                    year={<YearSection seriesId={goal.seriesId} />}
                    sourceActions={
                      <FollowerActions
                        goal={goal}
                        isManaged={shouldShowGoalEdits(goal.can, isShowingParentButtons)}
                      />
                    }
                    log={<LogButton goal={goal} track={track} />}
                    goal={{
                      goal,
                      track,
                      ...(goal.steps.length > 0 && { steps: goal.steps }),
                      ...(goal.source && { source: goal.source }),
                      owners: ownersOf(goal, people),
                      left: leftWords(goal),
                      helpers: helpersOf(goal, people),
                      ...(goal.why && { why: goal.why }),
                      ...(goal.dueOn && { due: shortDay(goal.dueOn) }),
                      history: track.series
                        .filter((point) => point.fraction !== undefined)
                        .map((point, index, all) => ({
                          label: shortDay(point.on),
                          value: Math.round((point.fraction ?? 0) * 100),
                          isMarked: isMonthMark(all, index),
                        })),
                      log: list.entries.map((entry) => {
                        const takenBack = takenBackWords(entry, people);
                        return {
                          id: String(entry.id),
                          when: shortDay(entry.on),
                          text: entryText(entry, goal),
                          ...(takenBack !== undefined && { takenBack }),
                          isUndoable: entry.canVoid,
                        };
                      }),
                    }}
                  />
                );
              }}
            </QueryState>
          )}
        </QueryState>
      )}
      <FailCallout error={reopen.error ?? pause.error} />
      <FailCallout error={voidEntry.error} />
      {shown ? (
        <>
          <GoalFormDialog
            goal={shown}
            isOpen={open === 'edit'}
            onClose={stop}
            onDeleted={onClose}
          />
          {/* Drawn only while open, so how it ends is offered from the goal's state when End goal is pressed. */}
          {open === 'end' ? <EndGoalDialog goal={shown} isOpen onClose={stop} /> : null}
        </>
      ) : null}
    </GoalSheet>
  );
}
