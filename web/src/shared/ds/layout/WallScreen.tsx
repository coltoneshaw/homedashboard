import { Box, Stack } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { everyday } from '../theme/presets';
import type { WallPreset } from '../theme/presets';
import { ThemedMantine } from '../theme/ThemedMantine';
import { pick } from '../internal/pick';
import { Dock } from './Dock';
import { HeaderTools } from './headerTools';
import classes from './WallScreen.module.css';
import type { DockFaces, DockHere, DockItem } from './Dock';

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
  Controls for the far end of the header, whichever header the screen uses.
  They fold under More when the header is narrow.
  */
  tools?: ReactNode;
  /**
  What the screen says about itself in the header row at every width: the
  sound pill, a parent's PIN, the lock.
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
  people,
  header,
  faces,
  here,
  tools,
  status,
  preset = everyday,
  children,
}: WallScreenProperties) {
  const [isReading, setIsReading] = useState(false);
  const { ref: bandReference, height: bandHeight } = useElementSize<HTMLDivElement>();
  return (
    <ThemedMantine surface={preset}>
      <Stack
        p={{ base: 'md', sm: 'xl' }}
        pt="lg"
        pb={0}
        gap="md"
        className={pick(classes, 'screen')}
      >
        <Box data-screen-header>
          <HeaderTools value={{ status, tools }}>{header}</HeaderTools>
        </Box>
        {children}
        <Box aria-hidden className={pick(classes, 'room')} h={bandHeight} />
        <Box ref={bandReference} className={pick(classes, 'band')}>
          <Dock
            active={active}
            items={nav}
            people={people}
            isReading={isReading}
            onToggleReading={() => {
              setIsReading((previous) => !previous);
            }}
            onTalk={() => undefined}
            {...(faces ? { faces } : {})}
            {...(here ? { here } : {})}
          />
        </Box>
      </Stack>
    </ThemedMantine>
  );
}
