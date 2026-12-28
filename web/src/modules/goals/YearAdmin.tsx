import { Stack } from '@mantine/core';
import { useState } from 'react';
import { Callout, Form, Title } from '@/shared/ds';
import { AdminColumns, SectionHeader } from '@/shared/admin';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { GoalContainer } from '@/lib/wire';
import { useChangeGoalContainer, wholeContainer } from './api/useChangeGoalContainer';
import { useGoalContainers } from './api/useGoalContainers';
import { AddPart, PutAwayParts } from './PutAwayParts';
import { yearOf } from './yearContainers';

interface Draft {
  id: string;
  word: string;
  statement: string;
  question: string;
}

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'word', label: 'Word', isRequired: true },
  { kind: 'textarea', key: 'statement', label: 'What the year is for', isRequired: true },
  {
    kind: 'text',
    key: 'question',
    label: 'Question we ask',
    isRequired: true,
    pattern: /^[\s\S]{1,200}$/,
    patternError: 'Keep it to 200 letters',
  },
];

function YearForm({ year }: { year: GoalContainer }) {
  const [draft, setDraft] = useState<Draft>(() => ({
    id: String(year.id),
    word: year.name,
    statement: year.note,
    question: year.question,
  }));
  const saving = useChangeGoalContainer();

  return (
    <Form
      fields={fields}
      value={draft}
      onChange={(next) => {
        saving.reset();
        setDraft(next);
      }}
      submitLabel="Save"
      isBusy={saving.isPending}
      error={saving.error?.message}
      onSubmit={(done) => {
        saving.mutate({
          id: year.id,
          change: wholeContainer(year, {
            name: done.word,
            note: done.statement,
            question: done.question,
          }),
        });
      }}
    >
      {saving.isSuccess && <Callout kind="success" title="Saved" />}
    </Form>
  );
}

/**
Admin, Our year: what is on the wall under Goals as one tree, with adding and taking off in
place, and the year's own words beside it.
*/
export function YearAdmin() {
  const containers = useGoalContainers();
  return (
    <Stack gap="md">
      <SectionHeader
        title="Our year"
        action={
          <QueryState query={containers} errorTitle="Could not load the year">
            {(list) => <AddPart list={list} />}
          </QueryState>
        }
      />
      <AdminColumns
        aside={
          <QueryState query={containers} errorTitle="Could not load the year">
            {(list) => {
              const { year } = yearOf(list);
              return year === undefined ? null : (
                <>
                  <Title order={3}>The year</Title>
                  <YearForm year={year} />
                </>
              );
            }}
          </QueryState>
        }
      >
        <PutAwayParts />
      </AdminColumns>
    </Stack>
  );
}
