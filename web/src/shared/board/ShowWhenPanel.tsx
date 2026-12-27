import { Group, NativeSelect, Stack } from '@mantine/core';
import type { Output, OutputAsk, OutputReaders, ShowWhen } from '@/lib/wire';
import { Button, NumberField, Panel, Text } from '@/shared/ds';
import { useRegistry } from './registry';
import { useFamily } from './useFamily';
import { useOutputReaders, useOutputsSaid } from './useOutputs';
import { type ShowWhenDraft, isAmountTest } from './showWhenDraft';

const TESTS: readonly { test: ShowWhen['test']; label: string }[] = [
  { test: 'over', label: 'Is over' },
  { test: 'under', label: 'Is under' },
  { test: 'attention', label: 'Needs attention' },
  { test: 'any', label: 'Has anything' },
];

const SPANS: Readonly<Record<NonNullable<OutputAsk['window']>, string>> = {
  today: 'Today',
  week: 'This week',
  month: 'This month',
  year: 'This year',
};

/**
The people an output may be read for, as the server names them, and nobody
for a number that is the household's only.
*/
function readableFor(output: Output | undefined): readonly number[] {
  return output?.for.includes('people') === true ? (output.personIds ?? []) : [];
}

/**
A number can drive a tile when it asks nothing more than whose and when, and
can be read for the household or for someone.
*/
function isUsable(output: Output): boolean {
  const isPlain = output.fields.every((field) => !field.isRequired);
  return isPlain && (output.for.includes('household') || readableFor(output).length > 0);
}

/**
The draft for a number just picked: the first person it may be read for
unless it is the household's, and the week when it has one.
*/
function picked(output: Output | undefined, test: ShowWhen['test']): ShowWhenDraft {
  if (!output) return { key: '', test };
  const personId = output.for.includes('household') ? undefined : readableFor(output)[0];
  const window = output.windows.includes('week') ? 'week' : output.windows[0];
  return {
    key: output.key,
    ...(personId !== undefined && { personId }),
    ...(window !== undefined && { window }),
    test,
  };
}

/**
"a", "a and b", "a, b and c".
*/
function listed(names: readonly string[]): string {
  return names.length < 2 ? names.join('') : `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

/**
Who will not see the tile while the number is picked, from what the server
says may read it: the people left out, and the wall with nobody signed in.
*/
function notShownTo(
  readers: OutputReaders | undefined,
  people: readonly { id: number; name: string }[],
): string | undefined {
  if (!readers) return undefined;
  const left = people.filter((person) => !readers.personIds.includes(person.id));
  const names = [
    ...left.map((person) => person.name),
    ...(readers.wall ? [] : ['the wall with nobody signed in']),
  ];
  return names.length === 0 ? undefined : `Not shown to ${listed(names)}`;
}

interface ShowWhenPanelProperties {
  draft: ShowWhenDraft;
  onChange: (next: ShowWhenDraft) => void;
}

/**
"Only when": a number from another page and a test on it. While the test
fails, the tile is off, as it is outside its times. The server works out
whether it passes; the screen only keeps what was picked.
*/
export function ShowWhenPanel({ draft, onChange }: ShowWhenPanelProperties) {
  const said = useOutputsSaid(true);
  const outputs = (said ?? []).filter((output) => isUsable(output));
  const { people } = useFamily();
  const { modules } = useRegistry();
  const moduleName = (id: string) => modules.find((each) => each.id === id)?.name ?? id;
  const output = outputs.find((each) => each.key === draft.key);
  const whose = people.filter((person) => readableFor(output).includes(person.id));
  // A saved number not in the list is kept; it is gone only once the server has answered without it.
  const isMissing = draft.key !== '' && !output;
  const isGone = isMissing && said !== undefined;
  const ask: OutputAsk | undefined = output && {
    key: output.key,
    ...(draft.personId !== undefined && { personId: draft.personId }),
    ...(draft.window !== undefined && { window: draft.window }),
  };
  const hidden = notShownTo(useOutputReaders(ask), people);
  return (
    <Panel kind="fill" p="md">
      <Stack gap="sm">
        <NativeSelect
          label="Only when"
          value={draft.key}
          onChange={(event) => {
            const { value } = event.currentTarget;
            const next = outputs.find((each) => each.key === value);
            onChange(picked(next, draft.test));
          }}
          data={[
            { value: '', label: 'No number' },
            ...(isMissing ? [{ value: draft.key, label: draft.key }] : []),
            ...outputs.map((each) => ({
              value: each.key,
              label: `${moduleName(each.module)}: ${each.label}`,
            })),
          ]}
        />
        {output ? (
          <>
            <Group gap="sm" grow>
              {whose.length > 0 ? (
                <NativeSelect
                  label="Whose"
                  value={draft.personId === undefined ? '' : String(draft.personId)}
                  onChange={(event) => {
                    const { personId: _gone, ...rest } = draft;
                    const id = Number(event.currentTarget.value);
                    onChange(id > 0 ? { ...rest, personId: id } : rest);
                  }}
                  data={[
                    ...(output.for.includes('household') ? [{ value: '', label: 'Everyone' }] : []),
                    ...whose.map((person) => ({ value: String(person.id), label: person.name })),
                  ]}
                />
              ) : null}
              {output.windows.length > 0 ? (
                <NativeSelect
                  label="Over"
                  value={draft.window ?? ''}
                  onChange={(event) => {
                    const { value } = event.currentTarget;
                    const window = output.windows.find((each) => each === value);
                    if (window) onChange({ ...draft, window });
                  }}
                  data={output.windows.map((window) => ({ value: window, label: SPANS[window] }))}
                />
              ) : null}
            </Group>
            <Group gap="xs" role="group" aria-label="Test">
              {TESTS.map(({ test, label }) => (
                <Button
                  key={test}
                  kind={draft.test === test ? 'primary' : 'quiet'}
                  aria-pressed={draft.test === test}
                  onClick={() => {
                    onChange({ ...draft, test });
                  }}
                >
                  {label}
                </Button>
              ))}
            </Group>
            {isAmountTest(draft.test) ? (
              <NumberField
                label={output.unit.label === '' ? 'Amount' : `Amount in ${output.unit.label}`}
                value={draft.value ?? ''}
                decimalScale={output.unit.decimals}
                onChange={(value) => {
                  const { value: _gone, ...rest } = draft;
                  onChange(typeof value === 'number' ? { ...rest, value } : rest);
                }}
              />
            ) : null}
            {hidden ? <Text tone="quiet">{hidden}</Text> : null}
          </>
        ) : (
          isGone && <Text tone="quiet">This number is no longer offered.</Text>
        )}
      </Stack>
    </Panel>
  );
}
