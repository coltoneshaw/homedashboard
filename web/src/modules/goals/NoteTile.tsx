import { Group, Stack } from '@mantine/core';
import { shortDay } from '@/lib/dates';
import type { GoalContainer } from '@/lib/wire';
import { useFamily, WidgetTile } from '@/shared/board';
import { Notice, PersonAvatar, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalContainers } from './api/useGoalContainers';
import { Fit } from './Fit';
import { yearOf } from './yearContainers';

function NoteView({ year }: { year: GoalContainer | undefined }) {
  const { people } = useFamily();
  const author = people.find((person) => person.id === year?.noteById);
  const byline = [author?.name, year?.noteOn ? shortDay(year.noteOn) : '']
    .filter((part) => part !== undefined && part !== '')
    .join(', ');
  if (!year || year.note === '') return <Notice kind="empty" title="No note yet" />;
  return (
    <Fit max={2}>
      {(level) => (
        <Stack gap="md" justify="space-between" flex={1} miw={0}>
          {level >= 1 ? (
            <Title order={level >= 2 ? 3 : 4}>{year.note}</Title>
          ) : (
            <Text kind="strong">{year.note}</Text>
          )}
          {byline === '' ? null : (
            <Group gap="xs" wrap="nowrap">
              {author ? <PersonAvatar name={author.name} color={author.color} size="sm" /> : null}
              <Text size="sm">{byline}</Text>
            </Group>
          )}
        </Stack>
      )}
    </Fit>
  );
}

/**
The family's own words on why they do this: the year's note and who wrote it.
*/
export function NoteTile() {
  const containers = useGoalContainers();
  return (
    <WidgetTile label="Why we do this">
      <QueryState query={containers} errorTitle="Could not load the note">
        {(list) => <NoteView year={yearOf(list).year} />}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile.
*/
export function NotePreview() {
  return (
    <WidgetTile label="Why we do this">
      <Title order={3}>Small steps, every week. A missed week is just a week.</Title>
    </WidgetTile>
  );
}
