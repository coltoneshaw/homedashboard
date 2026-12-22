import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { Goal, GoalTrack } from '@/lib/wire';
import { Button, Notice, PersonAvatar, Sheet, Text, Tile, Title, Trend } from '@/shared/ds';
import type { TrendPoint } from '@/shared/ds';
import { GoalDrawing } from './GoalDrawing';
import { GoalStatus } from './GoalStatus';

/**
What each shape of goal is, in a line.
*/
const shapeAbout = {
  total: 'Reach a number',
  level: 'Get to a level',
  steps: 'Follow a plan',
  date: 'Look forward to something',
} as const satisfies Record<Goal['shape'], string>;

interface SheetGoal {
  goal: Goal;
  /**
  The number to show: one of the goal's tracks.
  */
  track: GoalTrack;
  owners: readonly { name: string; color: string }[];
  /**
  Why it matters, in the owner's words.
  */
  why?: string;
  /**
  When it is due, in words: "By March".
  */
  due?: string;
  /**
  What has happened, newest first.
  */
  log: readonly { id: string; when: string; text: string }[];
  /**
  How the family chose to draw it.
  */
  display?: string;
  /**
  How far along it was over time, 0 to 100, oldest first.
  */
  history?: readonly TrendPoint[];
  /**
  The overarching goal it sits under, by name.
  */
  group?: string;
  /**
  What it takes its number from, when nobody keeps it up by hand.
  */
  follows?: { name: string; place: string };
}

interface GoalSheetProperties {
  /**
  Whether the sheet is open.
  */
  isOpen: boolean;
  /**
  The goal's name and where it sits, once known.
  */
  title?: string;
  aside?: string;
  onClose: () => void;
  /**
  What fills the sheet: a GoalSheetBody, or the loading and error states.
  */
  children: ReactNode;
}

/**
The full-screen shell of one goal. What is inside it is a GoalSheetBody, or
whatever says it is loading, failed or missing.
*/
export function GoalSheet({ isOpen, title = '', aside, onClose, children }: GoalSheetProperties) {
  return (
    <Sheet isOpen={isOpen} onClose={onClose} title={title} {...(aside ? { aside } : {})}>
      {children}
    </Sheet>
  );
}

interface GoalSheetBodyProperties {
  goal: SheetGoal;
  /**
  What logging does for this goal: "Log one book". Leave out when it is synced or has nothing to log.
  */
  logLabel?: string;
  onLog?: () => void;
  /**
  Leave out to hide Edit.
  */
  onEdit?: () => void;
  /**
  Closes the goal, or opens it again: its words ("Close goal", "Open again"). Leave out to hide it.
  */
  onEnd?: { label: string; run: () => void; isBusy?: boolean };
  /**
  Leave out to hide Remove.
  */
  onRemove?: () => void;
  /**
  How it shows on the wall: a GoalSettings.
  */
  settings?: ReactNode;
  /**
  For an overarching goal: the goals under it, as cards.
  */
  parts?: ReactNode;
}

/**
One goal, full screen: the quick facts a tile has no room for. Where it
stands with its drawing, a few numbers at a glance, how it has moved over
time, what has happened, and how it is set up. The same layout for every
kind of goal; an overarching goal shows the goals under it instead of a log.
*/
export function GoalSheetBody({
  goal,
  logLabel,
  onLog,
  onEdit,
  onEnd,
  onRemove,
  settings,
  parts,
}: GoalSheetBodyProperties) {
  const [isRemoving, setIsRemoving] = useState(false);
  const color = goal.owners.length === 1 ? goal.owners[0]?.color : undefined;
  const percent =
    goal.track.fraction === undefined ? undefined : Math.round(goal.track.fraction * 100);
  const pace = goal.track.pace?.text;
  const trendPace =
    goal.track.dueFraction === undefined ? undefined : Math.round(goal.track.dueFraction * 100);
  // The panels beside it already show the chart over time and the goals under a group.
  const mainDisplay = goal.display === 'trend' || goal.display === 'list' ? 'ring' : goal.display;
  const about = shapeAbout[goal.goal.shape];
  const hasHistory = goal.history !== undefined && goal.history.length > 1;
  return (
    <>
      <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="md" mih="82vh">
        <Tile label="Where it stands" isRaised>
          <Group justify="space-between" align="flex-start" wrap="nowrap">
            <Title order={2}>{goal.track.standing}</Title>
            <GoalStatus track={goal.track} />
          </Group>
          <Stack flex={1} mih="14em">
            <GoalDrawing
              goal={goal.goal}
              track={goal.track}
              size="lg"
              isFilling
              {...(mainDisplay ? { display: mainDisplay } : {})}
              {...(color ? { color } : {})}
            />
          </Stack>
          {logLabel && onLog ? (
            <Group mt="auto">
              <Button kind="family" size="lg" onClick={onLog}>
                {logLabel}
              </Button>
            </Group>
          ) : null}
        </Tile>

        <Stack gap="md">
          <SimpleGrid cols={{ base: 2, xs: 3 }} spacing="md">
            <Tile label="How far" tone="quiet">
              <Title order={2}>{percent === undefined ? 'Counting down' : `${percent}%`}</Title>
            </Tile>
            <Tile label="Pace" tone="quiet">
              <Title order={4}>{pace ?? 'No pace set'}</Title>
            </Tile>
            <Tile label="Due" tone="quiet">
              <Title order={4}>{goal.due ?? 'No date'}</Title>
            </Tile>
          </SimpleGrid>
          {hasHistory && goal.history ? (
            <Tile label="Over time" hint="How far, month by month">
              <Box flex={1} mih="16em">
                <Trend
                  points={goal.history}
                  label={`${goal.goal.title} over time`}
                  isDetailed
                  {...(trendPace === undefined ? {} : { pace: trendPace })}
                  {...(color ? { color } : {})}
                />
              </Box>
            </Tile>
          ) : null}
          {parts ? <Tile label="Under this goal">{parts}</Tile> : null}
          {goal.follows ? (
            <Tile label="Keeps itself up" tone="quiet">
              <Text>
                {`This goal follows ${goal.follows.name} in ${goal.follows.place}. It moves when that moves, so there is nothing to log here.`}
              </Text>
            </Tile>
          ) : null}
          {parts || goal.follows ? null : (
            <Tile label="What has happened">
              {goal.log.length === 0 ? (
                <Notice kind="empty" title="Nothing logged yet" />
              ) : (
                <Stack gap="sm">
                  {goal.log.map((entry) => (
                    <Group key={entry.id} justify="space-between" wrap="nowrap" gap="md">
                      <Text kind="strong">{entry.text}</Text>
                      <Text size="sm" tone="quiet">
                        {entry.when}
                      </Text>
                    </Group>
                  ))}
                </Stack>
              )}
            </Tile>
          )}
        </Stack>

        <Stack gap="md">
          <Tile label="About this goal" tone="quiet">
            <Stack gap="sm">
              <Group gap="sm">
                {goal.owners.length === 0 ? (
                  <Text kind="strong">The whole family</Text>
                ) : (
                  goal.owners.map((owner) => (
                    <Group key={owner.name} gap="xs" wrap="nowrap">
                      <PersonAvatar name={owner.name} color={owner.color} size="sm" />
                      <Text kind="strong">{owner.name}</Text>
                    </Group>
                  ))
                )}
              </Group>
              <Text>{about}</Text>
              {goal.follows ? (
                <Text>{`Follows ${goal.follows.name} in ${goal.follows.place}`}</Text>
              ) : null}
              {goal.group ? <Text>{`Part of ${goal.group}`}</Text> : null}
              {goal.why ? <Text tone="quiet">{goal.why}</Text> : null}
            </Stack>
            {onEdit || onEnd || onRemove ? (
              <Group mt="auto" gap="sm">
                {onEdit ? (
                  <Button kind="quiet" onClick={onEdit}>
                    Edit this goal
                  </Button>
                ) : null}
                {onEnd ? (
                  <Button kind="quiet" onClick={onEnd.run} disabled={onEnd.isBusy === true}>
                    {onEnd.label}
                  </Button>
                ) : null}
                {onRemove && isRemoving ? (
                  <Button
                    color="coral"
                    onClick={() => {
                      setIsRemoving(false);
                      onRemove();
                    }}
                  >
                    Yes, remove it
                  </Button>
                ) : null}
                {onRemove && !isRemoving ? (
                  <Button
                    kind="quiet"
                    onClick={() => {
                      setIsRemoving(true);
                    }}
                  >
                    Remove
                  </Button>
                ) : null}
              </Group>
            ) : null}
          </Tile>
          {settings ? <Tile label="How it shows on the wall">{settings}</Tile> : null}
        </Stack>
      </SimpleGrid>
    </>
  );
}
