import { Badge, Group } from '@mantine/core';
import type { Goal } from '@/features/goals/goalsFixtures';
import { useGoals } from '@/features/goals/goalsStore';
import { startingProgress } from '@/features/goals/newGoal';
import { samplePeople } from '@/shared/ds';
import type { GoalStatusName } from '@/shared/ds';
import { useAdmin } from './adminStore';
import { CrudAdmin, PersonCell } from './CrudAdmin';

interface GoalRow {
  id: string;
  title: string;
  pillar: string;
  /**
  Owner ids joined with commas; empty for the whole family.
  */
  owners: string;
  status: string;
  due: string;
  why: string;
}

const statuses: readonly { value: GoalStatusName; label: string }[] = [
  { value: 'on-track', label: 'On track' },
  { value: 'push', label: 'Needs a push' },
  { value: 'behind', label: 'Behind' },
  { value: 'done', label: 'Done' },
];

function ownersOf(row: GoalRow) {
  return samplePeople.filter((person) => row.owners.split(',').includes(String(person.id)));
}

function toRow(goal: Goal): GoalRow {
  return {
    id: goal.id,
    title: goal.title,
    pillar: goal.pillar,
    owners: goal.ownerIds.join(','),
    status: goal.status,
    due: goal.due ?? '',
    why: goal.why ?? '',
  };
}

function fromRow(row: GoalRow) {
  return {
    title: row.title.trim(),
    pillar: row.pillar,
    ownerIds: ownersOf(row).map((person) => person.id),
    status: statuses.find((status) => status.value === row.status)?.value ?? 'on-track',
    due: row.due.trim(),
    why: row.why.trim(),
  };
}

/**
Admin, Goals: every goal on the wall. It edits the same goals the wall shows.
*/
export function GoalsAdmin() {
  const { goals, add, update, remove } = useGoals();
  const [year] = useAdmin('year');
  const rows = goals.map((goal) => toRow(goal));

  // Whoever already shares a goal stays a choice, so editing never drops an owner.
  const shared = [...new Set(rows.map((row) => row.owners))].filter((owners) =>
    owners.includes(','),
  );
  const ownerChoices = [
    { value: '', label: 'Whole family' },
    ...samplePeople.map((person) => ({ value: String(person.id), label: person.name })),
    ...shared.map((owners) => ({
      value: owners,
      label: samplePeople
        .filter((person) => owners.split(',').includes(String(person.id)))
        .map((person) => person.name)
        .join(' and '),
    })),
  ];
  const pillarChoices = [...new Set([...year.pillars, ...rows.map((row) => row.pillar)])];
  const blank: GoalRow = {
    id: '',
    title: '',
    pillar: year.pillars[0],
    owners: '',
    status: 'on-track',
    due: '',
    why: '',
  };

  return (
    <CrudAdmin
      title="Goals"
      about="The goals on the wall. A goal added here starts as a count to ten; the wall’s own form has the other kinds."
      addLabel="Add a goal"
      rows={rows}
      blank={blank}
      nameOf={(row) => row.title}
      columns={[
        { header: 'Goal', cell: (row) => row.title },
        { header: 'Pillar', cell: (row) => row.pillar },
        {
          header: 'Whose',
          cell: (row) => {
            const owners = ownersOf(row);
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
          header: 'How it is going',
          cell: (row) => (
            <Badge variant="default">
              {statuses.find((status) => status.value === row.status)?.label}
            </Badge>
          ),
        },
        { header: 'By when', cell: (row) => row.due },
      ]}
      fields={[
        { kind: 'text', key: 'title', label: 'Goal', isRequired: true },
        { kind: 'select', key: 'pillar', label: 'Pillar', options: pillarChoices },
        { kind: 'select', key: 'owners', label: 'Whose', options: ownerChoices },
        { kind: 'select', key: 'status', label: 'How it is going', options: statuses },
        { kind: 'text', key: 'due', label: 'By when', description: 'Like "By June"' },
        { kind: 'textarea', key: 'why', label: 'Why it matters' },
      ]}
      onAdd={(row) => {
        const { due, why, ...goal } = fromRow(row);
        add({
          ...goal,
          ...(due && { due }),
          ...(why && { why }),
          progress: startingProgress({ kind: 'number', amount: 10, unit: 'times', per: 'week' }),
        });
      }}
      onSave={(row) => {
        update(row.id, fromRow(row));
      }}
      onRemove={remove}
    />
  );
}
