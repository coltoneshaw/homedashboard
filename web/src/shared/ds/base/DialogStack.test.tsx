import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Dialog } from './Dialog';

function Stacked() {
  const [isPadOpen, setPadOpen] = useState(false);
  return (
    <Dialog opened onClose={() => undefined} title="Add job">
      <button
        type="button"
        onClick={() => {
          setPadOpen(true);
        }}
      >
        Save
      </button>
      <Dialog
        isAbove
        opened={isPadOpen}
        onClose={() => {
          setPadOpen(false);
        }}
        title="Parent's PIN"
      >
        <button type="button">4</button>
      </Dialog>
    </Dialog>
  );
}

const layerOf = (dialog: HTMLElement) =>
  Number(
    dialog.closest<HTMLElement>('.mantine-Modal-root')?.style.getPropertyValue('--mb-z-index') ||
      '200',
  );

describe('a pad the platform opens over a dialog', () => {
  it('is the top layer, takes focus, and gives the dialog back unchanged when it closes', async () => {
    renderUi(<Stacked />);
    const form = await screen.findByRole('dialog', { name: 'Add job' });
    await userEvent.click(within(form).getByRole('button', { name: 'Save' }));
    const pad = await screen.findByRole('dialog', { name: "Parent's PIN" });
    // Above the dialog that asked for it, whichever was added to the page first.
    expect(layerOf(pad)).toBeGreaterThan(layerOf(form));
    await waitFor(() => {
      expect(pad.contains(document.activeElement)).toBe(true);
    });
    // The dialog under it is still there and the pad can be put away.
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
    });
    expect(screen.getByRole('dialog', { name: 'Add job' })).toBeVisible();
    await waitFor(() => {
      expect(form.contains(document.activeElement)).toBe(true);
    });
  });
});
