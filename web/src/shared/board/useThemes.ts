import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import { presetOf, presetOfTheme } from '@/shared/ds';
import type { WallPreset } from '@/shared/ds';
import { useTriedTheme } from './triedTheme';

const REMEMBERED = 'wall.theme';

/**
Which theme the wall is drawn with, and why: the one a parent is showing,
the one whose dates today is in, or Everyday. The server decides, so every
screen in the house agrees, and it changes on all of them at once: when a
parent picks one, and at midnight when a run begins or ends.
*/
export function useThemes() {
  return useQuery({
    queryKey: qk.themes.list(),
    queryFn: async () => {
      const themes = await api('GET /themes');
      remember(REMEMBERED, themes.active);
      return themes;
    },
    retry: false,
  });
}

/**
The theme to draw a wall screen with. It is the design system's preset for
the key the server names, or a custom theme's own look. Until the server answers it is the one this
screen last drew, so the wall does not open in one theme and change to
another; with no server, or a key this build cannot draw, it is Everyday.
*/
export function useWallPreset(): WallPreset {
  const themes = useThemes();
  const tried = useTriedTheme();
  if (tried) return tried;
  if (themes.data) {
    const { active } = themes.data;
    return presetOfTheme(
      themes.data.themes.find((theme) => theme.key === active),
      active,
    );
  }
  return presetOf(themes.isPending ? remembered(REMEMBERED) : undefined);
}
