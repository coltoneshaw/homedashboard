import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button } from '../base/Button';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Notice } from '../layout/Notice';
import { Sheet } from '../layout/Sheet';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import { GoalDrawing } from './GoalDrawing';
import { goalPace, goalPercent, goalStanding } from './goalProgress';
import type { GoalDisplay, GoalProgress } from './goalProgress';
import { GoalStatus } from './GoalStatus';
import type { GoalStatusName } from './GoalStatus';
import { goalTypeOf, goalTypes } from './goalTypes';
import { Trend } from './Trend';
import type { TrendPoint } from './Trend';

interface SheetGoal {
  title: string;
  pillar: string;
  owners: readonly { name: string; color: string }[];
  status: GoalStatusName;
  progress: GoalProgress;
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
  display?: GoalDisplay;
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
  The goal to show. Leave out to keep the sheet closed.
  */
  goal?: SheetGoal;
  onClose: () => void;
  /**
  What logging does for this goal: "Log one book". Leave out when it is synced or has nothing to log.
  */
  logLabel?: string;
  onLog?: () => void;
  onEdit: () => void;
  onRemove: () => void;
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
export function GoalSheet({
  goal,
  onClose,
  logLabel,
  onLog,
  onEdit,
  onRemove,
  settings,
  parts,
}: GoalSheetProperties) {
  const [isRemoving, setIsRemoving] = useState(false);
  const close = () => {
    setIsRemoving(false);
    onClose();
  };
  const color = goal?.owners.length === 1 ? goal.owners[0]?.color : undefined;
  const percent = goal ? goalPercent(goal.progress) : undefined;
  const pace = goal ? goalPace(goal.progress) : undefined;
  const trendPace =
    goal && (goal.progress.kind === 'number' || goal.progress.kind === 'limit')
      ? goal.progress.pace
      : undefined;
  // The panels beside it already show the chart over time and the goals under a group.
  const mainDisplay =
    goal?.progress.kind === 'group' || goal?.display === 'trend' ? 'ring' : goal?.display;
  const about = goal
    ? goalTypes.find((type) => type.id === goalTypeOf(goal.progress))?.about
    : undefined;
  const hasHistory = goal?.history !== undefined && goal.history.length > 1;
  return (
    <Sheet
      isOpen={goal !== undefined}
      onClose={close}
      title={goal?.title ?? ''}
      {...(goal ? { aside: goal.group ?? goal.pillar } : {})}
    >
      {goal ? (
        <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="md" mih="82vh">
          <Tile label="Where it stands" isRaised>
            <Group justify="space-between" align="flex-start" wrap="nowrap">
              <Title order={2}>{goalStanding(goal.progress)}</Title>
              <GoalStatus status={goal.status} />
            </Group>
            <Stack flex={1} mih="14em">
              <GoalDrawing
                progress={goal.progress}
                label={goal.title}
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
            <SimpleGrid cols={3} spacing="md">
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
                    label={`${goal.title} over time`}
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
              <Group mt="auto" gap="sm">
                <Button kind="quiet" onClick={onEdit}>
                  Edit this goal
                </Button>
                {isRemoving ? (
                  <Button
                    color="coral"
                    onClick={() => {
                      setIsRemoving(false);
                      onRemove();
                    }}
                  >
                    Yes, remove it
                  </Button>
                ) : (
                  <Button
                    kind="quiet"
                    onClick={() => {
                      setIsRemoving(true);
                    }}
                  >
                    Remove
                  </Button>
                )}
              </Group>
            </Tile>
            {settings ? <Tile label="How it shows on the wall">{settings}</Tile> : null}
          </Stack>
        </SimpleGrid>
      ) : null}
    </Sheet>
  );
}
