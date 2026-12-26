import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import type { ThemeLook } from '@/lib/wire';
import { framedParameter, presetOf, presetOfLook, presetOfTheme } from '@/shared/ds';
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
/**
A look tried on this screen only, named in its own address (`?trial=`), and only
inside a frame, so a typed address on the wall changes nothing. Bad or partial
JSON is ignored and the server's preset is drawn. It is read here and nowhere else, kept nowhere and sent nowhere: another screen has
its own address, so it never sees it.
*/
/*
 * The server's own limit on a theme's name and banner greeting.
 */
const TRIAL_TEXT_MAX = 40;

const cut = (value: unknown): string =>
  typeof value === 'string' ? value.slice(0, TRIAL_TEXT_MAX) : '';

function trialOf(): { name: string; look: ThemeLook } | undefined {
  const raw = framedParameter('trial');
  if (!raw) return undefined;
  try {
    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== 'object' || parsed === null) return undefined;
    const { name, look } = parsed as { name?: unknown; look?: unknown };
    if (typeof name !== 'string' || typeof look !== 'object' || look === null) return undefined;
    const tried = look as ThemeLook;
    const banner = tried.banner
      ? { banner: { ...tried.banner, greeting: cut(tried.banner.greeting) } }
      : {};
    return { name: cut(name), look: { ...tried, ...banner } };
  } catch {
    return undefined;
  }
}

export function useWallPreset(): WallPreset {
  const themes = useThemes();
  const tried = useTriedTheme();
  const trial = trialOf();
  if (trial) {
    const preset = presetOfLook(trial.look, { key: 'trial', name: trial.name });
    if (preset) return preset;
  }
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
