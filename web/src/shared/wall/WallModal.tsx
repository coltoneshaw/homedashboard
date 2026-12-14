import { Modal } from '@mantine/core';
import type { ReactNode } from 'react';
import classes from './WallModal.module.css';
import { cx } from './cx';

interface WallModalProperties {
  opened: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
}

/**
A dialog in the Blocks style: confirmations, QR codes, notices, pickers.

It is Mantine's modal for the parts that are hard to get right (focus, Escape,
the dialog role) with the wall's look. It renders in place, not in a portal, so
it stays inside the wall root: it keeps the tokens, it scales with the canvas,
and Read to me still hears taps inside it.
*/
export function WallModal({ opened, onClose, title, children }: WallModalProperties) {
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={title}
      centered
      withinPortal={false}
      size="auto"
      padding={0}
      closeButtonProps={{ 'aria-label': 'Close' }}
      classNames={{
        root: cx(classes, 'root'),
        overlay: cx(classes, 'overlay'),
        inner: cx(classes, 'inner'),
        content: cx(classes, 'content'),
        header: cx(classes, 'header'),
        title: cx(classes, 'title'),
        close: cx(classes, 'close'),
        body: cx(classes, 'body'),
      }}
    >
      {children}
    </Modal>
  );
}
