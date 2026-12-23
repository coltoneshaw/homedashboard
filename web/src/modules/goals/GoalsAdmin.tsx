import { Group } from '@mantine/core';
import { useState } from 'react';
import { CrudAdmin, PersonCell, useAdminPeople } from '@/shared/admin';
import { useNow } from '@/shared/board';
import { Badge, Callout } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { Goal, GoalChange, GoalContainer, GoalNew, GoalType } from '@/lib/wire';
import { useChangeGoal } from './api/useChangeGoal';
import { useEveryGoal } from './api/useEveryGoal';
import { useGoalContainers } from './api/useGoalContainers';
import { useGoalTypes } from './api/useGoalTypes';
import { useMakeGoal } from './api/useMakeGoal';
import { isSameList, whoProblem } from './forms/goalDraft';

interface GoalRow {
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
  /**
  The goal type's key. Chosen when the goal is made.
  */
  kind: string;
  /**
  What it adds up to, as typed. Asked when the goal is made, for a count or a level.
  */
  target: string;
  status: 'open' | 'closed';
  outcome: 'reached' | 'missed' | 'dropped';
  due: string;
  why: string;
}

type Frame = GoalNew['frame'];
const frames: readonly Frame[] = ['by_date', 'year', 'repeating', 'open'];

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
    id: String(goal.id),
    title: goal.title,
    container: String(goal.containerId),
    owners: goal.ownerIds,
    supporters: goal.supportIds,
    audience: goal.audience,
    kind: goal.typeKey,
    target: '',
    status: goal.state === 'closed' ? 'closed' : 'open',
    outcome: outcomeOf(goal),
    due: goal.dueOn ?? '',
    why: '',
  };
}

function isNumber(type: GoalType | undefined) {
  return type?.shape === 'total' || type?.shape === 'level';
}

function newGoalOf(row: GoalRow, types: readonly GoalType[], today: string): GoalNew {
  const type = types.find((each) => each.key === row.kind);
  const due = row.due.trim();
  const frame =
    frames.find((each) => each === 'by_date' && due !== '' && type?.frames.includes(each)) ??
    frames.find((each) => each === 'year' && type?.frames.includes(each)) ??
    frames.find((each) => type?.frames.includes(each)) ??
    'open';
  const why = row.why.trim();
  return {
    containerId: Number(row.container),
    title: row.title.trim(),
    typeKey: row.kind,
    frame,
    startOn: today,
    audience: row.owners.length === 0 ? 'household' : 'people',
    tracking: 'shared',
    ownerIds: [...row.owners],
    supportIds: [...row.supporters],
    ...(isNumber(type) && { targetMilli: Math.round(Number(row.target) * 1000) }),
    ...(due !== '' && { dueOn: due }),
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

function wayOf(container: GoalContainer) {
  const names = container.path.slice(1).map((part) => part.name);
  return names.length === 0 ? container.name : names.join(' / ');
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

  const typeList = types.data?.types ?? [];
  const choices = (containers.data?.containers ?? []).map((each) => ({
    value: String(each.id),
    label: wayOf(each),
  }));
  const [problem, setProblem] = useState<string | undefined>(undefined);
  const refusal = problem ?? make.error?.message ?? change.error?.message;
  const typeAt = (row: GoalRow) => typeList.find((each) => each.key === row.kind);
  const containerName = (row: GoalRow) =>
    choices.find((each) => each.value === row.container)?.label ?? '';

  return (
    <QueryState query={live} errorTitle="Could not load the goals">
      {() => (
        <CrudAdmin
          title="Goals"
          about="Every goal you can open. A goal made here is a count, a level or a date; the Goals page has the rest."
          addLabel="Add goal"
          rows={goals.map((goal) => rowOf(goal))}
          blank={{
            id: '',
            title: '',
            container: choices[0]?.value ?? '',
            owners: [],
            supporters: [],
            audience: 'people' as const,
            kind: typeList[0]?.key ?? '',
            target: '',
            status: 'open',
            outcome: 'reached',
            due: '',
            why: '',
          }}
          nameOf={(row) => row.title}
          columns={[
            { header: 'Goal', cell: (row) => row.title },
            { header: 'Pillar', cell: containerName },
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
            {
              kind: 'text',
              key: 'target',
              label: 'Target',
              description: 'A number, like 12',
              isRequired: true,
              pattern: /^\d+(\.\d+)?$/,
              patternError: 'Write a number, like 12',
              isShown: (draft) => draft.id === '' && isNumber(typeAt(draft)),
            },
            { kind: 'select', key: 'container', label: 'Pillar', options: choices },
            {
              kind: 'people',
              key: 'owners',
              label: 'Whose',
              description: 'Leave empty for the whole family.',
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
              description: 'Who cheers it on.',
              people: people.map((person) => ({
                id: Number(person.id),
                name: person.name,
                color: person.color,
              })),
              isShown: (draft) => draft.id === '' || draft.audience === 'people',
            },
            { kind: 'date', key: 'due', label: 'By when' },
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
          onAdd={(row) => {
            change.reset();
            make.mutate(newGoalOf(row, typeList, now.today));
          }}
          onSave={(row) => {
            const goal = goals.find((each) => String(each.id) === row.id);
            make.reset();
            if (!goal) return;
            const refused = whoProblem(row.owners, row.supporters, goal.audience === 'people');
            if (refused) {
              setProblem(refused);
              return;
            }
            setProblem(undefined);
            change.mutate({ id: goal.id, change: changeOf(row, goal) });
          }}
        >
          {refusal ? (
            <Callout kind="error" title="That did not save">
              {refusal}
            </Callout>
          ) : null}
        </CrudAdmin>
      )}
    </QueryState>
  );
}
