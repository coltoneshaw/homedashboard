import { Link } from 'react-router';
import type { GoalDetail } from '@/lib/wire';
import { Text, TextLink } from '@/shared/ds';

const sourceWords: Record<NonNullable<GoalDetail['source']>['state'], string | undefined> = {
  ok: undefined,
  partial: 'Some of what it counts is gone',
  missing: 'What it counts is gone',
  paused: 'Paused while its screen is off',
};

/**
Where a goal that counts another screen's number stands: nothing when all is well. The module's own
sentence and the way to open the number come only for a parent, and only when the server sent them.
*/
export function SourceLines({ source }: { source: GoalDetail['source'] }) {
  if (!source) return null;
  const words = sourceWords[source.state];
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
