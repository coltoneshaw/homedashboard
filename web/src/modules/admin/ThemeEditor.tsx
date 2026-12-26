import { Grid, Group, Stack, TextInput, Switch, SegmentedControl } from '@mantine/core';
import { useEffect, useRef, useState } from 'react';
import { previewPath } from '@/lib/previewPath';
import type { ThemeLook } from '@/lib/wire';
import { useFamily } from '@/shared/board';
import { Button, Callout, Text, Title, illegible, lookColors, shadesOf } from '@/shared/ds';
import type { WallPreset } from '@/shared/ds';

/**
What the form edits: each color is the one swatch picked, and the shades are
made from it when the theme is sent.
*/
interface Draft {
  name: string;
  hasBanner: boolean;
  greeting: string;
  banner: string;
  ground: string;
  primary: string;
  accent: string;
  active: string;
  decoration: 'none' | 'lights';
}

const FILL = 5;
const BANNER_GREETING = 'Happy day';

function draftOf(from: WallPreset, name: string): Draft {
  return {
    name,
    hasBanner: from.banner !== undefined,
    greeting: from.banner?.greeting ?? BANNER_GREETING,
    banner: (from.banner?.fill ?? from.primary)[FILL],
    ground: from.ground,
    primary: from.primary[FILL],
    accent: from.accent[FILL],
    active: from.active[FILL],
    decoration: from.decoration,
  };
}

/**
A color left as it was keeps the shades it had, exactly; one picked gets
shades made from the pick.
*/
function shades(pick: string, was: WallPreset['primary']): string[] {
  return pick === was[FILL] ? [...was] : [...shadesOf(pick)];
}

function lookOf(draft: Draft, from: WallPreset): ThemeLook {
  return {
    ground: draft.ground,
    primary: shades(draft.primary, from.primary),
    accent: shades(draft.accent, from.accent),
    active: shades(draft.active, from.active),
    ...(draft.hasBanner && {
      banner: {
        fill: shades(draft.banner, from.banner?.fill ?? from.primary),
        greeting: draft.greeting.trim(),
      },
    }),
    decoration: draft.decoration,
  };
}

interface Swatch {
  name: string;
  value: string;
}

function Row({
  label,
  swatches,
  value,
  onPick,
  children,
}: {
  label: string;
  swatches: readonly Swatch[];
  value: string;
  onPick: (hex: string) => void;
  children?: React.ReactNode;
}) {
  return (
    <div role="radiogroup" aria-label={label}>
      <Text size="sm">{label}</Text>
      <Group gap="xs" mt="xs">
        {swatches.map((sw) => (
          <button
            key={sw.value}
            type="button"
            role="radio"
            aria-checked={sw.value === value}
            aria-label={sw.name}
            title={sw.name}
            onClick={() => {
              onPick(sw.value);
            }}
            style={{
              width: 28,
              height: 28,
              borderRadius: 14,
              background: sw.value,
              cursor: 'pointer',
              borderStyle: 'solid',
              borderWidth: sw.value === value ? 3 : 1,
              borderColor:
                sw.value === value
                  ? 'var(--mantine-color-text)'
                  : 'var(--mantine-color-default-border)',
              padding: 0,
            }}
          />
        ))}
      </Group>
      {children}
    </div>
  );
}

/**
A ready theme the editor can start from, with its dates in words.
*/
export interface ReadyTheme {
  preset: WallPreset;
  runs: string;
}

interface ThemeEditorProperties {
  from: WallPreset;
  // The ready themes to start from; none leaves the row out.
  ready?: readonly ReadyTheme[];
  name: string;
  isNew: boolean;
  onSave: (name: string, look: ThemeLook, startedFrom: string) => Promise<unknown>;
  error: string | undefined;
  onClose: () => void;
}

/**
A full page for a parent's copy of a theme: the choices in a left column and
one large live page on the right. The page is one iframe of a real screen of
this app, opened with the draft as `?trial=` in its own address. The draft
never goes to the server and is saved only by Save; the address is read by
nothing but the iframe's own screen, so no other screen can be changed by it.
*/
export function ThemeEditor({
  from: first,
  ready = [],
  name,
  isNew,
  onSave,
  error,
  onClose,
}: ThemeEditorProperties) {
  const [from, setFrom] = useState(first);
  const [draft, setDraft] = useState(() => draftOf(first, name));
  const [custom, setCustom] = useState('');
  const [page, setPage] = useState('Today');
  const [scheme, setScheme] = useState<'light' | 'dark'>('light');
  const [busy, setBusy] = useState(false);
  const family = useFamily();
  const person = family.people[0];
  const set = (patch: Partial<Draft>) => {
    setDraft((d) => ({ ...d, ...patch }));
  };
  const isTyped = /^#[0-9a-f]{6}$/i.test(custom);
  const used: Draft = isTyped ? { ...draft, active: custom } : draft;
  const look = lookOf(used, from);
  const hard = illegible(look);
  const json = JSON.stringify({ name: draft.name, look });
  const [shown, setShown] = useState(json);
  useEffect(() => {
    const t = setTimeout(() => {
      setShown(json);
    }, 400);
    return () => {
      clearTimeout(t);
    };
  }, [json]);
  const paths: Record<string, string> = {
    Today: '/today',
    Calendar: '/calendar',
    [person?.name ?? 'Me']: `/me/${person?.id ?? ''}`,
  };
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(900);
  useEffect(() => {
    const element = box.current;
    if (!element) return;
    const watch = new ResizeObserver(() => {
      setWidth(element.clientWidth);
    });
    watch.observe(element);
    setWidth(element.clientWidth);
    return () => {
      watch.disconnect();
    };
  }, []);
  const scale = width / 1920;
  return (
    <Grid gap="lg">
      <Grid.Col span={{ base: 12, md: 4 }} order={{ base: 2, md: 1 }}>
        <Stack className="te-left" gap="sm">
          <Title order={3}>{isNew ? `Copy ${from.name}` : `Edit ${name}`}</Title>
          {isNew && ready.length > 0 ? (
            <div role="radiogroup" aria-label="Start from a ready theme">
              <Text size="sm">Start from a ready theme</Text>
              <Group gap="xs" mt="xs">
                {ready.map(({ preset, runs }) => (
                  <button
                    key={preset.key}
                    type="button"
                    role="radio"
                    aria-checked={preset.key === from.key}
                    aria-label={`${preset.name}, ${runs}`}
                    onClick={() => {
                      setFrom(preset);
                      setCustom('');
                      setDraft((d) => ({
                        ...draftOf(preset, d.name),
                        // A name left as it was follows the theme picked.
                        name: d.name === `${from.name} copy` ? `${preset.name} copy` : d.name,
                      }));
                    }}
                    style={{
                      cursor: 'pointer',
                      padding: 6,
                      borderRadius: 8,
                      textAlign: 'left',
                      background: 'transparent',
                      color: 'inherit',
                      borderStyle: 'solid',
                      borderWidth: preset.key === from.key ? 3 : 1,
                      borderColor:
                        preset.key === from.key
                          ? 'var(--mantine-color-text)'
                          : 'var(--mantine-color-default-border)',
                    }}
                  >
                    <Group gap="xs" wrap="nowrap">
                      {[preset.ground, preset.primary[9], preset.accent[5], preset.banner?.fill[6]]
                        .filter((color): color is string => color !== undefined)
                        .map((color) => (
                          <span
                            key={color}
                            style={{ width: 14, height: 14, borderRadius: 7, background: color }}
                          />
                        ))}
                    </Group>
                    <Text size="xs">{preset.name}</Text>
                    <Text size="xs" tone="quiet">
                      {runs}
                    </Text>
                  </button>
                ))}
              </Group>
            </div>
          ) : null}
          <TextInput
            label="Name"
            value={draft.name}
            maxLength={40}
            onChange={(event_) => {
              set({ name: event_.currentTarget.value });
            }}
          />
          <Switch
            label="Banner"
            checked={draft.hasBanner}
            onChange={(event_) => {
              set({ hasBanner: event_.currentTarget.checked });
            }}
          />
          {draft.hasBanner ? (
            <>
              <TextInput
                label="Greeting"
                value={draft.greeting}
                maxLength={40}
                onChange={(event_) => {
                  set({ greeting: event_.currentTarget.value });
                }}
              />
              <Row
                label="Banner color"
                swatches={lookColors.banner}
                value={draft.banner}
                onPick={(banner) => {
                  set({ banner });
                }}
              />
            </>
          ) : null}
          <Row
            label="Page color"
            swatches={lookColors.ground}
            value={draft.ground}
            onPick={(ground) => {
              set({ ground });
            }}
          />
          <Row
            label="Buttons and dark tiles"
            swatches={lookColors.primary}
            value={draft.primary}
            onPick={(primary) => {
              set({ primary });
            }}
          />
          <Row
            label="Highlight color"
            swatches={lookColors.accent}
            value={draft.accent}
            onPick={(accent) => {
              set({ accent });
            }}
          />
          <Row
            label="Picked and on"
            swatches={lookColors.active}
            value={isTyped ? '' : draft.active}
            onPick={(active) => {
              set({ active });
              setCustom('');
            }}
          >
            <TextInput
              mt="xs"
              size="xs"
              placeholder="Any color, #rrggbb"
              aria-label="Picked and on, any color"
              value={custom}
              maxLength={7}
              onChange={(event_) => {
                setCustom(event_.currentTarget.value);
              }}
            />
          </Row>
          {hard ? (
            <Callout kind="attention" title="Hard to read">
              {hard}
            </Callout>
          ) : null}
          <div>
            <Text size="sm">Decoration</Text>
            <SegmentedControl
              mt="xs"
              value={draft.decoration}
              onChange={(v) => {
                set({ decoration: v === 'lights' ? 'lights' : 'none' });
              }}
              data={[
                { value: 'none', label: 'None' },
                { value: 'lights', label: 'String of lights' },
              ]}
            />
          </div>
          {error ? (
            <Callout kind="error" title="Not saved">
              {error}
            </Callout>
          ) : null}
          <Group>
            <Button
              kind="primary"
              disabled={busy || draft.name.trim() === ''}
              onClick={() => {
                setBusy(true);
                void onSave(draft.name.trim(), look, from.key)
                  .catch(() => undefined)
                  .finally(() => {
                    setBusy(false);
                  });
              }}
            >
              Save
            </Button>
            <Button kind="quiet" onClick={onClose}>
              Cancel
            </Button>
          </Group>
        </Stack>
      </Grid.Col>
      <Grid.Col span={{ base: 12, md: 8 }} order={{ base: 1, md: 2 }}>
        <Stack gap="xs">
          <Group justify="space-between">
            <SegmentedControl
              value={page}
              onChange={setPage}
              data={['Today', 'Calendar', person?.name ?? 'Me']}
            />
            <SegmentedControl
              value={scheme}
              onChange={(v) => {
                setScheme(v === 'dark' ? 'dark' : 'light');
              }}
              data={[
                { value: 'light', label: 'Light' },
                { value: 'dark', label: 'Dark' },
              ]}
            />
          </Group>
          <div
            ref={box}
            style={{
              width: '100%',
              height: 1080 * scale,
              overflow: 'hidden',
              borderStyle: 'solid',
              borderWidth: 1,
              borderColor: 'var(--mantine-color-default-border)',
              borderRadius: 8,
              position: 'relative',
            }}
          >
            <iframe
              title={`${page} preview`}
              src={`${previewPath(paths[page] ?? '/today')}?scheme=${scheme}&trial=${encodeURIComponent(shown)}`}
              style={{
                width: 1920,
                height: 1080,
                border: 0,
                transform: `scale(${scale})`,
                transformOrigin: '0 0',
                pointerEvents: 'none',
              }}
            />
          </div>
        </Stack>
      </Grid.Col>
    </Grid>
  );
}
