import { Link } from 'react-router';
import { dayOf, monthDay, nearDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { GoalDetail } from '@/lib/wire';
import { useNow } from '@/shared/board';
import { Text, TextLink } from '@/shared/ds';

const sourceWords: Record<NonNullable<GoalDetail['source']>['state'], string | undefined> = {
  ok: undefined,
  partial: 'Some of what it counts is gone',
  missing: 'What it counts is gone',
  paused: 'Paused while its screen is off',
};

/**
"yesterday", or "December 14" further back.
*/
function sinceWords(day: Day, today: Day): string {
  return nearDay(day, today)?.toLowerCase() ?? monthDay(day);
}

/**
Where a goal that counts another screen's number stands: nothing when all is well. The module's own
sentence and the way to open the number come only for a parent, and only when the server sent them.
A paused goal is scored as of its last read, so it names that day.
*/
export function SourceLines({ source }: { source: GoalDetail['source'] }) {
  const now = useNow();
  if (!source) return null;
  const since =
    source.state === 'paused' && source.lastReadAt !== undefined
      ? dayOf(source.lastReadAt, now.timezone)
      : undefined;
  const words =
    since === undefined
      ? sourceWords[source.state]
      : `Paused since ${sinceWords(since, now.today)}`;
  return (
    <>
      {words ? <Text size="sm">{words}</Text> : null}
      {source.detail ? (
        <Text size="sm" tone="quiet">
          {source.detail}
        </Text>
      ) : null}
      {source.openLabel && source.openUrl ? (
        <Text size="sm">
          <TextLink component={Link} to={source.openUrl}>
            {source.openLabel}
          </TextLink>
        </Text>
      ) : null}
    </>
  );
}
