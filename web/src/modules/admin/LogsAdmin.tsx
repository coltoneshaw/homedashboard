import { Code, Divider, Group, NativeSelect, Stack, TextInput } from '@mantine/core';
import { Fragment, useState } from 'react';
import { useSearchParams } from 'react-router';
import { whenWords } from '@/lib/dates';
import type { LogEntry } from '@/lib/wire';
import { useNow, useRegistry } from '@/shared/board';
import { Badge, Button, Panel, Text, TextLink, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { exportAddress, useLogs } from './useLogs';
import type { LogFilter } from './useLogs';

const PAGE = 100;
const MOST = 500;

type Level = LogEntry['level'];

const levels: { value: Level; label: string }[] = [
  { value: 'info', label: 'Info and above' },
  { value: 'debug', label: 'Everything, with debug' },
  { value: 'warn', label: 'Warnings and errors' },
  { value: 'error', label: 'Errors only' },
];

const sources: { value: '' | LogEntry['source']; label: string }[] = [
  { value: '', label: 'Every source' },
  { value: 'api', label: 'API requests' },
  { value: 'sync', label: 'Syncs' },
  { value: 'service', label: 'Services' },
];

const tones = { debug: 'plain', info: 'good', warn: 'attention', error: 'urgent' } as const;

/**
Who did it, in a few words.
*/
function actorWords({ actor }: LogEntry): string {
  if (actor.kind === 'system') return 'system';
  if (actor.kind === 'anonymous') return 'not signed in';
  if (actor.kind === 'token') return 'a service token';
  return actor.name === '' ? `a ${actor.kind}` : actor.name;
}

/**
One line of the log: when, its level, what was done and by what, the error
when there was one, and a button that opens the whole record.
*/
function Line({ entry, timezone }: { entry: LogEntry; timezone: string }) {
  const [isOpen, setIsOpen] = useState(false);
  const about = [entry.caller, actorWords(entry), entry.ip, `${String(entry.durationMs)} ms`];
  return (
    <Stack gap="xs" role="listitem" aria-label={`${entry.level} ${entry.message}`} px="md" py="sm">
      <Group gap="md" wrap="nowrap" align="flex-start">
        <Text size="sm" tone="quiet" miw={132}>
          {whenWords(entry.time, timezone)}
        </Text>
        <Badge tone={tones[entry.level]} size="sm" miw={64}>
          {entry.level}
        </Badge>
        <Stack gap={0} flex={1} miw={0}>
          <Text kind="strong">{entry.message}</Text>
          {entry.code === '' ? null : (
            <Text size="sm" tone="attention">
              {entry.code}: {entry.error}
            </Text>
          )}
          <Text size="sm" tone="quiet">
            {about.filter((part) => part !== '').join(' · ')}
          </Text>
        </Stack>
        <Button
          kind="bare"
          aria-expanded={isOpen}
          aria-label={`${isOpen ? 'Hide' : 'Show'} the record of ${entry.message}`}
          onClick={() => {
            setIsOpen(!isOpen);
          }}
        >
          {isOpen ? 'Hide' : 'Details'}
        </Button>
      </Group>
      {isOpen ? (
        <Code block aria-label={`The record of ${entry.message}`}>
          {JSON.stringify(entry, null, 2)}
        </Code>
      ) : null}
    </Stack>
  );
}

/**
Admin, Logs: everything the dashboard did, newest first, one line each: a
change made through the API, a read of an outside service, a module's own
work. Each line opens to its whole record as JSON, and the same records
download as a file. What it is narrowed to is in the address, so a link can
open it already narrowed.
*/
export function LogsAdmin() {
  const [parameters, setParameters] = useSearchParams();
  const [limit, setLimit] = useState(PAGE);
  const { modules } = useRegistry();
  const { timezone } = useNow();
  const level = levels.find((each) => each.value === parameters.get('level'))?.value ?? 'info';
  const source = sources.find((each) => each.value === parameters.get('source'))?.value ?? '';
  const code = parameters.get('code') ?? '';
  const moduleId = parameters.get('from') ?? '';
  const subject = parameters.get('about') ?? '';
  const words = parameters.get('q') ?? '';
  const filter: LogFilter = {
    level,
    ...(code !== '' && { code }),
    ...(source !== '' && { source }),
    ...(moduleId !== '' && { module: moduleId }),
    ...(subject !== '' && { subject }),
    ...(words.trim() !== '' && { q: words.trim() }),
  };
  const log = useLogs(filter, limit);
  const narrow = (name: string, value: string) => {
    const next = new URLSearchParams(parameters);
    if (value === '') next.delete(name);
    else next.set(name, value);
    setParameters(next, { replace: true });
    setLimit(PAGE);
  };
  const isNarrowed = Object.keys(filter).length > 1 || level !== 'info';
  const codes = log.data?.codes ?? [];
  return (
    <Stack gap="md">
      <Group justify="space-between" align="flex-end">
        <Stack gap={0}>
          <Title order={2}>Logs</Title>
          <Text tone="quiet">
            Every change made through the API, every sync and what each service did on its own. Two
            weeks are kept.
          </Text>
        </Stack>
        <TextLink href={exportAddress(filter)} download>
          Export as JSON Lines
        </TextLink>
      </Group>
      <Group gap="md" align="flex-end">
        <TextInput
          label="Search"
          placeholder="Words, an address or a request id"
          value={words}
          onChange={(event) => {
            narrow('q', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Level"
          value={level}
          data={levels}
          onChange={(event) => {
            narrow('level', event.currentTarget.value === 'info' ? '' : event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Error code"
          value={code}
          data={[
            { value: '', label: 'Any' },
            ...new Set([...codes, ...(code === '' ? [] : [code])]),
          ]}
          onChange={(event) => {
            narrow('code', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Source"
          value={source}
          data={sources}
          onChange={(event) => {
            narrow('source', event.currentTarget.value);
          }}
        />
        <NativeSelect
          label="Module"
          value={moduleId}
          data={[
            { value: '', label: 'Every module' },
            { value: 'platform', label: 'Platform' },
            ...modules.map((each) => ({ value: each.id, label: each.name })),
          ]}
          onChange={(event) => {
            narrow('from', event.currentTarget.value);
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
            {subject === '' ? 'Clear filters' : `Showing only ${subject}. Clear filters`}
          </Button>
        ) : null}
      </Group>
      <QueryState query={log} errorTitle="Could not load the logs">
        {(list) =>
          list.entries.length === 0 ? (
            <Panel kind="outlined" p="lg">
              <Text tone="quiet">
                {isNarrowed ? 'Nothing matches.' : 'Nothing has been recorded yet.'}
              </Text>
            </Panel>
          ) : (
            <Stack gap="md">
              <Panel kind="outlined" p={0} role="list" aria-label="Log entries">
                {list.entries.map((entry, index) => (
                  <Fragment key={entry.id}>
                    {index === 0 ? null : <Divider />}
                    <Line entry={entry} timezone={timezone} />
                  </Fragment>
                ))}
              </Panel>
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
          )
        }
      </QueryState>
    </Stack>
  );
}
