import { useState } from 'react';
import { addDays, daySpan, weekOf } from '@/lib/dates';
import { countOf } from '@/lib/words';
import type { MealPlanCopy } from '@/lib/wire';
import { ApiError } from '@/lib/api';
import { BoardPage, useNow, useShouldShowParentButtons } from '@/shared/board';
import { Button, Dialog, Text } from '@/shared/ds';
import { mealsBoard } from './mealsBoard';
import { useCopyWeek } from './usePlan';

/**
What happened to next week, in words: how many dinners were copied and how many
days were kept because they were planned already.
*/
function copyWords(result: MealPlanCopy): string[] {
  const copied = result.copiedDays.length;
  const kept = result.days.filter(
    (day) => day.planned && !result.copiedDays.includes(day.date),
  ).length;
  return [
    copied > 0 ? `Copied ${countOf(copied, 'dinner')}` : 'Nothing was copied',
    ...(kept > 0 ? [`${countOf(kept, 'day')} ${kept === 1 ? 'was' : 'were'} already planned`] : []),
  ];
}

/**
The Meals screen: the week's dinners, Monday to Sunday, as cards, then the grocery
list and the freezer. "Copy to next week" copies this week's dinners onto next
week, keeping any day already planned, and says what it did.
*/
export function MealsPage() {
  const week = weekOf(useNow().today);
  const canCopy = useShouldShowParentButtons();
  const copy = useCopyWeek();
  const [said, setSaid] = useState<{ title: string; lines: string[] }>();
  return (
    <BoardPage
      board={mealsBoard.key}
      defaults={mealsBoard.defaults}
      title="Meals"
      detail={daySpan(week[0] ?? '', week[6] ?? '')}
      actions={
        <>
          {canCopy ? (
            <Button
              kind="family"
              disabled={copy.isPending}
              onClick={() => {
                const monday = week[0] ?? '';
                copy.mutate(
                  { fromMonday: monday, toMonday: addDays(monday, 7) },
                  {
                    onSuccess: (result) => {
                      setSaid({ title: 'Next week', lines: copyWords(result) });
                    },
                    onError: (failed: Error) => {
                      // A parent's PIN asked for and not given, on a bare wall or a locked screen, is
                      // not a failure to show.
                      if (
                        failed instanceof ApiError &&
                        (failed.problemType === 'parent_needed' || failed.status === 423)
                      )
                        return;
                      setSaid({ title: 'Not changed', lines: [failed.message] });
                    },
                  },
                );
              }}
            >
              Copy to next week
            </Button>
          ) : null}
          <Dialog
            opened={said !== undefined}
            onClose={() => {
              setSaid(undefined);
            }}
            title={said?.title ?? ''}
            centered
          >
            {said?.lines.map((line) => (
              <Text key={line}>{line}</Text>
            ))}
            <Button
              kind="quiet"
              onClick={() => {
                setSaid(undefined);
              }}
            >
              Close
            </Button>
          </Dialog>
        </>
      }
    />
  );
}
