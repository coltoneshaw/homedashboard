import { Group, NativeSelect, Stack } from '@mantine/core';
import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { whenWords } from '@/lib/dates';
import type { IntegrationRun } from '@/lib/wire';
import { useAdminPeople } from '@/shared/admin';
import { useNow } from '@/shared/board';
import { Badge, Button, DataTable, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { causeWords } from './integrationWords';
import { useFetchLog, useIntegrations } from './useIntegrations';
import type { FetchLogFilter } from './useIntegrations';

const PAGE = 50;
const MOST = 500;

const results = [
  { value: '', label: 'Worked or failed' },
  { value: 'failed', label: 'Failed' },
  { value: 'ok', label: 'Worked' },
] as const;

const causes = [
  { value: '', label: 'Any reason' },
  { value: 'timer', label: causeWords.timer },
  { value: 'manual', label: causeWords.manual },
  { value: 'check', label: causeWords.check },
] as const;

function oneOf<Value extends string>(
  options: readonly { value: Value | '' }[],
  typed: string | null,
): Value | undefined {
  const found = options.find((option) => option.value !== '' && option.value === typed);
  return found?.value === '' ? undefined : found?.value;
}

/**
How long an attempt took, in the unit that reads best.
*/
function tookWords(milliseconds: number): string {
  return milliseconds < 1000
    ? `${String(milliseconds)} ms`
    : `${(milliseconds / 1000).toFixed(1)} s`;
}

/**
Admin, Logs: every attempt to reach an outside system, newest first, and
narrowed to one service, one result or one reason. What it is narrowed to is
in the address, so a link can open it already narrowed.
*/
export function LogsAdmin() {
  const [parameters, setParameters] = useSearchParams();
  const [limit, setLimit] = useState(PAGE);
  const integrations = useIntegrations();
  const people = useAdminPeople();
  const { timezone } = useNow();
  const key = parameters.get('integration') ?? '';
  const result = oneOf(results, parameters.get('result'));
  const cause = oneOf(causes, parameters.get('why'));
  const filter: FetchLogFilter = {
    limit,
    ...(key !== '' && { key }),
    ...(result !== undefined && { result }),
    ...(cause !== undefined && { cause }),
  };
  const log = useFetchLog(filter);
  const narrow = (name: string, value: string) => {
    const next = new URLSearchParams(parameters);
    if (value === '') next.delete(name);
    else next.set(name, value);
    setParameters(next, { replace: true });
    setLimit(PAGE);
  };
  const services = (integrations.data?.integrations ?? []).filter(
    (each) => each.state !== 'planned',
  );
  const isNarrowed = key !== '' || result !== undefined || cause !== undefined;
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Logs</Title>
        <Text tone="quiet">
          Every time the dashboard reached for an outside service: when, why, and how it went. Two
          weeks are kept.
        </Text>
      </Stack>
      <Group gap="sm" align="flex-end">
        <NativeSelect
          label="Service"
          value={key}
          data={[
            { value: '', label: 'Every service' },
            ...services.map((each) => ({ value: each.key, label: each.name })),
          ]}
          onChange={(event) => {
            narrow('integration', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Result"
          value={result ?? ''}
          data={[...results]}
          onChange={(event) => {
            narrow('result', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Why"
          value={cause ?? ''}
          data={[...causes]}
          onChange={(event) => {
            narrow('why', event.currentTarget.value);
          }}
        />
        {isNarrowed ? (
          <Button
            kind="bare"
            onClick={() => {
              setParameters({}, { replace: true });
              setLimit(PAGE);
            }}
          >
            Show everything
          </Button>
        ) : null}
      </Group>
      <QueryState query={log} errorTitle="Could not load the logs">
        {(list) => (
          <Stack gap="sm">
            <DataTable<IntegrationRun>
              rows={list.runs}
              rowKey={(run) => run.id}
              minWidth={720}
              isPlain
              empty={isNarrowed ? 'Nothing matches.' : 'Nothing has been fetched yet.'}
              columns={[
                {
                  header: 'When',
                  cell: (run) => whenWords(run.startedAt, timezone),
                  isRowHeader: true,
                },
                { header: 'Service', cell: (run) => run.name },
                { header: 'Why', cell: (run) => causeWords[run.cause] },
                {
                  header: 'As',
                  cell: (run) =>
                    people.find((person) => person.id === String(run.personId ?? ''))?.name ?? '',
                },
                {
                  header: 'Result',
                  cell: (run) =>
                    run.isOk ? (
                      <Badge tone="good" size="sm">
                        Worked
                      </Badge>
                    ) : (
                      <Stack gap={2} align="flex-start">
                        <Badge tone="urgent" size="sm">
                          Failed
                        </Badge>
                        <Text size="sm">{run.failure}</Text>
                      </Stack>
                    ),
                },
                { header: 'Fetched', cell: (run) => run.fetched },
                { header: 'Changed', cell: (run) => run.changed },
                { header: 'Took', cell: (run) => tookWords(run.tookMs) },
              ]}
            />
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
        )}
      </QueryState>
    </Stack>
  );
}
