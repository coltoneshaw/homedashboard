import { Accordion, Group, NativeSelect, Stack, Switch } from '@mantine/core';
import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { addDays, dayOf, longDay, timeWords } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { LogEntry, LogStep } from '@/lib/wire';
import { useAdminPeople } from '@/shared/admin';
import { useNow, useRegistry } from '@/shared/board';
import { Badge, Button, DataTable, Panel, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useLogs } from './useLogs';
import type { LogFilter } from './useLogs';

const PAGE = 50;
const MOST = 500;

const results = [
  { value: '', label: 'Worked or failed' },
  { value: 'failed', label: 'Only what failed' },
  { value: 'ok', label: 'Only what worked' },
] as const;

/**
How long something took, in the unit that reads best.
*/
function tookWords(milliseconds: number): string {
  return milliseconds < 1000
    ? `${String(milliseconds)} ms`
    : `${(milliseconds / 1000).toFixed(1)} s`;
}

function dayWords(day: Day, today: Day): string {
  if (day === today) return 'Today';
  if (day === addDays(today, -1)) return 'Yesterday';
  return longDay(day);
}

/**
The line under an entry's title: how it went if that was said, otherwise
what it brought.
*/
function summaryOf(entry: LogEntry): string {
  const parts = entry.detail === '' ? entry.facts.map((fact) => `${fact.label} ${fact.value}`) : [];
  const calls = entry.steps.length;
  return [
    entry.detail,
    ...parts,
    calls === 0 ? '' : `${String(calls)} ${calls === 1 ? 'call' : 'calls'}`,
    tookWords(entry.tookMs),
  ]
    .filter((part) => part !== '')
    .join(' · ');
}

/**
One entry opened up: everything it said about itself, and each call it made
with how that call was answered.
*/
function Opened({ entry, who }: { entry: LogEntry; who: string }) {
  const facts = [
    ...entry.facts,
    ...(who === '' ? [] : [{ label: 'As', value: who }]),
    { label: 'Took', value: tookWords(entry.tookMs) },
    { label: 'From', value: entry.moduleName },
  ];
  return (
    <Stack gap="md">
      <Group gap="xl" role="list" aria-label="What it said">
        {facts.map((fact) => (
          <Stack key={fact.label} gap={0} role="listitem">
            <Text kind="label">{fact.label}</Text>
            <Text>{fact.value}</Text>
          </Stack>
        ))}
      </Group>
      {entry.steps.length > 0 ? (
        <DataTable<LogStep>
          rows={entry.steps}
          rowKey={(step) => `${String(entry.steps.indexOf(step))} ${step.label}`}
          minWidth={560}
          isPlain
          columns={[
            { header: 'Call', cell: (step) => step.label, isRowHeader: true },
            {
              header: 'Answer',
              cell: (step) =>
                step.result === '' ? null : (
                  <Badge tone={step.isOk ? 'good' : 'urgent'} size="sm">
                    {step.result}
                  </Badge>
                ),
            },
            { header: 'Took', cell: (step) => (step.result === '' ? '' : tookWords(step.tookMs)) },
            { header: 'It said', cell: (step) => step.note },
          ]}
        />
      ) : (
        <Text tone="quiet">It made no calls.</Text>
      )}
    </Stack>
  );
}

/**
Admin, Logs: what the dashboard did on its own, newest first and a day at a
time. Each line opens to the calls behind it. Routine entries (it worked and
nothing changed) stay out until asked for. What it is narrowed to is in the
address, so a link can open it already narrowed.
*/
export function LogsAdmin() {
  const [parameters, setParameters] = useSearchParams();
  const [limit, setLimit] = useState(PAGE);
  const { modules } = useRegistry();
  const people = useAdminPeople();
  const { timezone, today } = useNow();
  const moduleId = parameters.get('from') ?? '';
  const subject = parameters.get('about') ?? '';
  const result = results.find((each) => each.value === parameters.get('result'))?.value ?? '';
  const isRoutineShown = parameters.get('routine') === 'yes';
  const filter: LogFilter = {
    limit,
    ...(moduleId !== '' && { module: moduleId }),
    ...(subject !== '' && { subject }),
    ...(result !== '' && { result }),
    ...(isRoutineShown && { routine: true }),
  };
  const log = useLogs(filter);
  const narrow = (name: string, value: string) => {
    const next = new URLSearchParams(parameters);
    if (value === '') next.delete(name);
    else next.set(name, value);
    setParameters(next, { replace: true });
    setLimit(PAGE);
  };
  const isNarrowed = moduleId !== '' || subject !== '' || result !== '';
  const whoOf = (entry: LogEntry) =>
    people.find((person) => person.id === String(entry.personId ?? ''))?.name ?? '';
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Logs</Title>
        <Text tone="quiet">
          What the dashboard did on its own: each time it read an outside service, how that went,
          and the calls it made. Two weeks are kept.
        </Text>
      </Stack>
      <Group gap="md" align="flex-end">
        <NativeSelect
          label="From"
          value={moduleId}
          data={[
            { value: '', label: 'Every part' },
            ...modules.map((each) => ({ value: each.id, label: each.name })),
          ]}
          onChange={(event) => {
            narrow('from', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Result"
          value={result}
          data={[...results]}
          onChange={(event) => {
            narrow('result', event.currentTarget.value);
          }}
        />
        <Switch
          label="Show routine runs"
          description="The ones that worked and changed nothing."
          checked={isRoutineShown}
          onChange={(event) => {
            narrow('routine', event.currentTarget.checked ? 'yes' : '');
          }}
        />
        {isNarrowed ? (
          <Button
            kind="bare"
            onClick={() => {
              setParameters(isRoutineShown ? { routine: 'yes' } : {}, { replace: true });
              setLimit(PAGE);
            }}
          >
            {subject === '' ? 'Show everything' : `Showing only ${subject}. Show everything`}
          </Button>
        ) : null}
      </Group>
      <QueryState query={log} errorTitle="Could not load the logs">
        {(list) => {
          const days = [...new Set(list.entries.map((entry) => dayOf(entry.startedAt, timezone)))];
          if (list.entries.length === 0) {
            return (
              <Panel kind="outlined" p="lg">
                <Text tone="quiet">
                  {isNarrowed || !isRoutineShown
                    ? 'Nothing to show. Routine runs are hidden until you ask for them.'
                    : 'Nothing has been recorded yet.'}
                </Text>
              </Panel>
            );
          }
          return (
            <Stack gap="lg">
              {days.map((day) => (
                <Stack key={day} gap="xs" component="section" aria-label={dayWords(day, today)}>
                  <Text kind="label">{dayWords(day, today)}</Text>
                  <Accordion variant="separated" multiple>
                    {list.entries
                      .filter((entry) => dayOf(entry.startedAt, timezone) === day)
                      .map((entry) => (
                        <Accordion.Item key={entry.id} value={String(entry.id)}>
                          <Accordion.Control>
                            <Group gap="md" wrap="nowrap" align="flex-start">
                              <Text size="sm" tone="quiet" miw={96}>
                                {timeWords(entry.startedAt, timezone)}
                              </Text>
                              <Badge tone={entry.isOk ? 'good' : 'urgent'} size="sm">
                                {entry.isOk ? 'Worked' : 'Failed'}
                              </Badge>
                              <Stack gap={0} flex={1}>
                                <Text kind="strong">
                                  {entry.title}
                                  {whoOf(entry) === '' ? '' : ` as ${whoOf(entry)}`}
                                </Text>
                                <Text size="sm" tone="quiet">
                                  {summaryOf(entry)}
                                </Text>
                              </Stack>
                            </Group>
                          </Accordion.Control>
                          <Accordion.Panel>
                            <Opened entry={entry} who={whoOf(entry)} />
                          </Accordion.Panel>
                        </Accordion.Item>
                      ))}
                  </Accordion>
                </Stack>
              ))}
              {list.hasMore && limit < MOST ? (
                <Group justify="center">
                  <Button
                    kind="quiet"
                    onClick={() => {
                      setLimit(Math.min(limit + PAGE, MOST));
                    }}
                  >
                    Show older
                  </Button>
                </Group>
              ) : null}
            </Stack>
          );
        }}
      </QueryState>
    </Stack>
  );
}
