import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import type { Goal, GoalDetail, GoalStep, GoalTrack } from '@/lib/wire';
import { Button, Notice, PersonAvatar, pick, Sheet, Text, Tile, Title, Trend } from '@/shared/ds';
import type { TrendPoint } from '@/shared/ds';
import { SourceLines } from '../oneGoal/SourceLines';
import { GoalDrawing } from './GoalDrawing';
import { isBlank } from './drawingOf';
import { GoalStatus } from './GoalStatus';
import { SheetSteps } from './SheetSteps';
import classes from './GoalSheet.module.css';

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
  /**
  A checklist's steps.
  */
  steps?: readonly GoalStep[];
  /**
  Where the numbers come from, for a goal that counts another screen's number.
  */
  source?: GoalDetail['source'];
  owners: readonly { name: string; color: string }[];
  /**
  Whose track ended and when, for each owner who left.
  */
  left?: readonly string[];
  /**
  The people who help, beside the owners.
  */
  helpers?: readonly { name: string; color: string }[];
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
  log: readonly {
    id: string;
    when: string;
    text: string;
    takenBack?: string;
    isUndoable?: boolean;
  }[];
  /**
  How far along it was over time, 0 to 100, oldest first.
  */
  history?: readonly TrendPoint[];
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
  The way to log on this goal (a `LogButton`). Leave out when it is synced or has nothing to log.
  */
  log?: ReactNode;
  /**
  What kind of goal it is, in the kind's own words. Left out, the words for its shape.
  */
  about?: string;
  /**
  Leave out to hide Edit.
  */
  onEdit?: () => void;
  /**
  Closes the goal, or opens it again: its words ("End goal", "Open again"). Leave out to hide it.
  */
  onEnd?: { label: string; run: () => void; isBusy?: boolean };
  /**
  Pauses the goal, or resumes it: its words ("Pause", "Resume"). Leave out to hide it.
  */
  onPause?: { label: string; run: () => void; isBusy?: boolean };
  /**
  Ticks a step of a checklist. Leave out where this reader has no tick.
  */
  onTick?: (step: GoalStep) => void;
  /**
  Takes back one logged entry by its id. Leave out where this reader cannot.
  */
  onUndo?: (id: string) => void;
  /**
  Whether a step only a parent ticks is offered a tick too.
  */
  isGateTickable?: boolean;
  /**
  More tiles for the middle column, after what has happened: a goal's skips and its year.
  */
  more?: ReactNode;
  /**
  A goal's year, across the sheet under everything else.
  */
  year?: ReactNode;
  /**
  What a parent may do with a goal that follows another screen, under where its numbers stand.
  */
  sourceActions?: ReactNode;
}

/**
One goal, full screen: the quick facts a tile has no room for. Where it
stands with its drawing, a few numbers at a glance, how it has moved over
time, what has happened, and how it is set up. The same layout for every
kind of goal.
*/
export function GoalSheetBody({
  goal,
  about: kindWords,
  log,
  onEdit,
  onEnd,
  onPause,
  onTick,
  onUndo,
  isGateTickable = false,
  more,
  year,
  sourceActions,
}: GoalSheetBodyProperties) {
  const color = goal.owners.length === 1 ? goal.owners[0]?.color : undefined;
  const percent =
    goal.track.fraction === undefined ? undefined : Math.round(goal.track.fraction * 100);
  const pace = goal.track.pace?.text;
  const trendPace =
    goal.track.dueFraction === undefined ? undefined : Math.round(goal.track.dueFraction * 100);
  const about = kindWords ?? shapeAbout[goal.goal.shape];
  const hasHistory = goal.history !== undefined && goal.history.length > 1;
  return (
    <>
      <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="md" style={{ alignItems: 'start' }}>
        {/* The card is as tall as its content, not stretched to the log column beside it. */}
        <Box style={{ alignSelf: 'start' }}>
          <Tile label="Where it stands" isRaised>
            <Group justify="space-between" align="flex-start" wrap="nowrap">
              <Title order={2}>{goal.track.standing}</Title>
              <GoalStatus track={goal.track} />
            </Group>
            {goal.track.amounts?.next ? <Text tone="quiet">{goal.track.amounts.next}</Text> : null}
            {goal.steps?.length || !isBlank(goal.goal, goal.track) ? (
              <Stack>
                {goal.steps && goal.steps.length > 0 ? (
                  <SheetSteps
                    steps={goal.steps}
                    {...(onTick ? { onTick } : {})}
                    isGateTickable={isGateTickable}
                  />
                ) : (
                  <GoalDrawing
                    goal={goal.goal}
                    track={goal.track}
                    size="lg"
                    {...(color ? { color } : {})}
                  />
                )}
              </Stack>
            ) : null}
            {log ? <Group>{log}</Group> : null}
          </Tile>
        </Box>

        <Stack gap="md" className={pick(classes, 'later')}>
          <SimpleGrid cols={{ base: 1, '24em': 2, xs: 3 }} spacing="md">
            <Tile label="How far" tone="quiet">
              <Title order={percent === undefined ? 4 : 2}>
                {percent === undefined ? 'Counting down' : `${percent}%`}
              </Title>
            </Tile>
            <Tile label="Pace" tone="quiet">
              <Title order={4}>
                {goal.goal.state === 'closed' ? 'Ended' : (pace ?? 'No pace set')}
              </Title>
            </Tile>
            <Tile label="Due" tone="quiet">
              <Title order={4}>{goal.due ?? 'No date'}</Title>
            </Tile>
          </SimpleGrid>
          {hasHistory && goal.history ? (
            <Tile label="Over time" hint="How far, month by month">
              {/* A definite height: the chart fills 100% of it, which a flex box with only a minimum does not give. */}
              <Box h="16em">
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
          <Tile label="What has happened">
            {goal.log.length === 0 ? (
              <Notice kind="empty" title="Nothing logged yet" />
            ) : (
              <Stack gap="sm">
                {goal.log.map((entry) => (
                  <Group key={entry.id} justify="space-between" wrap="nowrap" gap="md">
                    {entry.takenBack === undefined ? (
                      <Text kind="strong">{entry.text}</Text>
                    ) : (
                      <Stack gap={0}>
                        <Text tone="quiet">{entry.text}</Text>
                        <Text size="sm" tone="quiet">
                          {entry.takenBack}
                        </Text>
                      </Stack>
                    )}
                    <Group gap="sm" wrap="nowrap">
                      <Text size="sm" tone="quiet">
                        {entry.when}
                      </Text>
                      {onUndo && entry.isUndoable ? (
                        <Button
                          kind="quiet"
                          size="compact-sm"
                          onClick={() => {
                            onUndo(entry.id);
                          }}
                        >
                          Undo
                        </Button>
                      ) : null}
                    </Group>
                  </Group>
                ))}
              </Stack>
            )}
          </Tile>
          {more}
        </Stack>

        <Stack gap="md">
          <Tile label="About this goal" tone="quiet">
            <Stack gap="sm">
              {goal.owners.length === 0 && goal.goal.audience === 'household' ? (
                <Text kind="strong">The whole family</Text>
              ) : null}
              {goal.owners.length > 0 ? (
                <Group gap="sm">
                  {goal.owners.map((owner) => (
                    <Who key={owner.name} person={owner} />
                  ))}
                </Group>
              ) : null}
              {goal.left?.map((line) => (
                <Text key={line}>{line}</Text>
              ))}
              {goal.helpers && goal.helpers.length > 0 ? (
                <Group gap="sm">
                  <Text tone="quiet">Helping</Text>
                  {goal.helpers.map((helper) => (
                    <Who key={helper.name} person={helper} />
                  ))}
                </Group>
              ) : null}
              <Text>{about}</Text>
              <SourceLines source={goal.source} />
              {sourceActions}
              {goal.why ? <Text tone="quiet">{goal.why}</Text> : null}
            </Stack>
            {onEdit || onPause || onEnd ? (
              <Group mt="auto" gap="sm">
                {onEdit ? (
                  <Button kind="quiet" onClick={onEdit}>
                    Edit this goal
                  </Button>
                ) : null}
                {onPause ? (
                  <Button kind="quiet" onClick={onPause.run} disabled={onPause.isBusy === true}>
                    {onPause.label}
                  </Button>
                ) : null}
                {onEnd ? (
                  <Button kind="quiet" onClick={onEnd.run} disabled={onEnd.isBusy === true}>
                    {onEnd.label}
                  </Button>
                ) : null}
              </Group>
            ) : null}
          </Tile>
        </Stack>
      </SimpleGrid>
      {year}
    </>
  );
}

function Who({ person }: { person: { name: string; color: string } }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <PersonAvatar name={person.name} color={person.color} size="sm" />
      <Text kind="strong">{person.name}</Text>
    </Group>
  );
}
