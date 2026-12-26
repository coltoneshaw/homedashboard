import { ColorSwatch, Group, NativeSelect, Stack } from '@mantine/core';
import { useState } from 'react';
import { MONTHS } from '@/lib/dates';
import type { MonthDay, ThemeRun, Themes } from '@/lib/wire';
import { useThemes } from '@/shared/board';
import {
  Badge,
  Button,
  Callout,
  FailCallout,
  ConfirmDialog,
  DataTable,
  Dialog,
  NumberField,
  presetOf,
  presetOfTheme,
  presets,
  Text,
} from '@/shared/ds';
import { SectionHeader } from '@/shared/admin';
import type { WallPreset } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { ThemeEditor } from './ThemeEditor';
import { useThemeAdmin } from './useThemeAdmin';

const decorations = { none: 'None', lights: 'String of lights' } as const;

const dayWords = (day: MonthDay) => `${MONTHS.long[day.month - 1] ?? ''} ${String(day.day)}`;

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
        data={MONTHS.long.map((month, index) => ({ value: String(index + 1), label: month }))}
        value={String(value.month)}
        onChange={(event) => {
          onChange({ ...value, month: Number(event.currentTarget.value) });
        }}
      />
      <NumberField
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
    <Dialog opened onClose={onClose} title={`When ${preset.name} runs`} centered>
      <Stack gap="md">
        <Text size="sm" tone="quiet">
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
        <FailCallout error={admin.error} />
        <Group justify="space-between">
          <Button
            kind="quiet"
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
    </Dialog>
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
  // A theme being copied (the preset's key) or changed (the custom key), and one being removed.
  const [copying, setCopying] = useState<string>();
  const [changing, setChanging] = useState<string>();
  const [removing, setRemoving] = useState<string>();
  return (
    <Stack gap="md">
      <SectionHeader
        title="Themes"
        about="A theme changes the banner, the colors and the decoration. It never moves anything or changes a person’s color."
      />
      {editing === undefined && admin.error ? <FailCallout error={admin.error} /> : null}
      <QueryState query={themes} errorTitle="Could not load the themes">
        {(state) => {
          const drawn = state.themes.map((theme) => presetOfTheme(theme, theme.key));
          const named = (key: string) => drawn.find((preset) => preset.key === key);
          const customOf = (key: string) => state.themes.find((theme) => theme.key === key);
          return (
            <>
              <Stack
                gap="md"
                style={{
                  display: copying === undefined && changing === undefined ? undefined : 'none',
                }}
              >
                <Callout
                  kind="info"
                  title={`The wall is showing ${(named(state.active) ?? presetOf(state.active)).name}`}
                >
                  <Group justify="space-between" gap="sm">
                    <Text size="sm">{reason(state)}</Text>
                    {state.shown === '' ? null : (
                      <Button
                        size="compact-sm"
                        kind="quiet"
                        disabled={admin.isBusy}
                        onClick={() => {
                          admin.follow.mutate();
                        }}
                      >
                        Follow the dates
                      </Button>
                    )}
                  </Group>
                </Callout>
                <DataTable
                  columns={[
                    { header: 'Theme', cell: (preset) => preset.name },
                    {
                      header: 'Colors',
                      cell: (preset) => (
                        <Group
                          gap="xs"
                          wrap="nowrap"
                          role="img"
                          aria-label={`${preset.name} colors`}
                        >
                          <ColorSwatch color={preset.ground} />
                          <ColorSwatch color={preset.primary[9]} />
                          <ColorSwatch color={preset.accent[5]} />
                          {preset.banner && <ColorSwatch color={preset.banner.fill[6]} />}
                        </Group>
                      ),
                    },
                    { header: 'Banner', cell: (preset) => preset.banner?.greeting ?? 'No banner' },
                    { header: 'Decoration', cell: (preset) => decorations[preset.decoration] },
                    {
                      header: 'Runs',
                      cell: (preset) =>
                        runWords(
                          preset,
                          state.themes.find((theme) => theme.key === preset.key)?.run,
                        ),
                    },
                  ]}
                  rows={drawn}
                  rowKey={(preset) => preset.key}
                  minWidth={720}
                  actions={(preset, index) => (
                    <>
                      {customOf(preset.key)?.isCustom === true ? (
                        <>
                          <Button
                            size="compact-sm"
                            kind="quiet"
                            aria-label={`Edit ${preset.name}`}
                            onClick={() => {
                              setChanging(preset.key);
                            }}
                          >
                            Edit
                          </Button>
                          {preset.key === state.shown ? null : (
                            <Button
                              size="compact-sm"
                              kind="soft-danger"
                              aria-label={`Remove ${preset.name}`}
                              onClick={() => {
                                setRemoving(preset.key);
                              }}
                            >
                              Remove
                            </Button>
                          )}
                        </>
                      ) : (
                        <Button
                          size="compact-sm"
                          kind="quiet"
                          aria-label={`Copy ${preset.name}`}
                          onClick={() => {
                            setCopying(preset.key);
                          }}
                        >
                          Copy
                        </Button>
                      )}
                      {index === 0 || customOf(preset.key)?.isCustom === true ? null : (
                        <Button
                          size="compact-sm"
                          kind="quiet"
                          aria-label={`Change when ${preset.name} runs`}
                          onClick={() => {
                            setEditing(preset.key);
                          }}
                        >
                          Dates
                        </Button>
                      )}
                      {preset.key === state.active ? (
                        <Badge tone="good">Showing now</Badge>
                      ) : (
                        <Button
                          size="compact-sm"
                          kind="soft"
                          aria-label={`Show ${preset.name} now`}
                          disabled={admin.isBusy}
                          onClick={() => {
                            admin.show.mutate(preset.key);
                          }}
                        >
                          Show now
                        </Button>
                      )}
                    </>
                  )}
                />
              </Stack>
              {presets
                .filter((preset) => preset.key === copying)
                .map((preset) => (
                  <ThemeEditor
                    key={preset.key}
                    from={preset}
                    name={`${preset.name} copy`}
                    isNew
                    error={admin.copy.error?.message}
                    onSave={async (name, look) => {
                      await admin.copy.mutateAsync({ copiedFrom: preset.key, name, look });
                      setCopying(undefined);
                    }}
                    onClose={() => {
                      admin.copy.reset();
                      setCopying(undefined);
                    }}
                  />
                ))}
              {drawn
                .filter((preset) => preset.key === changing)
                .map((preset) => (
                  <ThemeEditor
                    key={preset.key}
                    from={preset}
                    name={preset.name}
                    isNew={false}
                    error={admin.save.error?.message}
                    onSave={async (name, look) => {
                      await admin.save.mutateAsync({ key: preset.key, body: { name, look } });
                      setChanging(undefined);
                    }}
                    onClose={() => {
                      admin.save.reset();
                      setChanging(undefined);
                    }}
                  />
                ))}
              <ConfirmDialog
                opened={removing !== undefined}
                onClose={() => {
                  admin.remove.reset();
                  setRemoving(undefined);
                }}
                title={`Remove ${named(removing ?? '')?.name ?? 'this theme'}?`}
                confirmLabel="Remove"
                onConfirm={async () => {
                  if (removing === undefined) return;
                  await admin.remove.mutateAsync(removing);
                  setRemoving(undefined);
                }}
              >
                This cannot be undone.
              </ConfirmDialog>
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
          );
        }}
      </QueryState>
    </Stack>
  );
}
