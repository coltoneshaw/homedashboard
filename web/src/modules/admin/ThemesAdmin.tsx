import {
  Alert,
  Badge,
  Button,
  ColorSwatch,
  Group,
  Modal,
  NativeSelect,
  NumberInput,
  Stack,
  Table,
  Text,
  Title,
} from '@mantine/core';
import { useState } from 'react';
import type { MonthDay, ThemeRun, Themes } from '@/lib/wire';
import { useThemes } from '@/shared/board';
import { presetOf, presets } from '@/shared/ds';
import type { WallPreset } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useThemeAdmin } from './useThemeAdmin';

const decorations = { none: 'None', lights: 'String of lights' } as const;

const months = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
] as const;

const dayWords = (day: MonthDay) => `${months[day.month - 1] ?? ''} ${String(day.day)}`;

/**
When a theme shows, in words.
*/
function runWords(preset: WallPreset, run: ThemeRun | undefined): string {
  if (preset.key === presets[0]?.key) return 'Whenever nothing else is showing';
  return run ? `${dayWords(run.from)} to ${dayWords(run.to)}` : 'Only when picked';
}

/**
Why the wall is showing what it is showing.
*/
function reason(themes: Themes): string {
  if (themes.shown !== '')
    return 'A parent picked it. It stays until the dates are followed again.';
  return themes.active === presets[0]?.key
    ? 'No other theme is running today.'
    : 'It is its time of year. It ends by itself.';
}

interface DayFieldProperties {
  label: string;
  value: MonthDay;
  onChange: (next: MonthDay) => void;
}

/**
One day of every year: a month and a day in it.
*/
function DayField({ label, value, onChange }: DayFieldProperties) {
  return (
    <Group gap="sm" align="flex-end" wrap="nowrap">
      <NativeSelect
        label={`${label}, month`}
        flex={1}
        data={months.map((month, index) => ({ value: String(index + 1), label: month }))}
        value={String(value.month)}
        onChange={(event) => {
          onChange({ ...value, month: Number(event.currentTarget.value) });
        }}
      />
      <NumberInput
        label={`${label}, day`}
        w="7em"
        min={1}
        max={31}
        allowDecimal={false}
        value={value.day}
        onChange={(day) => {
          if (typeof day === 'number') onChange({ ...value, day });
        }}
      />
    </Group>
  );
}

interface RunEditorProperties {
  preset: WallPreset;
  run: ThemeRun | undefined;
  onClose: () => void;
}

const wholeMonth: ThemeRun = { from: { month: 12, day: 1 }, to: { month: 12, day: 31 } };

/**
When one theme runs by itself: the same days every year.
*/
function RunEditor({ preset, run, onClose }: RunEditorProperties) {
  const [draft, setDraft] = useState(run ?? wholeMonth);
  const admin = useThemeAdmin();
  const done = { onSuccess: onClose };
  return (
    <Modal opened onClose={onClose} title={`When ${preset.name} runs`} centered>
      <Stack gap="md">
        <Text size="sm" c="dimmed">
          Every year, both days included. A run from December to January crosses the new year.
        </Text>
        <DayField
          label="From"
          value={draft.from}
          onChange={(from) => {
            setDraft({ ...draft, from });
          }}
        />
        <DayField
          label="To"
          value={draft.to}
          onChange={(to) => {
            setDraft({ ...draft, to });
          }}
        />
        {admin.error ? (
          <Alert color="red" title="That did not save" role="alert">
            {admin.error.message}
          </Alert>
        ) : null}
        <Group justify="space-between">
          <Button
            variant="default"
            disabled={admin.isBusy || run === undefined}
            onClick={() => {
              admin.stopRun.mutate(preset.key, done);
            }}
          >
            Only when picked
          </Button>
          <Button
            disabled={admin.isBusy}
            onClick={() => {
              admin.run.mutate({ key: preset.key, run: draft }, done);
            }}
          >
            Save
          </Button>
        </Group>
      </Stack>
    </Modal>
  );
}

/**
Admin, Themes: the looks the wall can be drawn with, which one is on and
why, and when each runs by itself. Picking one here changes every screen in
the house at once.
*/
export function ThemesAdmin() {
  const themes = useThemes();
  const admin = useThemeAdmin();
  const [editing, setEditing] = useState<string>();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Themes</Title>
        <Text c="dimmed">
          A theme changes the banner, the colours and the decoration. It never moves anything or
          changes a person’s colour.
        </Text>
      </Stack>
      {editing === undefined && admin.error ? (
        <Alert color="red" title="That did not work" role="alert">
          {admin.error.message}
        </Alert>
      ) : null}
      <QueryState query={themes} errorTitle="Could not load the themes">
        {(state) => (
          <>
            <Alert role="status" title={`The wall is showing ${presetOf(state.active).name}`}>
              <Group justify="space-between" gap="sm">
                <Text size="sm">{reason(state)}</Text>
                {state.shown === '' ? null : (
                  <Button
                    size="compact-sm"
                    variant="default"
                    disabled={admin.isBusy}
                    onClick={() => {
                      admin.follow.mutate();
                    }}
                  >
                    Follow the dates
                  </Button>
                )}
              </Group>
            </Alert>
            <Table.ScrollContainer minWidth={720}>
              <Table verticalSpacing="sm" striped>
                <Table.Thead>
                  <Table.Tr>
                    <Table.Th>Theme</Table.Th>
                    <Table.Th>Colours</Table.Th>
                    <Table.Th>Banner</Table.Th>
                    <Table.Th>Decoration</Table.Th>
                    <Table.Th>Runs</Table.Th>
                    <Table.Th aria-label="Actions" />
                  </Table.Tr>
                </Table.Thead>
                <Table.Tbody>
                  {presets.map((preset, index) => {
                    const run = state.themes.find((theme) => theme.key === preset.key)?.run;
                    return (
                      <Table.Tr key={preset.key}>
                        <Table.Td>{preset.name}</Table.Td>
                        <Table.Td>
                          <Group
                            gap="xs"
                            wrap="nowrap"
                            role="img"
                            aria-label={`${preset.name} colours`}
                          >
                            <ColorSwatch color={preset.ground} />
                            <ColorSwatch color={preset.primary[9]} />
                            <ColorSwatch color={preset.accent[5]} />
                            {preset.banner && <ColorSwatch color={preset.banner.fill[6]} />}
                          </Group>
                        </Table.Td>
                        <Table.Td>{preset.banner?.greeting ?? 'No banner'}</Table.Td>
                        <Table.Td>{decorations[preset.decoration]}</Table.Td>
                        <Table.Td>{runWords(preset, run)}</Table.Td>
                        <Table.Td>
                          <Group justify="flex-end" gap="xs" wrap="nowrap">
                            {index === 0 ? null : (
                              <Button
                                size="compact-sm"
                                variant="default"
                                aria-label={`Change when ${preset.name} runs`}
                                onClick={() => {
                                  setEditing(preset.key);
                                }}
                              >
                                Dates
                              </Button>
                            )}
                            {preset.key === state.active ? (
                              <Badge color="green">Showing now</Badge>
                            ) : (
                              <Button
                                size="compact-sm"
                                variant="light"
                                aria-label={`Show ${preset.name} now`}
                                disabled={admin.isBusy}
                                onClick={() => {
                                  admin.show.mutate(preset.key);
                                }}
                              >
                                Show now
                              </Button>
                            )}
                          </Group>
                        </Table.Td>
                      </Table.Tr>
                    );
                  })}
                </Table.Tbody>
              </Table>
            </Table.ScrollContainer>
            {presets
              .filter((preset) => preset.key === editing)
              .map((preset) => (
                <RunEditor
                  key={preset.key}
                  preset={preset}
                  run={state.themes.find((theme) => theme.key === preset.key)?.run}
                  onClose={() => {
                    setEditing(undefined);
                  }}
                />
              ))}
          </>
        )}
      </QueryState>
    </Stack>
  );
}
