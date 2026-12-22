import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { useFamily, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Button, Text } from '@/shared/ds';
import { displayOf } from './goalDisplay';
import { GOAL_SHEET } from './goalsBoard';
import { pillars } from './goalsFixtures';
import { logLabel, useGoals } from './goalsStore';
import { GoalTileSettings } from './GoalTileSettings';
import { GoalForm } from './parts/GoalForm';
import { goalStanding } from './parts/goalProgress';
import { GoalSheet } from './parts/GoalSheet';
import { GoalStatus } from './parts/GoalStatus';
import { wireDisplay, wireOf } from './sampleWire';

/**
One goal full screen, opened from its tile on any board: where it stands,
logging, its settings, and editing or removing it. An overarching goal
lists the goals under it, each a tap away.
*/
export function GoalSheetView({ subject, onClose }: SheetProperties) {
  const { people: family } = useFamily();
  const { goals, links, linkOf, update, remove, log } = useGoals();
  const { open: openSheet } = useOpenSheet();
  const [isEditing, setIsEditing] = useState(false);
  const open = goals.find((goal) => goal.id === subject);
  const link = linkOf(open?.linkId);
  const label = open && !link ? logLabel(open.progress) : undefined;
  const group = open ? goals.find((goal) => goal.id === open.parentId)?.title : undefined;
  const under = open ? goals.filter((goal) => goal.parentId === open.id) : [];
  return (
    <>
      <GoalSheet
        {...(open
          ? {
              goal: {
                goal: wireOf(open).goal,
                track: wireOf(open).track,
                owners: family.filter((person) => open.ownerIds.includes(person.id)),
                display: wireDisplay(displayOf(open)),
                ...(open.why && { why: open.why }),
                ...(open.due && { due: open.due }),
                ...(open.history && { history: open.history }),
                log: open.log,
                ...(group !== undefined && { group }),
                ...(link && { follows: link }),
              },
              settings: <GoalTileSettings goal={open} />,
            }
          : {})}
        {...(open?.progress.kind === 'group'
          ? {
              parts: (
                <Stack gap="sm">
                  {under
                    .filter((goal) => goal.isParentsOnly !== true)
                    .map((goal) => (
                      <Group key={goal.id} justify="space-between" wrap="nowrap" gap="sm">
                        <Stack gap={0}>
                          <Text kind="strong" lineClamp={1}>
                            {goal.title}
                          </Text>
                          <Text size="sm" tone="quiet">
                            {goalStanding(goal.progress)}
                          </Text>
                        </Stack>
                        <Group gap="xs" wrap="nowrap">
                          <GoalStatus track={wireOf(goal).track} />
                          <Button
                            kind="quiet"
                            size="compact-md"
                            aria-label={`Open ${goal.title} from the group`}
                            onClick={() => {
                              openSheet(GOAL_SHEET, goal.id);
                            }}
                          >
                            Open
                          </Button>
                        </Group>
                      </Group>
                    ))}
                  {under.length === 0 ? (
                    <Text tone="quiet">
                      Nothing sits under this yet. Open a goal and choose this one under &quot;Sits
                      under&quot;.
                    </Text>
                  ) : null}
                </Stack>
              ),
            }
          : {})}
        {...(label === undefined ? {} : { logLabel: label })}
        onLog={() => {
          if (open) log(open.id);
        }}
        onEdit={() => {
          setIsEditing(true);
        }}
        onRemove={() => {
          if (open) remove(open.id);
          onClose();
        }}
        onClose={onClose}
      />

      <GoalForm
        isOpen={isEditing && open !== undefined}
        onClose={() => {
          setIsEditing(false);
        }}
        people={family}
        pillars={pillars}
        links={links}
        {...(open ? { editing: open } : {})}
        onSave={({ title, pillar, ownerIds, status, due, why }) => {
          if (open) {
            update(open.id, {
              title,
              pillar,
              ownerIds,
              status,
              ...(due && { due }),
              ...(why && { why }),
            });
          }
          setIsEditing(false);
        }}
      />
    </>
  );
}
