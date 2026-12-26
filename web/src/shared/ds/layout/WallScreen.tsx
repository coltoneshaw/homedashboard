import { Box, Stack, useComputedColorScheme } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { useLayoutEffect } from 'react';
import type { ReactNode } from 'react';
import { remember } from '@/lib/remembered';
import { useIsFirstLoad } from '@/lib/useIsFirstLoad';
import { everyday } from '../theme/presets';
import type { WallPreset } from '../theme/presets';
import { ThemedMantine } from '../theme/ThemedMantine';
import { pick } from '../internal/pick';
import { Dock } from './Dock';
import { HeaderTools } from './headerTools';
import classes from './WallScreen.module.css';
import type { DockAdd, DockFaces, DockHere, DockItem } from './Dock';

interface ScreenPerson {
  id: number;
  name: string;
  color: string;
  left: number;
}

interface WallScreenProperties {
  /**
  The path of this screen, to mark it in the dock.
  */
  active: string;
  /**
  The screens the dock leads to.
  */
  nav: readonly DockItem[];
  /**
  Called with a screen's address when someone is about to open it from the
  dock: a pointer over it, a focus, a touch starting.
  */
  onIntent?: (to: string) => void;
  /**
  The faces in the dock, each with how many things they have left.
  */
  people: readonly ScreenPerson[];
  /**
  The top of the screen: a WallHeader or a PageBar.
  */
  header: ReactNode;
  /**
  Where Pages and My page lead on this screen. Left out, each person's dashboard.
  */
  faces?: DockFaces;
  /**
  Who is here, and what a face and Done do. Left out, nobody.
  */
  here?: DockHere;
  /**
  Read to me in the dock, and whether it is on. Left out, the dock has none.
  */
  reading?: { onToggleReading: () => void; isReading: boolean };
  /**
  Talk to me in the dock: what pressing it does. Left out, the dock has none.
  */
  onTalk?: () => void;
  /**
  What the dock's Add list offers. Empty or left out, the dock has no Add.
  */
  adds?: readonly DockAdd[];
  /**
  What the person signed in can set for this screen, under More in the dock.
  Left out, nothing.
  */
  personControls?: ReactNode;
  /**
  Controls for the far end of the header, whichever header the screen uses.
  They fold under More when the header is narrow.
  */
  tools?: ReactNode;
  /**
  What wants the household's attention in the header row: the bell, an old
  page. It never folds.
  */
  says?: ReactNode;
  /**
  What the header row can spare: the sound pill. It goes under More last,
  only when the title would lose its room.
  */
  spare?: ReactNode;
  /**
  The screen's keys in the header row: a parent's PIN, the lock. They go
  under More with the page's actions.
  */
  status?: ReactNode;
  /**
  The theme to draw with. Left out, Everyday.
  */
  preset?: WallPreset;
  children: ReactNode;
}

/**
The frame every wall screen sits in: the theme, the header, the screen's
tiles, and the dock held at the bottom. A screen gives it a header and its
content and nothing else.
*/
export function WallScreen({
  active,
  nav,
  onIntent,
  people,
  header,
  faces,
  here,
  reading,
  onTalk,
  adds,
  personControls,
  tools,
  says,
  spare,
  status,
  preset = everyday,
  children,
}: WallScreenProperties) {
  const { ref: bandReference, height: bandHeight } = useElementSize<HTMLDivElement>();
  const isBusy = useIsFirstLoad();
  return (
    <ThemedMantine surface={preset}>
      <KeepsGround theme={preset.key} />
      <Stack
        component="main"
        aria-busy={isBusy || undefined}
        p={{ base: 'md', sm: 'xl' }}
        pt="lg"
        pb={0}
        gap="md"
        className={pick(classes, 'screen')}
      >
        <Box data-screen-header>
          <HeaderTools value={{ says, spare, status, tools }}>{header}</HeaderTools>
        </Box>
        {children}
        <Box aria-hidden className={pick(classes, 'room')} h={bandHeight} />
        <Box ref={bandReference} className={pick(classes, 'band')}>
          <Dock
            active={active}
            items={nav}
            {...(onIntent && { onIntent })}
            people={people}
            {...(faces ? { faces } : {})}
            {...(here ? { here } : {})}
            {...(reading ?? {})}
            {...(onTalk && { onTalk })}
            {...(adds && { adds })}
            {...(personControls !== undefined && { personControls })}
          />
        </Box>
      </Stack>
    </ThemedMantine>
  );
}

/**
Where the page's own background is kept, for `public/ground.js` to paint
before the app has drawn anything.
*/
const GROUND = 'wall.ground';

/**
Paints the page behind the wall in the wall's own background, and keeps the
color for the next load: a moment with no wall drawn (a reload, a new
version, a page that is slow to draw) shows the theme's ground, light or
dark, never white.
*/
function KeepsGround({ theme }: { theme: string }) {
  const scheme = useComputedColorScheme('light');
  useLayoutEffect(() => {
    const color = getComputedStyle(document.body).backgroundColor;
    // Nothing painted yet, or see-through: nothing to keep.
    if (color === '' || color.endsWith(', 0)')) return;
    document.documentElement.style.backgroundColor = color;
    remember(GROUND, color);
  }, [theme, scheme]);
  return null;
}
