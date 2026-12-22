import { Box, Group, Stack } from '@mantine/core';
import { useFamily, WidgetTile } from '@/shared/board';
import type { FamilyPerson } from '@/shared/board';
import { Badge, BigNumber, Figure, PersonAvatar, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { Goal, GoalList } from '@/lib/wire';
import { useGoalList } from './api/useGoalList';
import { previewList, previewPeople } from './previewGoals';
import {
  goalsNeedingLook,
  groupsOf,
  nextOf,
  ownersOf,
  squaresOf,
  standings,
  tracksOf,
  worstTrack,
} from './goalSummary';
import { Fit } from './Fit';
import classes from './SummaryTile.module.css';

function Squares({ tones }: { tones: readonly ('good' | 'quiet' | 'attention')[] }) {
  return (
    <Box className={pick(classes, 'squares')} aria-hidden>
      {tones.map((tone, index) => (
        <Box key={`${tone}${String(index)}`} className={pick(classes, 'square')} data-tone={tone} />
      ))}
    </Box>
  );
}

function Faces({ people }: { people: readonly FamilyPerson[] }) {
  return (
    <Group gap="xs" wrap="nowrap">
      {people.map((person) => (
        <PersonAvatar key={person.id} name={person.name} color={person.color} size="sm" />
      ))}
    </Group>
  );
}

function CountLine({
  tone,
  count,
  label,
}: {
  tone: 'plain' | 'attention';
  count: number;
  label: string;
}) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Box className={pick(classes, 'dot')} data-tone={tone} aria-hidden />
      <Text
        kind={tone === 'attention' ? 'strong' : 'body'}
        tone={tone === 'attention' ? 'attention' : 'plain'}
      >
        <Figure value={String(count)} /> {label}
      </Text>
    </Group>
  );
}

function LookRows({
  goals,
  people,
  rows,
}: {
  goals: readonly Goal[];
  people: readonly FamilyPerson[];
  rows: number;
}) {
  const needing = goalsNeedingLook(goals);
  return (
    <Stack gap="xs" miw={0}>
      <Text kind="label">Need a look</Text>
      {needing.length === 0 ? <Text tone="quiet">Nothing needs a look</Text> : null}
      <Stack gap="xs" role="list" aria-label="Need a look" className={pick(classes, 'ruled')}>
        {needing.slice(0, rows).map((goal) => (
          <Group key={goal.id} gap="sm" wrap="nowrap" role="listitem" miw={0}>
            <Faces people={ownersOf(goal, people)} />
            <Stack gap={0} miw={0} flex="1 1 0">
              <Text kind="strong">{goal.title}</Text>
              <Text size="sm" tone="quiet">
                {nextOf(worstTrack(goal))}
              </Text>
            </Stack>
          </Group>
        ))}
      </Stack>
      {needing.length > rows ? (
        <Text size="sm" tone="quiet">{`And ${needing.length - rows} more`}</Text>
      ) : null}
    </Stack>
  );
}

function PeopleRows({
  goals,
  people,
  rows,
}: {
  goals: readonly Goal[];
  people: readonly FamilyPerson[];
  rows: number;
}) {
  const groups = groupsOf(goals, people);
  return (
    <Stack gap="sm" role="list" aria-label="By person" className={pick(classes, 'ruled')}>
      {groups.slice(0, rows).map((group) => {
        const tracks = tracksOf(group);
        const look = tracks.filter(
          (track) =>
            track.health === 'push' || track.health === 'behind' || track.health === 'over',
        ).length;
        const next = group.goals
          .map((goal) => goal.tracks.find((track) => track.ask)?.ask?.text)
          .find(Boolean);
        return (
          <Group key={group.key} gap="md" wrap="nowrap" align="flex-start" role="listitem" miw={0}>
            <Group gap="xs" wrap="nowrap" className={pick(classes, 'who')}>
              {group.person ? (
                <PersonAvatar name={group.person.name} color={group.person.color} size="sm" />
              ) : (
                <Badge tone="family">All</Badge>
              )}
              <Text kind="strong">{group.name}</Text>
            </Group>
            <Stack gap="xs" miw={0} flex="1 1 0">
              <Text size="sm" tone="quiet">
                {group.goals.map((goal) => goal.shortTitle || goal.title).join(' · ')}
              </Text>
              {next ? <Text size="sm">{`Next: ${next}`}</Text> : null}
            </Stack>
            {look > 0 ? (
              <Text size="sm" tone="attention" flex="none">{`${look} need a look`}</Text>
            ) : (
              <Text size="sm" kind="strong" flex="none">
                All on track
              </Text>
            )}
          </Group>
        );
      })}
    </Stack>
  );
}

interface SummaryViewProperties {
  list: GoalList;
  size: TileSize;
  people: readonly FamilyPerson[];
}

/**
How the goals stand, in counts and never a percent. 1x1 is the number, a square
for each goal and the rest in words; 2x1 adds who needs a look; 2x2 adds a line
for Together and for each person.
*/
function SummaryView({ list, size, people }: SummaryViewProperties) {
  const { onTrack, look, none, total } = standings(list.rollup);
  const big = (
    <Stack gap="sm" miw={0}>
      <BigNumber big={String(onTrack)} small={`of ${String(total)} on track`} />
      <Squares tones={squaresOf(list.rollup)} />
    </Stack>
  );
  if (size === '1x1') {
    return (
      <Fit max={2}>
        {(level) => (
          <Stack gap="md" justify="space-between" flex={1}>
            {big}
            <Stack gap="xs">
              {look > 0 && level >= 1 ? (
                <Text kind="strong" tone="attention">
                  <Figure value={String(look)} /> need a look
                </Text>
              ) : null}
              {none > 0 && level >= 2 ? (
                <Text size="sm">
                  <Figure value={String(none)} /> no status
                </Text>
              ) : null}
            </Stack>
          </Stack>
        )}
      </Fit>
    );
  }
  return (
    <Fit max={10}>
      {(level) => {
        const lookRows = Math.min(level, 3);
        const groupRows = size === '2x2' ? Math.max(0, Math.min(level - 7, 3)) : 0;
        return (
          <Stack gap="md" flex={1} miw={0}>
            <Box className={pick(classes, 'split')}>
              <Stack gap="sm" miw={0}>
                {big}
                {level >= 7 ? (
                  <Stack gap="xs">
                    {onTrack > 0 ? (
                      <CountLine tone="plain" count={onTrack} label="on track" />
                    ) : null}
                    {none > 0 ? <CountLine tone="plain" count={none} label="no status" /> : null}
                    {look > 0 ? (
                      <CountLine tone="attention" count={look} label="need a look" />
                    ) : null}
                  </Stack>
                ) : null}
              </Stack>
              {look === 0 || lookRows > 0 ? (
                <LookRows goals={list.goals} people={people} rows={lookRows} />
              ) : null}
            </Box>
            {groupRows > 0 ? (
              <PeopleRows goals={list.goals} people={people} rows={groupRows} />
            ) : null}
          </Stack>
        );
      }}
    </Fit>
  );
}

/**
How we are doing: the active goals' roll-up, read from the list.
*/
export function SummaryTile({ size }: { size: TileSize }) {
  const { people } = useFamily();
  const goals = useGoalList({ state: 'active' });
  return (
    <WidgetTile label="How we are doing">
      <QueryState query={goals} errorTitle="Could not load the goals">
        {(list) => <SummaryView list={list} size={size} people={people} />}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile.
*/
export function SummaryPreview() {
  return (
    <WidgetTile label="How we are doing">
      <SummaryView list={previewList} size="2x1" people={previewPeople} />
    </WidgetTile>
  );
}
