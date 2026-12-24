import { Group, NativeSelect, Stack, Switch, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { ThemeLook } from '@/lib/wire';
import {
  Button,
  Callout,
  ColorPicker,
  Dialog,
  lookColors,
  presetOfLook,
  shadesOf,
  Text,
  ThemePreview,
} from '@/shared/ds';
import type { WallPreset } from '@/shared/ds';

/**
The preset as a look: what a copy starts from, and what a save sends.
*/
function lookOf(preset: WallPreset): ThemeLook {
  return {
    ground: preset.ground,
    primary: [...preset.primary],
    accent: [...preset.accent],
    active: [...preset.active],
    ...(preset.banner && {
      banner: { fill: [...preset.banner.fill], greeting: preset.banner.greeting },
    }),
    decoration: preset.decoration,
  };
}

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
  Sends the name and the look. Resolves when the server has taken it.
  */
  onSave: (name: string, look: ThemeLook) => void;
  /**
  Why the server refused the last save, in its own words.
  */
  error: string | undefined;
  isBusy: boolean;
  onClose: () => void;
}

const BANNER_GREETING = 'Happy day';
const decorations = [
  { value: 'none', label: 'None' },
  { value: 'lights', label: 'String of lights' },
];

/**
A parent's copy of a theme: a name, a greeting, one pick for each color the
wall draws with, and a small wall that shows the result in both schemes
before it is saved. A color picked is made into its ten shades; one left alone
stays exactly as the theme had it.
*/
export function ThemeEditor({
  from,
  name: startName,
  isNew,
  onSave,
  error,
  isBusy,
  onClose,
}: ThemeEditorProperties) {
  const [name, setName] = useState(startName);
  const [look, setLook] = useState<ThemeLook>(() => lookOf(from));
  const preview = presetOfLook(look, { key: 'preview', name });
  return (
    <Dialog
      opened
      onClose={onClose}
      title={isNew ? `Copy ${from.name}` : `Edit ${startName}`}
      centered
      size="xl"
    >
      <Stack gap="md">
        <TextInput
          label="Name"
          value={name}
          maxLength={40}
          onChange={(event) => {
            setName(event.currentTarget.value);
          }}
        />
        <Switch
          label="Banner"
          checked={look.banner !== undefined}
          onChange={(event) => {
            const { banner: _removed, ...rest } = look;
            setLook(
              event.currentTarget.checked
                ? { ...rest, banner: { fill: look.primary, greeting: BANNER_GREETING } }
                : rest,
            );
          }}
        />
        {look.banner ? (
          <>
            <TextInput
              label="Greeting"
              value={look.banner.greeting}
              maxLength={40}
              onChange={(event) => {
                if (look.banner) {
                  setLook({
                    ...look,
                    banner: { ...look.banner, greeting: event.currentTarget.value },
                  });
                }
              }}
            />
            <ColorPicker
              label="Banner color"
              colors={lookColors.banner}
              value={look.banner.fill[5] ?? ''}
              onChange={(pick) => {
                if (look.banner) {
                  setLook({ ...look, banner: { ...look.banner, fill: [...shadesOf(pick)] } });
                }
              }}
            />
          </>
        ) : null}
        <ColorPicker
          label="Page color"
          colors={lookColors.ground}
          value={look.ground}
          onChange={(ground) => {
            setLook({ ...look, ground });
          }}
        />
        <ColorPicker
          label="Dark color"
          colors={lookColors.primary}
          value={look.primary[5] ?? ''}
          onChange={(pick) => {
            setLook({ ...look, primary: [...shadesOf(pick)] });
          }}
        />
        <ColorPicker
          label="Family color"
          colors={lookColors.accent}
          value={look.accent[5] ?? ''}
          onChange={(pick) => {
            setLook({ ...look, accent: [...shadesOf(pick)] });
          }}
        />
        <ColorPicker
          label="Color for what is on"
          colors={lookColors.active}
          value={look.active[5] ?? ''}
          onChange={(pick) => {
            setLook({ ...look, active: [...shadesOf(pick)] });
          }}
        />
        <NativeSelect
          label="Decoration"
          data={decorations}
          value={look.decoration}
          onChange={(event) => {
            setLook({
              ...look,
              decoration: event.currentTarget.value === 'lights' ? 'lights' : 'none',
            });
          }}
        />
        {preview ? (
          <Group grow align="stretch" role="group" aria-label="Preview">
            <ThemePreview preset={preview} scheme="light" />
            <ThemePreview preset={preview} scheme="dark" />
          </Group>
        ) : null}
        {error ? (
          <Callout kind="error" title="That did not save">
            {error}
          </Callout>
        ) : null}
        <Text size="sm" tone="quiet">
          The wall checks that every word can be read.
        </Text>
        <Group justify="flex-end">
          <Button kind="quiet" onClick={onClose}>
            Close
          </Button>
          <Button
            disabled={isBusy || name.trim() === ''}
            onClick={() => {
              onSave(name.trim(), look);
            }}
          >
            Save
          </Button>
        </Group>
      </Stack>
    </Dialog>
  );
}
