import type { ComponentProps } from 'react';
import { WallScreen } from '@/shared/ds';
import { useRegistry } from './registry';
import { useOpenSheet } from './useOpenSheet';

/**
Every sheet the modules offer, kept mounted. The one the address names is given its subject.
*/
function SheetHost() {
  const { sheets } = useRegistry();
  const { openId, subject, close } = useOpenSheet();
  return sheets.map((sheet) => (
    <sheet.Component
      key={sheet.id}
      subject={sheet.id === openId ? subject : undefined}
      onClose={close}
    />
  ));
}

/**
A wall screen as the shell draws it: the frame from the design system, the
dock filled from the modules that are switched on, and every module's
sheets ready to open.
*/
export function Screen({ children, ...frame }: Omit<ComponentProps<typeof WallScreen>, 'nav'>) {
  const { nav } = useRegistry();
  return (
    <WallScreen nav={nav} {...frame}>
      {children}
      <SheetHost />
    </WallScreen>
  );
}
