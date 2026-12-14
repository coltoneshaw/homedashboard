import { MantineThemeProvider } from '@mantine/core';
import { useState } from 'react';
import { Outlet, useLocation } from 'react-router';
import { SetupNeeded } from '@/features/setup/SetupNeeded';
import { useActiveTheme } from '@/features/themes/useActiveTheme';
import { Dock } from '@/shared/layout/Dock';
import { WallCanvas } from '@/shared/layout/WallCanvas';
import { activeDockItem } from '@/shared/layout/dockItems';
import { usePeople } from '@/shared/people/usePeople';
import { ReadAloudProvider } from '@/shared/read/ReadAloudProvider';
import { StepUpProvider } from '@/shared/session/StepUpProvider';
import { useIdleReturn } from '@/shared/session/useIdleReturn';
import { useSession } from '@/shared/session/useSession';
import { ThemeProvider } from '@/shared/theme/ThemeProvider';
import { TopDecoration } from '@/shared/theme/TopDecoration';
import { wallMantineTheme } from '@/shared/theme/wallTheme';
import { WallModal } from '@/shared/wall/WallModal';

/**
The frame around every wall screen: the active theme, Read to me, the canvas
that scales the board to the screen, the dock, the PIN pad, and the rules for
going back to the family view when nobody is there.

A browser that has not been enrolled sees how to set it up instead.
*/
export function WallLayout() {
  const { authenticated } = useSession();
  return authenticated ? <ThemedWall /> : <SetupNeeded />;
}

function ThemedWall() {
  const theme = useActiveTheme();
  return (
    <ThemeProvider theme={theme}>
      <MantineThemeProvider theme={wallMantineTheme}>
        <ReadAloudProvider>
          <WallShell />
        </ReadAloudProvider>
      </MantineThemeProvider>
    </ThemeProvider>
  );
}

function WallShell() {
  useIdleReturn();
  const { pathname } = useLocation();
  const people = usePeople();
  const [talking, setTalking] = useState(false);
  const me = /^\/me\/(\d+)/.exec(pathname)?.[1];

  return (
    <WallCanvas
      decoration={<TopDecoration peopleColors={people.data?.map((person) => person.color) ?? []} />}
      dock={
        <Dock
          active={activeDockItem(pathname)}
          me={me === undefined ? undefined : Number(me)}
          onTalk={() => {
            setTalking(true);
          }}
        />
      }
    >
      <StepUpProvider variant="wall">
        <Outlet />
      </StepUpProvider>
      <WallModal
        opened={talking}
        onClose={() => {
          setTalking(false);
        }}
        title="Talk to me"
      >
        <p>Talking to the dashboard is not connected yet. It needs Home Assistant.</p>
      </WallModal>
    </WallCanvas>
  );
}
