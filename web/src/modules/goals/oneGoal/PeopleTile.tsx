import { Box, Group, Stack } from '@mantine/core';
import { IconFlame } from '@tabler/icons-react';
import type { GoalDetail, GoalTrack } from '@/lib/wire';
import { weekdayName } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { FamilyPerson, WidgetProperties } from '@/shared/board';
import {
  Badge,
  BigNumber,
  Icon,
  PersonAvatar,
  pick,
  rowsForSize,
  Text,
  limitMark,
  seriesColour,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { inUnits, nounFor } from './goalFacts';
import { FitList } from './FitList';
import { OneGoal } from './OneGoal';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

interface Row {
  person: FamilyPerson;
  track: GoalTrack;
}

const isOn = (track: GoalTrack) =>
  track.hasReachedTarget || track.running?.isMet === true || track.health === 'on_track';
const isBehind = (track: GoalTrack) => track.health === 'behind' || track.health === 'push';

function dotColor(track: GoalTrack): string {
  if (track.hasReachedTarget || track.running?.isMet === true) return seriesColour.saved;
  return isBehind(track) ? limitMark : 'var(--mantine-color-text)';
}

function statusOf(track: GoalTrack): { tone: 'good' | 'attention' | 'plain'; words: string } {
  if (track.hasReachedTarget || track.running?.isMet === true)
    return { tone: 'good', words: 'Met' };
  if (isBehind(track)) return { tone: 'attention', words: 'Behind' };
  return { tone: 'plain', words: track.healthLabel || 'On track' };
}

interface PeopleViewProperties {
  goal: GoalDetail;
  rows: readonly Row[];
  size: TileSize;
}

/**
Everyone on a goal that counts for each: a face with a status dot and how many are on track; with room a row each with how far, status and streak.
*/
export function PeopleView({ goal, rows, size }: PeopleViewProperties) {
  const on = rows.filter((row) => isOn(row.track)).length;
  const behind = rows.find((row) => isBehind(row.track));
  const left =
    behind?.track.running?.ofMilli === undefined
      ? undefined
      : Math.max(
          0,
          Math.ceil((behind.track.running.ofMilli - behind.track.running.doneMilli) / 1000),
        );
  const unit = goal.unit.label;
  return (
    <WidgetTile label="People" title={`People on ${goal.title}`}>
      {size === '1x1' ? (
        <Box className={pick(classes, 'body')}>
          <Group gap="sm" wrap="wrap">
            {rows.map(({ person, track }) => (
              <Group key={person.id} gap="xs" wrap="nowrap">
                <PersonAvatar name={person.name} color={person.color} />
                <span
                  className={pick(classes, 'dot')}
                  style={{ ['--dot' as string]: dotColor(track) }}
                />
              </Group>
            ))}
          </Group>
          <BigNumber big={String(on)} small={`of ${String(rows.length)} on track`} />
          {behind ? (
            <Stack gap={0}>
              <Text size="sm" tone="quiet">
                Behind
              </Text>
              <Text kind="strong">
                {left === undefined || behind.track.running === undefined
                  ? behind.person.name
                  : `${behind.person.name}, ${String(left)} ${nounFor(left, unit)} to go by ${weekdayName(behind.track.running.to)}`.replace(
                      '  ',
                      ' ',
                    )}
              </Text>
            </Stack>
          ) : (
            <Text kind="strong">Everyone is on track</Text>
          )}
        </Box>
      ) : (
        <FitList label="People">
          {rows.slice(0, rowsForSize(size, [3, 6])).map(({ person, track }) => {
            const status = statusOf(track);
            const running = track.running;
            return (
              <li key={person.id}>
                <Group gap="sm" wrap="nowrap" flex="1 1 0" miw={0}>
                  <PersonAvatar name={person.name} color={person.color} />
                  <Text kind="strong" truncate="end">
                    {person.name}
                  </Text>
                </Group>
                {running?.ofMilli === undefined ? null : (
                  <Text>{`${inUnits(running.doneMilli, 0)} of ${inUnits(running.ofMilli, 0)}`}</Text>
                )}
                <Badge tone={status.tone}>{status.words}</Badge>
                {track.streak ? (
                  <Group gap="xs" wrap="nowrap">
                    <Icon of={IconFlame} tone={track.streak.count > 0 ? 'active' : 'quiet'} />
                    <Text kind="strong">{track.streak.label}</Text>
                  </Group>
                ) : null}
              </li>
            );
          })}
        </FitList>
      )}
    </WidgetTile>
  );
}

/**
Who is on a goal and how each is doing, on a board.
*/
export function PeopleTile(properties: WidgetProperties<OneGoalSettings>) {
  const { people } = useFamily();
  return (
    <OneGoal {...properties}>
      {({ goal }) => {
        const rows = goal.tracks.flatMap((track) => {
          const person = people.find((each) => each.id === track.personId);
          return person === undefined ? [] : { person, track };
        });
        return rows.length > 0 ? (
          <PeopleView goal={goal} rows={rows} size={properties.size} />
        ) : null;
      }}
    </OneGoal>
  );
}
