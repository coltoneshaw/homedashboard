import { Code, CopyButton, Group, NativeSelect, Stack, TextInput } from '@mantine/core';
import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { stampWords } from '@/lib/dates';
import type { LogCall, LogEntry } from '@/lib/wire';
import { useNow, useRegistry } from '@/shared/board';
import { Badge, Button, DataTable, Panel, SidePanel, Text, TextLink, Title } from '@/shared/ds';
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

/**
The tone of a line's level and of what went wrong: only a failure stands out.
*/
function toneOf(level: Level) {
  return level === 'error' ? 'urgent' : 'plain';
}

/**
Who did it, in a few words.
*/
function actorWords({ actor }: LogEntry): string {
  if (actor.kind === 'system') return 'system';
  if (actor.kind === 'anonymous') return 'not signed in';
  if (actor.kind === 'token') return 'service token';
  return actor.name === '' ? actor.kind : actor.name;
}

function tookWords(milliseconds: number): string {
  return milliseconds < 1000
    ? `${String(milliseconds)} ms`
    : `${(milliseconds / 1000).toFixed(2)} s`;
}

/**
One entry looked at closely: its attributes by name, what it carried, the
calls it made, and the record itself as JSON to copy.
*/
function Record({
  entry,
  timezone,
  onFollow,
}: {
  entry: LogEntry;
  timezone: string;
  onFollow: (requestId: string) => void;
}) {
  const record = JSON.stringify(entry, null, 2);
  const attributes: [string, string][] = [
    ['time', stampWords(entry.time, timezone)],
    ['level', entry.level],
    ['code', entry.code],
    ['error', entry.error],
    ['detail', entry.detail],
    ['caller', entry.caller],
    ['method', entry.method],
    ['path', entry.path],
    ['status', entry.status === 0 ? '' : String(entry.status)],
    ['source', entry.source],
    ['subject', entry.subject],
    ['actor', `${actorWords(entry)} (${entry.actor.kind})`],
    ['ip', entry.ip],
    ['requestId', entry.requestId],
    ['duration', tookWords(entry.durationMs)],
    ...Object.entries(entry.fields).map(([name, value]): [string, string] => [name, value]),
  ];
  return (
    <Stack gap="lg">
      <DataTable<[string, string]>
        rows={attributes.filter(([, value]) => value !== '')}
        rowKey={([name]) => name}
        minWidth={280}
        isPlain
        isDense
        columns={[
          { header: 'Attribute', cell: ([name]) => name, isRowHeader: true },
          {
            header: 'Value',
            cell: ([name, value]) => (
              <Text size="sm" kind="code" tone={name === 'error' ? toneOf(entry.level) : 'plain'}>
                {value}
              </Text>
            ),
          },
        ]}
      />
      {entry.requestId === '' ? null : (
        <Group>
          <Button
            kind="quiet"
            onClick={() => {
              onFollow(entry.requestId);
            }}
          >
            Show everything from this request
          </Button>
        </Group>
      )}
      {entry.calls.length === 0 ? null : (
        <Stack gap="xs">
          <Text kind="label">Outside calls</Text>
          <DataTable<LogCall>
            rows={entry.calls}
            rowKey={(call) => `${String(entry.calls.indexOf(call))} ${call.request}`}
            minWidth={360}
            isPlain
            isDense
            columns={[
              {
                header: 'Request',
                cell: (call) => (
                  <Text size="sm" kind="code">
                    {call.request}
                  </Text>
                ),
                isRowHeader: true,
              },
              {
                header: 'Status',
                cell: (call) =>
                  call.status === '' ? null : (
                    <Badge tone={call.isOk ? 'good' : 'urgent'} size="sm">
                      {call.status}
                    </Badge>
                  ),
              },
              { header: 'Took', cell: (call) => tookWords(call.durationMs) },
              { header: 'Note', cell: (call) => call.note },
            ]}
          />
        </Stack>
      )}
      <Stack gap="xs">
        <Group justify="space-between">
          <Text kind="label">Record</Text>
          <CopyButton value={record}>
            {({ copied, copy }) => (
              <Button kind="bare" onClick={copy}>
                {copied ? 'Copied' : 'Copy JSON'}
              </Button>
            )}
          </CopyButton>
        </Group>
        <Code block aria-label="The record as JSON">
          {record}
        </Code>
      </Stack>
    </Stack>
  );
}

/**
Admin, Logs: everything the dashboard did, newest first, one line each: a
change made through the API, a read of an outside service, a module's own
work. A line opens beside the list with its whole record, and the same
records download as a file. What it is narrowed to is in the address, so a link can
open it already narrowed.
*/
export function LogsAdmin() {
  const [parameters, setParameters] = useSearchParams();
  const [limit, setLimit] = useState(PAGE);
  const [openId, setOpenId] = useState<number>();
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
  const open = log.data?.entries.find((entry) => entry.id === openId);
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
              <DataTable<LogEntry>
                rows={list.entries}
                rowKey={(entry) => entry.id}
                minWidth={1400}
                isDense
                isPlain
                onOpen={(entry) => {
                  setOpenId(entry.id === openId ? undefined : entry.id);
                }}
                openKey={openId}
                columns={[
                  {
                    header: 'Time',
                    cell: (entry) => (
                      <Text size="sm" kind="code" tone="quiet" style={{ whiteSpace: 'nowrap' }}>
                        {stampWords(entry.time, timezone)}
                      </Text>
                    ),
                  },
                  {
                    header: 'Level',
                    cell: (entry) => (
                      <Text size="sm" kind="code" tone={toneOf(entry.level)}>
                        {entry.level}
                      </Text>
                    ),
                  },
                  {
                    header: 'Caller',
                    cell: (entry) => (
                      <Text size="sm" kind="code" style={{ whiteSpace: 'nowrap' }}>
                        {entry.caller}
                      </Text>
                    ),
                  },
                  {
                    header: 'Method',
                    cell: (entry) => (
                      <Text size="sm" kind="code">
                        {entry.method}
                      </Text>
                    ),
                  },
                  {
                    header: 'Endpoint',
                    cell: (entry) => (
                      <Text size="sm" kind="code">
                        {entry.path}
                      </Text>
                    ),
                  },
                  {
                    header: 'Status',
                    cell: (entry) => (
                      <Text size="sm" kind="code">
                        {entry.status === 0 ? '' : entry.status}
                      </Text>
                    ),
                  },
                  {
                    header: 'Code',
                    cell: (entry) => (
                      <Text size="sm" kind="code" tone={toneOf(entry.level)}>
                        {entry.code}
                      </Text>
                    ),
                  },
                  {
                    header: 'Message',
                    isRowHeader: true,
                    cell: (entry) => (
                      <Stack gap={0}>
                        <Text size="sm" kind="strong">
                          {entry.message}
                        </Text>
                        {entry.error === '' ? null : (
                          <Text size="sm" tone={entry.level === 'error' ? 'urgent' : 'quiet'}>
                            {entry.error}
                          </Text>
                        )}
                      </Stack>
                    ),
                  },
                  {
                    header: 'Who',
                    cell: (entry) => (
                      <Text size="sm" style={{ whiteSpace: 'nowrap' }}>
                        {actorWords(entry)}
                      </Text>
                    ),
                  },
                  { header: 'IP', cell: (entry) => entry.ip },
                  {
                    header: 'Took',
                    cell: (entry) => (
                      <Text size="sm" style={{ whiteSpace: 'nowrap' }}>
                        {tookWords(entry.durationMs)}
                      </Text>
                    ),
                  },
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
          )
        }
      </QueryState>
      <SidePanel
        name="log"
        opened={open !== undefined}
        onClose={() => {
          setOpenId(undefined);
        }}
        title={open?.message ?? ''}
      >
        {open ? (
          <Record
            entry={open}
            timezone={timezone}
            onFollow={(requestId) => {
              narrow('q', requestId);
            }}
          />
        ) : null}
      </SidePanel>
    </Stack>
  );
}
