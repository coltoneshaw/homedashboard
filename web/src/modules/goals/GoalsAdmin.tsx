import { Group } from '@mantine/core';
import { CrudAdmin, PersonCell, useAdminPeople } from '@/shared/admin';
import { useNow, useOpenSheet } from '@/shared/board';
import { Badge, Text, TextLink } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { Goal, GoalChange, GoalNew, GoalType } from '@/lib/wire';
import { GOAL_SHEET } from './goalsBoard';
import { useChangeGoal } from './api/useChangeGoal';
import { useDeleteGoal } from './api/useDeleteGoal';
import { useEveryGoal } from './api/useEveryGoal';
import { useGoalContainers } from './api/useGoalContainers';
import { useGoalTypes } from './api/useGoalTypes';
import { useMakeGoal } from './api/useMakeGoal';
import { isSameList } from './forms/goalDraft';
import { pillarNames, pillarOptions } from './forms/pillars';
import { blankNewGoal, newGoalBody, newGoalFields, settle } from './forms/newGoal';
import type { NewGoalDraft } from './forms/newGoal';

interface GoalRow extends NewGoalDraft {
  id: string;
  title: string;
  /**
  The container's id, as the select holds it.
  */
  container: string;
  /**
  Who owns it; empty for the whole family. Chosen when the goal is made.
  */
  owners: readonly number[];
  /**
  Who cheers it on.
  */
  supporters: readonly number[];
  /**
  `household` goals have no owners to change.
  */
  audience: Goal['audience'];
  status: 'open' | 'closed';
  outcome: 'reached' | 'missed' | 'dropped';
  why: string;
}

const statuses = [
  { value: 'open', label: 'Open' },
  { value: 'closed', label: 'Closed' },
];
const outcomes = [
  { value: 'reached', label: 'Reached' },
  { value: 'missed', label: 'Missed' },
  { value: 'dropped', label: 'Dropped' },
];

function outcomeOf(goal: Goal): GoalRow['outcome'] {
  return goal.outcome === 'missed' || goal.outcome === 'dropped' ? goal.outcome : 'reached';
}

function rowOf(goal: Goal): GoalRow {
  return {
    ...blankNewGoal,
    isNew: false,
    // Admin does not change a target.
    hasTarget: false,
    id: String(goal.id),
    title: goal.title,
    container: String(goal.containerId),
    owners: goal.ownerIds,
    supporters: goal.supportIds,
    audience: goal.audience,
    kind: goal.typeKey,
    status: goal.state === 'closed' ? 'closed' : 'open',
    outcome: outcomeOf(goal),
    due: goal.dueOn ?? '',
    why: '',
  };
}

function newGoalOf(row: GoalRow, types: readonly GoalType[], today: string): GoalNew {
  const why = row.why.trim();
  return {
    containerId: Number(row.container),
    title: row.title.trim(),
    typeKey: row.kind,
    startOn: today,
    audience: row.owners.length === 0 ? 'household' : 'people',
    tracking: 'shared',
    ownerIds: [...row.owners],
    supportIds: [...row.supporters],
    ...newGoalBody(row, types),
    ...(why !== '' && { why }),
  };
}

function changeOf(row: GoalRow, goal: Goal): GoalChange {
  const due = row.due.trim();
  const why = row.why.trim();
  const isClosed = row.status === 'closed';
  const hasChangedEnding = isClosed && (goal.state !== 'closed' || row.outcome !== outcomeOf(goal));
  return {
    ...(row.title.trim() !== goal.title && { title: row.title.trim() }),
    ...(Number(row.container) !== goal.containerId && { containerId: Number(row.container) }),
    ...(due !== '' && due !== goal.dueOn && { dueOn: due }),
    ...(why !== '' && { why }),
    ...(goal.audience === 'people' &&
      !isSameList(row.owners, goal.ownerIds) && { ownerIds: [...row.owners] }),
    ...(goal.audience === 'people' &&
      !isSameList(row.supporters, goal.supportIds) && { supportIds: [...row.supporters] }),
    ...(hasChangedEnding && { state: 'closed' as const, outcome: row.outcome }),
    ...(!isClosed && goal.state === 'closed' && { state: 'active' as const }),
  };
}

function statusOf(goal: Goal) {
  if (goal.state === 'closed') return 'Closed';
  return goal.state === 'done' ? 'Done' : 'Open';
}

/**
Admin, Goals: every goal a parent may open, as the server keeps them. A goal
made here is a number or a date in a container; the wall's own form has the rest.
*/
export function GoalsAdmin() {
  const { live, goals } = useEveryGoal();
  const containers = useGoalContainers();
  const types = useGoalTypes();
  const people = useAdminPeople();
  const now = useNow();
  const make = useMakeGoal();
  const change = useChangeGoal();
  const remove = useDeleteGoal();
  const { open } = useOpenSheet();

  const typeList = types.data?.types ?? [];
  const containerList = containers.data?.containers ?? [];
  const choices = pillarOptions(containerList);
  const pillarOf = (row: GoalRow) => {
    const { name, parent } = pillarNames(
      containerList.find((each) => String(each.id) === row.container),
    );
    return (
      <>
        {name}
        {parent ? (
          <Text size="xs" tone="quiet">
            {parent}
          </Text>
        ) : null}
      </>
    );
  };

  return (
    <QueryState query={live} errorTitle="Could not load the goals">
      {() => (
        <CrudAdmin
          title="Goals"
          about="Every goal you can open."
          addLabel="Add goal"
          rows={goals.map((goal) => rowOf(goal))}
          blank={settle(
            {
              ...blankNewGoal,
              id: '',
              title: '',
              container: choices[0]?.value ?? '',
              owners: [],
              supporters: [],
              audience: 'people' as const,
              kind: typeList[0]?.key ?? '',
              status: 'open' as const,
              outcome: 'reached' as const,
              why: '',
            },
            typeList,
          )}
          settle={(row) => settle(row, typeList)}
          nameOf={(row) => row.title}
          columns={[
            {
              header: 'Goal',
              cell: (row) => {
                const goal = goals.find((each) => String(each.id) === row.id);
                return goal ? (
                  <TextLink
                    component="button"
                    type="button"
                    onClick={() => {
                      open(GOAL_SHEET, String(goal.seriesId));
                    }}
                  >
                    {row.title}
                  </TextLink>
                ) : (
                  row.title
                );
              },
            },
            { header: 'Pillar', cell: pillarOf },
            {
              header: 'Whose',
              cell: (row) => {
                const owners = people.filter((person) => row.owners.includes(Number(person.id)));
                return owners.length === 0 ? (
                  <PersonCell person={undefined} nobody="Whole family" />
                ) : (
                  <Group gap="sm" wrap="nowrap">
                    {owners.map((person) => (
                      <PersonCell key={person.id} person={person} nobody="" />
                    ))}
                  </Group>
                );
              },
            },
            {
              header: 'Status',
              cell: (row) => {
                const goal = goals.find((each) => String(each.id) === row.id);
                return <Badge tone="plain">{goal ? statusOf(goal) : ''}</Badge>;
              },
            },
            { header: 'By when', cell: (row) => (row.due === '' ? '' : shortDay(row.due)) },
          ]}
          fields={[
            { kind: 'text', key: 'title', label: 'Goal', isRequired: true },
            {
              kind: 'select',
              key: 'kind',
              label: 'Kind',
              options: typeList.map((type) => ({ value: type.key, label: type.label })),
              isShown: (draft) => draft.id === '',
            },
            ...newGoalFields<GoalRow>(typeList),
            { kind: 'select', key: 'container', label: 'Pillar', options: choices },
            {
              kind: 'people',
              key: 'owners',
              label: 'Whose',
              description: 'Leave empty for the whole family.',
              isRequired: (draft) => draft.id !== '',
              takesFrom: 'supporters',
              people: people.map((person) => ({
                id: Number(person.id),
                name: person.name,
                color: person.color,
              })),
              isShown: (draft) => draft.id === '' || draft.audience === 'people',
            },
            {
              kind: 'people',
              key: 'supporters',
              label: 'Helping',
              takesFrom: 'owners',
              people: people.map((person) => ({
                id: Number(person.id),
                name: person.name,
                color: person.color,
              })),
              isShown: (draft) => draft.id === '' || draft.audience === 'people',
            },
            { kind: 'date', key: 'due', label: 'By when', isShown: (draft) => draft.id !== '' },
            { kind: 'textarea', key: 'why', label: 'Why it matters' },
            {
              kind: 'select',
              key: 'status',
              label: 'Status',
              options: statuses,
              isShown: (draft) => draft.id !== '',
            },
            {
              kind: 'select',
              key: 'outcome',
              label: 'How it ended',
              options: outcomes,
              isShown: (draft) => draft.id !== '' && draft.status === 'closed',
            },
          ]}
          onAdd={(row) => make.mutateAsync(newGoalOf(row, typeList, now.today))}
          onSave={(row) => {
            const goal = goals.find((each) => String(each.id) === row.id);
            return goal
              ? change.mutateAsync({ id: goal.id, change: changeOf(row, goal) })
              : undefined;
          }}
          removeWord="Delete"
          onRemove={(id) => remove.mutateAsync(Number(id))}
        />
      )}
    </QueryState>
  );
}
