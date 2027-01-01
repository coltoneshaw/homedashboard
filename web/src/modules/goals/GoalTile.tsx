import { Stack } from '@mantine/core';
import { useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalDetail, GoalTrack } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { BigNumber, PaceBar, Text } from '@/shared/ds';
import { useGoalSeries } from './api/useGoalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { Fit } from './Fit';
import { GoalCardContent } from './parts/GoalCard';
import { GoalStatus } from './parts/GoalStatus';
import { glanceAlong, glanceFigure, glanceLine, isAsking } from './parts/glance';
import { trackOrBare } from './parts/trackOf';
import { ownersOf } from './parts/owners';

interface GoalTileViewProperties {
  goal: Goal;
  track: GoalTrack;
  /**
  Opens the goal full screen, where it is logged.
  */
  onOpen?: () => void;
}

/**
A goal at a glance, read from across the room: whose and its title, one big
figure, one thick bar of how far, and one line of what is next. Logging is in
the opened goal and under the dock's +. A short tile drops the bar first, then
the line, and never cuts a word.
*/
function GoalTileView({ goal, track, onOpen }: GoalTileViewProperties) {
  const { people } = useFamily();
  const owners = ownersOf(goal, people);
  const [only] = owners;
  const figure = glanceFigure(goal, track);
  const along = glanceAlong(goal, track);
  const line = glanceLine(goal, track);
  return (
    <WidgetTile
      label=""
      title={goal.title}
      {...(goal.audience === 'household' ? { hint: 'Family' } : {})}
      status={null}
    >
      {/* 4: the big figure, the bar and the line. 3: the same a size
          smaller, line too, so a laptop's shorter tile keeps its bar. 2: the big
          figure and the line. 1: the smaller figure alone. 0: the figure at
          its plain size, for a short tile whose title takes two lines. */}
      <Fit max={4}>
        {(level) => (
          <Stack gap="xs" flex="1 0 auto" miw={0} justify="space-between">
            <GoalCardContent
              title={goal.title}
              owners={owners}
              isRoomy={level !== 3 && level !== 0}
              {...(onOpen ? { onOpen } : {})}
              {...(isAsking(track) ? { aside: <GoalStatus track={track} /> } : {})}
            />
            <Stack gap="xs" miw={0}>
              {'big' in figure ? (
                <BigNumber
                  big={figure.big}
                  small={figure.small}
                  layout="beside"
                  isDisplay={level > 0}
                  isCompact={level === 3 || level <= 1}
                />
              ) : (
                <Text kind="strong" size="lg">
                  {figure.words}
                </Text>
              )}
              {along !== undefined && level >= 3 ? (
                <PaceBar
                  value={Math.round(along * 100)}
                  label={track.standing}
                  weight="band"
                  {...(only && owners.length === 1 ? { color: only.color } : {})}
                />
              ) : null}
              {line !== '' && level >= 2 ? (
                <Text size={level === 3 ? 'md' : 'lg'} tone="quiet">
                  {line}
                </Text>
              ) : null}
            </Stack>
          </Stack>
        )}
      </Fit>
    </WidgetTile>
  );
}

function Drawn({ goal }: { goal: GoalDetail }) {
  const frame = useFrame();
  const { open } = useOpenSheet();
  return (
    <GoalTileView
      goal={goal}
      track={trackOrBare(goal, undefined)}
      {...(frame?.isArranging
        ? {}
        : {
            onOpen: () => {
              open(GOAL_SHEET, String(goal.seriesId));
            },
          })}
    />
  );
}

/**
One goal on a board, read as its series so the tile carries on when the goal repeats. A tap opens it full screen.
*/
export function GoalTile({ settings }: WidgetProperties<{ seriesId: number }>) {
  const query = useGoalSeries(settings.seriesId > 0 ? settings.seriesId : undefined);
  return settings.seriesId <= 0 ? null : (
    <QueryState query={query}>{(goal) => <Drawn goal={goal} />}</QueryState>
  );
}
