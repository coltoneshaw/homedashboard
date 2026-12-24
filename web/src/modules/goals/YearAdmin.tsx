import { Stack } from '@mantine/core';
import { useState } from 'react';
import { Callout, Form, Text, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { GoalContainerList } from '@/lib/wire';
import { useGoalContainers } from './api/useGoalContainers';
import { useSaveYear } from './api/useSaveYear';
import { PutAwayParts } from './PutAwayParts';
import { yearOf } from './yearContainers';

interface Draft {
  id: string;
  word: string;
  statement: string;
  question: string;
  first: string;
  second: string;
  third: string;
}

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'word', label: 'The year’s word', isRequired: true },
  {
    kind: 'textarea',
    key: 'statement',
    label: 'Statement',
    description: 'One or two sentences on what the year is for.',
    isRequired: true,
  },
  {
    kind: 'text',
    key: 'question',
    label: 'Guiding question',
    description: 'What the family asks before saying yes to something.',
    isRequired: true,
    pattern: /^[\s\S]{1,200}$/,
    patternError: 'Keep it to 200 letters',
  },
  { kind: 'text', key: 'first', label: 'First pillar', isRequired: true },
  { kind: 'text', key: 'second', label: 'Second pillar', isRequired: true },
  { kind: 'text', key: 'third', label: 'Third pillar', isRequired: true },
];

function draftOf(list: GoalContainerList): Draft {
  const { year, pillars } = yearOf(list);
  return {
    id: '',
    word: year?.name ?? '',
    statement: year?.note ?? '',
    question: year?.question ?? '',
    first: pillars[0]?.name ?? '',
    second: pillars[1]?.name ?? '',
    third: pillars[2]?.name ?? '',
  };
}

function YearForm({ list }: { list: GoalContainerList }) {
  const { year, pillars } = yearOf(list);
  const [draft, setDraft] = useState(() => draftOf(list));
  const saving = useSaveYear(year, pillars);

  return (
    <Form
      fields={fields}
      value={draft}
      onChange={(next) => {
        saving.forget();
        setDraft(next);
      }}
      submitLabel="Save"
      isBusy={saving.isSaving}
      error={saving.error?.message}
      onSubmit={(done) => {
        void saving.send({
          word: done.word,
          statement: done.statement,
          question: done.question,
          pillars: [done.first, done.second, done.third],
        });
      }}
    >
      {saving.isSaved && <Callout kind="success" title="Saved" />}
    </Form>
  );
}

/**
Admin, Our year: the year's word, statement, guiding question and three pillars,
kept as the top goal container and the three under it.
*/
export function YearAdmin() {
  const containers = useGoalContainers();
  return (
    <Stack gap="md" maw={720}>
      <Stack gap={0}>
        <Title order={2}>Our year</Title>
        <Text tone="quiet">The words at the top of Goals. Every goal sits under one pillar.</Text>
      </Stack>
      <QueryState query={containers} errorTitle="Could not load the year">
        {(list) => <YearForm list={list} />}
      </QueryState>
      <PutAwayParts />
    </Stack>
  );
}
