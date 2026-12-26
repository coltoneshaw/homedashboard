import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import type { FitnessWorkoutDetail } from '@/lib/wire';
import { ApiError } from '@/lib/api';
import { weekdayShortDay } from '@/lib/dates';
import { useShouldShowParentButtons } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { SectionHeader } from '@/shared/admin';
import {
  Badge,
  Button,
  ConfirmDialog,
  ListRow,
  Notice,
  Panel,
  RowList,
  Sheet,
  Text,
  Title,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { EditWorkoutDialog } from './EditWorkoutDialog';
import { clockOfSeconds, milesText, tenthsText, workoutName } from './fitnessWords';
import { liftSummary, setWords } from './workoutWords';
import { useRemoveWorkout } from './useRemoveWorkout';
import { useWorkout } from './useWorkout';
import { useWeightUnit } from './fitnessSettings';

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <Panel kind="outlined" p="md">
      <Stack gap={0}>
        <Text kind="label">{label}</Text>
        <Title order={3}>{value}</Title>
      </Stack>
    </Panel>
  );
}

function OtherBody({ detail }: { detail: FitnessWorkoutDetail }) {
  const { workout } = detail;
  return (
    <Stack gap="md">
      {workout.minutes === undefined ? null : (
        <SimpleGrid cols={{ base: 1, xs: 3 }} spacing="md">
          <Stat label="Time" value={`${String(workout.minutes)} min`} />
        </SimpleGrid>
      )}
      {workout.countsTowardPlan ? (
        <Group>
          <Badge tone="good">Counts toward the plan</Badge>
        </Group>
      ) : null}
    </Stack>
  );
}

function Body({ detail }: { detail: FitnessWorkoutDetail }) {
  if (detail.workout.kind === 'run') return <RunBody detail={detail} />;
  return detail.workout.kind === 'lift' ? (
    <LiftBody detail={detail} />
  ) : (
    <OtherBody detail={detail} />
  );
}

function RunBody({ detail }: { detail: FitnessWorkoutDetail }) {
  const { workout, splits } = detail;
  const fastest = Math.min(...splits);
  const slowest = Math.max(...splits);
  const hasMarks = splits.length > 1 && fastest !== slowest;
  return (
    <Stack gap="lg">
      <SimpleGrid cols={{ base: 1, xs: 3 }} spacing="md">
        {workout.hundredthMiles === undefined ? null : (
          <Stat label="Distance" value={`${milesText(workout.hundredthMiles)} mi`} />
        )}
        {workout.seconds === undefined ? null : (
          <Stat label="Time" value={clockOfSeconds(workout.seconds)} />
        )}
        {workout.paceSeconds === undefined ? null : (
          <Stat label="Pace" value={`${clockOfSeconds(workout.paceSeconds)} /mi`} />
        )}
      </SimpleGrid>
      {splits.length === 0 ? null : (
        <Stack gap="xs">
          <SectionHeader title="Miles" />
          <RowList label="Miles">
            {splits.map((seconds, index) => (
              <ListRow
                key={String(index)}
                name={`Mile ${String(index + 1)}`}
                nameSize="regular"
                value={
                  <>
                    {hasMarks && seconds === fastest ? <Badge tone="good">Fastest</Badge> : null}
                    {hasMarks && seconds === slowest ? <Badge tone="plain">Slowest</Badge> : null}
                    <Text kind="strong">{clockOfSeconds(seconds)}</Text>
                  </>
                }
              />
            ))}
          </RowList>
        </Stack>
      )}
    </Stack>
  );
}

function LiftBody({ detail }: { detail: FitnessWorkoutDetail }) {
  const unit = useWeightUnit();
  const { workout, lifts } = detail;
  return (
    <Stack gap="lg">
      {lifts.map((lift, index) => {
        const summary = liftSummary(lift, unit);
        return (
          <Stack key={`${lift.name}-${String(index)}`} gap="xs">
            <SectionHeader title={lift.name} />
            {summary === undefined ? (
              <RowList label={`${lift.name} sets`}>
                {lift.sets.map((set, number) => (
                  <ListRow
                    key={String(number)}
                    name={`Set ${String(number + 1)}`}
                    nameSize="regular"
                    value={<Text ta="right">{setWords(set, unit)}</Text>}
                  />
                ))}
              </RowList>
            ) : (
              <Text>{summary}</Text>
            )}
          </Stack>
        );
      })}
      {workout.tenthsLifted === undefined || workout.tenthsLifted === 0 ? null : (
        <Text tone="quiet">
          {tenthsText(workout.tenthsLifted)} {unit} lifted
        </Text>
      )}
    </Stack>
  );
}

function Actions({ detail, onRemoved }: { detail: FitnessWorkoutDetail; onRemoved: () => void }) {
  const remove = useRemoveWorkout();
  const [isEditing, setEditing] = useState(false);
  const [isAsking, setAsking] = useState(false);
  const name = workoutName(detail.workout);
  return (
    <>
      <Button
        kind="quiet"
        onClick={() => {
          setEditing(true);
        }}
      >
        Edit
      </Button>
      <Button
        kind="soft-danger"
        onClick={() => {
          setAsking(true);
        }}
      >
        Remove
      </Button>
      <EditWorkoutDialog
        detail={detail}
        isOpen={isEditing}
        onClose={() => {
          setEditing(false);
        }}
      />
      <ConfirmDialog
        opened={isAsking}
        onClose={() => {
          setAsking(false);
        }}
        title={`Remove ${name}?`}
        confirmLabel="Remove"
        onConfirm={async () => {
          await remove.mutateAsync(detail.workout.id);
          onRemoved();
        }}
      >
        This cannot be undone.
      </ConfirmDialog>
    </>
  );
}

/**
The server answers 404 for a session this reader is not sent, as for one
that is gone: either way there is nothing here to show.
*/
function isNotSent(error: Error | null): boolean {
  return error instanceof ApiError && error.status === 404;
}

/**
One session full screen: a run's distance, time, pace and miles, or a
lift's sets, and its note. A parent can change its name and note or remove it.
*/
export function WorkoutSheet({ subject, onClose }: SheetProperties) {
  const id = subject === undefined || subject === '' ? undefined : Number(subject);
  const workout = useWorkout(Number.isSafeInteger(id) ? id : undefined);
  const canChange = useShouldShowParentButtons();
  const detail = workout.data;
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title={detail ? workoutName(detail.workout) : 'Workout'}
      {...(detail && canChange && { actions: <Actions detail={detail} onRemoved={onClose} /> })}
    >
      {isNotSent(workout.error) ? (
        <Notice kind="not-shown" title="Not shown here" />
      ) : (
        <QueryState query={workout} errorTitle="Could not load the workout">
          {(data) => (
            <Stack gap="lg">
              <Group gap="sm">
                <Text tone="quiet">{weekdayShortDay(data.workout.day)}</Text>
                {data.workout.isFromStrava ? <Badge tone="plain">From Strava</Badge> : null}
              </Group>
              <Body detail={data} />
              {data.workout.note === '' ? null : (
                <Stack gap="xs">
                  <SectionHeader title="Note" />
                  <Text>{data.workout.note}</Text>
                </Stack>
              )}
            </Stack>
          )}
        </QueryState>
      )}
    </Sheet>
  );
}
