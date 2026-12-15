import { Group, SimpleGrid, Stack, Textarea, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { SyntheticEvent } from 'react';
import { Button, Callout, Text, Title } from '@/shared/ds';
import { useYearWords } from './yearStore';

const pillarLabels = ['First pillar', 'Second pillar', 'Third pillar'] as const;

/**
Admin, Our year: the year's word, statement, guiding question and three pillars.
*/
export function YearAdmin() {
  const [year, setYear] = useYearWords();
  const [draft, setDraft] = useState(year);
  const [hasTried, setHasTried] = useState(false);
  const [isSaved, setIsSaved] = useState(false);

  const change = (changes: Partial<typeof draft>) => {
    setIsSaved(false);
    setDraft({ ...draft, ...changes });
  };
  const missing = (words: string, label: string) =>
    hasTried && words.trim() === '' ? `${label} is needed` : undefined;
  const isComplete = [draft.word, draft.statement, draft.question, ...draft.pillars].every(
    (words) => words.trim() !== '',
  );

  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    setHasTried(true);
    if (!isComplete) return;
    setYear(draft);
    setIsSaved(true);
  };

  return (
    <Stack gap="md" maw={720}>
      <Stack gap={0}>
        <Title order={2}>Our year</Title>
        <Text tone="quiet">The words at the top of Goals. Every goal sits under one pillar.</Text>
      </Stack>
      <form noValidate onSubmit={submit}>
        <Stack gap="md">
          <TextInput
            label="The year’s word"
            required
            value={draft.word}
            error={missing(draft.word, 'The word')}
            onChange={(event) => {
              change({ word: event.currentTarget.value });
            }}
          />
          <Textarea
            label="Statement"
            description="One or two sentences on what the year is for."
            required
            autosize
            minRows={2}
            value={draft.statement}
            error={missing(draft.statement, 'The statement')}
            onChange={(event) => {
              change({ statement: event.currentTarget.value });
            }}
          />
          <TextInput
            label="Guiding question"
            description="What the family asks before saying yes to something."
            required
            value={draft.question}
            error={missing(draft.question, 'The question')}
            onChange={(event) => {
              change({ question: event.currentTarget.value });
            }}
          />
          <SimpleGrid cols={{ base: 1, sm: 3 }}>
            {pillarLabels.map((label, index) => (
              <TextInput
                key={label}
                label={label}
                required
                value={draft.pillars[index]}
                error={missing(draft.pillars[index] ?? '', 'A pillar')}
                onChange={(event) => {
                  const [first, second, third] = draft.pillars;
                  const next = [first, second, third] as [string, string, string];
                  next[index] = event.currentTarget.value;
                  change({ pillars: next });
                }}
              />
            ))}
          </SimpleGrid>
          {isSaved && <Callout kind="success" title="Saved" />}
          <Group>
            <Button type="submit">Save our year</Button>
          </Group>
        </Stack>
      </form>
    </Stack>
  );
}
