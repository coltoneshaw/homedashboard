import { Drawer } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './BottomSheet.module.css';

interface BottomSheetProperties {
  opened: boolean;
  onClose: () => void;
  /**
  What it holds: "Add".
  */
  title: string;
  children: ReactNode;
}

/**
A short list that rises from the bottom of a phone, with round top corners,
for a menu a wall opens beside its button. It closes on Escape, on the cross
and on a press outside. For a question use `Dialog`.
*/
export function BottomSheet({ opened, onClose, title, children }: BottomSheetProperties) {
  return (
    <Drawer
      opened={opened}
      onClose={onClose}
      position="bottom"
      size="auto"
      title={title}
      closeButtonProps={{ 'aria-label': 'Close' }}
      classNames={{ content: pick(classes, 'sheet') }}
    >
      {children}
    </Drawer>
  );
}
