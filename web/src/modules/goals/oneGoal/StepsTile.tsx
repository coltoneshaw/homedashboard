import { Box, Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { IconCheck, IconPlus } from '@tabler/icons-react';
import { countOf } from '@/lib/words';
import type { GoalDetail, GoalEntry, GoalStep, GoalTrack } from '@/lib/wire';
import { daysBetween, shortDay } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { BigNumber, Button, Icon, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalEntries } from '../api/useGoalEntries';
import { useTickGoalStep } from '../api/useTickGoalStep';
import { FitList } from './FitList';
import { OneGoal } from './OneGoal';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

/**
The step to do now: the one the goal asks for, else the first not done that is not a gate.
*/
function nowOf(goal: GoalDetail): GoalStep | undefined {
  const asked = goal.tracks.find((track) => track.ask?.stepId !== undefined)?.ask?.stepId;
  return (
    goal.steps.find((step) => step.id === asked && !step.isDone) ??
    goal.steps.find((step) => !step.isDone && !step.isGate)
  );
}

interface StepsViewProperties {
  goal: GoalDetail;
  size: TileSize;
  today: string;
  /**
  When each step was done, by step.
  */
  doneOn?: ReadonlyMap<number, string>;
  /**
  Ticks the step to do now. Left out, there is no button.
  */
  onTick?: (step: GoalStep) => void;
  /**
  True while a tick is on its way: the button waits.
  */
  isBusy?: boolean;
}

/**
Which step of how many, as a thin strip, the one to do now and its tick; with room every step by name with when it was done.
*/
export function StepsView({
  goal,
  size,
  today,
  doneOn,
  onTick,
  isBusy = false,
}: StepsViewProperties) {
  const steps = goal.steps.filter((step) => !step.isGate);
  const done = steps.filter((step) => step.isDone).length;
  const current = nowOf(goal);
  const after = current
    ? steps.find(
        (step) => !step.isDone && step.id !== current.id && step.sortOrder > current.sortOrder,
      )
    : undefined;
  const stateOf = (step: GoalStep) => {
    if (step.isDone) return 'done';
    return step.id === current?.id ? 'now' : 'open';
  };
  const days = daysBetween(goal.startOn, today);
  const pace = done > 0 && days > 0 ? Math.max(1, Math.round(days / done / 7)) : undefined;
  const started = `Started ${shortDay(goal.startOn)}${pace === undefined ? '' : ` · about ${countOf(pace, 'week')} a step`}`;
  const tick =
    current && onTick ? (
      <Button
        kind="family"
        size="sm"
        leftSection={<Icon of={IconPlus} />}
        loading={isBusy}
        onClick={() => {
          onTick(current);
        }}
      >
        Tick
      </Button>
    ) : null;
  const strip = (
    <Box component="ol" className={pick(classes, 'strip')} aria-label="Steps">
      {steps.map((step) => (
        <li
          key={step.id}
          data-state={stateOf(step)}
          aria-label={`${step.title}, ${stateOf(step)}`}
        />
      ))}
    </Box>
  );
  const figure = <BigNumber big={String(done)} small={`of ${String(steps.length)} steps`} />;
  const mark = (step: GoalStep, index: number) =>
    step.isDone ? (
      <Icon of={IconCheck} tone="active" />
    ) : (
      <Text kind="strong" component="span">
        {String(index + 1)}
      </Text>
    );
  const wide = (
    <Box className={pick(classes, 'body')}>
      <Group justify="space-between" align="flex-end" wrap="wrap" gap="sm">
        {figure}
        <Text size="sm" tone="quiet">
          {started}
        </Text>
      </Group>
      {strip}
      <FitList label="Every step">
        {steps.map((step, index) => (
          <li key={step.id}>
            <Group gap="sm" wrap="nowrap" miw={0}>
              {mark(step, index)}
              <Text kind="strong">{step.title}</Text>
            </Group>
            {step.id === current?.id ? tick : null}
            {step.id !== current?.id && step.isDone && doneOn?.get(step.id) ? (
              <Text size="sm" tone="quiet">{`Done ${shortDay(doneOn.get(step.id) ?? '')}`}</Text>
            ) : null}
          </li>
        ))}
      </FitList>
    </Box>
  );
  const bodies: Partial<Record<TileSize, ReactNode>> = {
    '1x1': (
      <Box className={pick(classes, 'body')}>
        {figure}
        {strip}
        <Stack gap={0}>
          <Text size="sm" tone="quiet">
            {current ? 'Now' : 'All done'}
          </Text>
          {current ? <Text kind="strong">{current.title}</Text> : null}
        </Stack>
        <Group justify="space-between" wrap="nowrap" gap="sm">
          {after ? <Text size="sm">{`Then: ${after.title.toLowerCase()}`}</Text> : <span />}
          {tick}
        </Group>
      </Box>
    ),
    '2x1': (
      <Box className={pick(classes, 'body')}>
        {figure}
        <Box component="ol" className={pick(classes, 'steps')} aria-label="Every step">
          {steps.slice(0, 6).map((step, index) => (
            <li key={step.id}>
              <Stack gap="xs">
                <Group gap="xs" wrap="nowrap">
                  {mark(step, index)}
                </Group>
                <Text kind="strong" size="sm">
                  {step.title}
                </Text>
                {step.isDone && doneOn?.get(step.id) ? (
                  <Text size="sm" tone="quiet">
                    {shortDay(doneOn.get(step.id) ?? '')}
                  </Text>
                ) : null}
              </Stack>
            </li>
          ))}
        </Box>
        <Group justify="space-between" wrap="nowrap" gap="sm">
          <Text size="sm">{started}</Text>
          {tick}
        </Group>
      </Box>
    ),
  };
  return (
    <WidgetTile label="Steps" title={`Steps of ${goal.title}`}>
      {bodies[size] ?? wide}
    </WidgetTile>
  );
}

/**
The days steps were ticked, from what was logged.
*/
function doneOnOf(entries: readonly GoalEntry[]): ReadonlyMap<number, string> {
  return new Map(
    entries.flatMap((entry) =>
      entry.stepId === undefined || entry.isVoided ? [] : [[entry.stepId, entry.on] as const],
    ),
  );
}

function Loaded({
  goal,
  track,
  size,
  isArranging,
}: {
  goal: GoalDetail;
  track: GoalTrack;
  size: TileSize;
  isArranging: boolean;
}) {
  const { today } = useNow();
  const tick = useTickGoalStep();
  const entries = useGoalEntries(size === '1x1' ? undefined : goal.id);
  return (
    <StepsView
      goal={goal}
      size={size}
      today={today}
      isBusy={tick.isPending}
      doneOn={doneOnOf(entries.data?.entries ?? [])}
      {...(!isArranging && track.can.canLog
        ? {
            onTick: (step: GoalStep) => {
              if (tick.isPending) return;
              tick.mutate({ id: goal.id, stepId: step.id, isDone: true });
            },
          }
        : {})}
    />
  );
}

/**
The steps of a plan, on a board.
*/
export function StepsTile(properties: WidgetProperties<OneGoalSettings>) {
  return (
    <OneGoal {...properties}>
      {({ goal, track, isArranging }) => (
        <Loaded goal={goal} track={track} size={properties.size} isArranging={isArranging} />
      )}
    </OneGoal>
  );
}
