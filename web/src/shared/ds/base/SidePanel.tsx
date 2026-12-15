import { Drawer } from '@mantine/core';
import { useLocalStorage } from '@mantine/hooks';
import { useState } from 'react';
import type { KeyboardEvent, PointerEvent, ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './SidePanel.module.css';

const NARROWEST = 360;
const STEP = 40;

interface SidePanelProperties {
  opened: boolean;
  onClose: () => void;
  /**
  What it is showing: the thing that was opened.
  */
  title: ReactNode;
  /**
  A name for this panel, lower-case: its width is remembered under it.
  */
  name: string;
  /**
  How wide it starts, in pixels.
  */
  width?: number;
  children: ReactNode;
}

/**
A panel that slides in from the right beside the page, for looking closely
at one thing out of a list without leaving the list. The page stays in use
behind it; it is dragged wider or narrower by its left edge (or with the
arrow keys on that edge), remembers its width, and closes on Escape or the
cross. For a question use `Dialog`; for a whole screen use a sheet.
*/
export function SidePanel({
  opened,
  onClose,
  title,
  name,
  width = 560,
  children,
}: SidePanelProperties) {
  const [kept, setKept] = useLocalStorage({ key: `side-panel:${name}`, defaultValue: width });
  const [isDragging, setIsDragging] = useState(false);
  const widest = Math.max(NARROWEST, innerWidth - 80);
  const within = (wanted: number) => Math.min(Math.max(wanted, NARROWEST), widest);
  const size = within(kept);
  const resize = (next: number) => {
    setKept(Math.round(within(next)));
  };
  const onDrag = (event: PointerEvent<HTMLDivElement>) => {
    if (isDragging) resize(innerWidth - event.clientX);
  };
  const onKey = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === 'ArrowLeft') resize(size + STEP);
    else if (event.key === 'ArrowRight') resize(size - STEP);
  };
  return (
    <Drawer
      opened={opened}
      onClose={onClose}
      title={title}
      position="right"
      size={size}
      withOverlay={false}
      lockScroll={false}
      closeOnClickOutside={false}
      trapFocus={false}
      shadow="xl"
      closeButtonProps={{ 'aria-label': 'Close the panel' }}
    >
      {/* eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- a focusable separator with a value is ARIA's window splitter, which is a widget */}
      <div
        className={pick(classes, 'handle')}
        role="separator"
        aria-orientation="vertical"
        aria-label="Resize the panel"
        aria-valuenow={size}
        aria-valuemin={NARROWEST}
        aria-valuemax={widest}
        // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- the splitter is moved with the arrow keys, so it takes focus
        tabIndex={0}
        data-dragging={isDragging}
        onPointerDown={(event) => {
          event.currentTarget.setPointerCapture(event.pointerId);
          setIsDragging(true);
        }}
        onPointerMove={onDrag}
        onPointerUp={() => {
          setIsDragging(false);
        }}
        onPointerCancel={() => {
          setIsDragging(false);
        }}
        onKeyDown={onKey}
      />
      {children}
    </Drawer>
  );
}
