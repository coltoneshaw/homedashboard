import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import type { Themes } from '@/lib/wire';
import { presetOf } from '@/shared/ds';
import type { WallPreset } from '@/shared/ds';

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
      const themes = await apiJson<Themes>('GET', '/themes');
      remember(REMEMBERED, themes.active);
      return themes;
    },
    retry: false,
    staleTime: 30_000,
  });
}

/**
The theme to draw a wall screen with. It is the design system's preset for
the key the server names. Until the server answers it is the one this
screen last drew, so the wall does not open in one theme and change to
another; with no server, or a key this build cannot draw, it is Everyday.
*/
export function useWallPreset(): WallPreset {
  const themes = useThemes();
  if (themes.data) return presetOf(themes.data.active);
  return presetOf(themes.isPending ? remembered(REMEMBERED) : undefined);
}
