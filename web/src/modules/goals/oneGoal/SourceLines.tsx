import { Link } from 'react-router';
import { dayOf, monthDay, nearDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { GoalDetail } from '@/lib/wire';
import { useNow } from '@/shared/board';
import { Text, TextLink } from '@/shared/ds';

const sourceWords: Record<NonNullable<GoalDetail['source']>['state'], string | undefined> = {
  ok: undefined,
  partial: 'Some of what it counts is gone',
  missing: 'No longer there',
  paused: 'Paused while its screen is off',
  unread: 'Not read yet',
  retired: 'No longer offered',
};

/**
The states that name the day of the last read when the server sent it.
*/
const sinceWords: Partial<Record<NonNullable<GoalDetail['source']>['state'], string>> = {
  paused: 'Paused since',
  unread: 'Not read since',
};

/**
"Paused since yesterday", or "Not read since December 14" further back: the day of the last read, in the household's zone.
*/
function SinceLine({ lead, lastReadAt }: { lead: string; lastReadAt: string }) {
  const now = useNow();
  const day: Day = dayOf(lastReadAt, now.timezone);
  return (
    <Text size="sm">
      {lead} {nearDay(day, now.today)?.toLowerCase() ?? monthDay(day)}
    </Text>
  );
}

/**
Where a goal that counts another screen's number stands: nothing when all is well. The module's own
sentence and the way to open the number come only for a parent, and only when the server sent them.
A paused goal is scored as of its last read, and an unread one has a gap since then, so both name that day.
*/
export function SourceLines({ source }: { source: GoalDetail['source'] }) {
  if (!source) return null;
  const lead = sinceWords[source.state];
  const words = sourceWords[source.state];
  return (
    <>
      {lead === undefined || source.lastReadAt === undefined ? (
        words && <Text size="sm">{words}</Text>
      ) : (
        <SinceLine lead={lead} lastReadAt={source.lastReadAt} />
      )}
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
