import { SimpleGrid } from '@mantine/core';
import { useState } from 'react';
import type { ThemeLook } from '@/lib/wire';
import { Dialog, Form, lookColors, presetOfLook, shadesOf, ThemePreview } from '@/shared/ds';
import type { FormField, WallPreset } from '@/shared/ds';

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

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 40 },
  { kind: 'switch', key: 'hasBanner', label: 'Banner' },
  {
    kind: 'text',
    key: 'greeting',
    label: 'Greeting',
    isRequired: true,
    maxLength: 40,
    isShown: (draft) => draft.hasBanner,
  },
  {
    kind: 'color',
    key: 'banner',
    label: 'Banner color',
    swatches: lookColors.banner,
    isShown: (draft) => draft.hasBanner,
  },
  { kind: 'color', key: 'ground', label: 'Page color', swatches: lookColors.ground },
  { kind: 'color', key: 'primary', label: 'Buttons and dark tiles', swatches: lookColors.primary },
  { kind: 'color', key: 'accent', label: 'Highlight color', swatches: lookColors.accent },
  { kind: 'color', key: 'active', label: 'Picked and on', swatches: lookColors.active },
  {
    kind: 'select',
    key: 'decoration',
    label: 'Decoration',
    options: [
      { value: 'none', label: 'None' },
      { value: 'lights', label: 'String of lights' },
    ],
  },
];

interface ThemeEditorProperties {
  /**
  The theme being copied or changed, as the wall draws it.
  */
  from: WallPreset;
  /**
  The custom theme's name, or the name a copy starts with.
  */
  name: string;
  isNew: boolean;
  /**
  Sends the name and the look. Return the request's promise: the form waits
  for it, sends once however many taps, and shows its refusal.
  */
  onSave: (name: string, look: ThemeLook) => Promise<unknown>;
  /**
  Why the server refused the last save, in its own words.
  */
  error: string | undefined;
  onClose: () => void;
}

/**
A parent's copy of a theme: a name, a greeting, one pick for each color the
wall draws with, and a small wall that shows the result in both schemes while
they pick.
*/
export function ThemeEditor({ from, name, isNew, onSave, error, onClose }: ThemeEditorProperties) {
  const [draft, setDraft] = useState(() => draftOf(from, name));
  const preview = presetOfLook(lookOf(draft, from), { key: 'preview', name: draft.name });
  return (
    <Dialog
      opened
      onClose={onClose}
      title={isNew ? `Copy ${from.name}` : `Edit ${name}`}
      centered
      size="xl"
    >
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        error={error}
        onCancel={onClose}
        onSubmit={(done) => onSave(done.name.trim(), lookOf(done, from))}
        pinned={
          preview ? (
            <SimpleGrid cols={2} spacing="sm" role="group" aria-label="Preview">
              <ThemePreview preset={preview} scheme="light" />
              <ThemePreview preset={preview} scheme="dark" />
            </SimpleGrid>
          ) : null
        }
      />
    </Dialog>
  );
}
