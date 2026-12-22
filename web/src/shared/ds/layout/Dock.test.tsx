import { IconSun, IconTarget } from '@tabler/icons-react';
import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { Dock } from './Dock';

function renderDock(isReading = false) {
  const onToggleReading = vi.fn();
  const onTalk = vi.fn();
  renderUi(
    <Dock
      active="/goals"
      items={[
        { to: '/today', label: 'Today', icon: IconSun },
        { to: '/goals', label: 'Goals', icon: IconTarget },
      ]}
      people={samplePeople}
      isReading={isReading}
      onToggleReading={onToggleReading}
      onTalk={onTalk}
    />,
  );
  return { onToggleReading, onTalk };
}

describe('Dock', () => {
  it('marks the screen being shown', () => {
    renderDock();
    expect(screen.getByRole('link', { name: 'Goals' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Today' })).not.toHaveAttribute('aria-current');
  });

  it('links each face to that person', () => {
    renderDock();
    expect(screen.getByRole('link', { name: "Fi's day" })).toHaveAttribute('href', '/me/3');
  });

  it('toggles reading aloud and starts talking', async () => {
    const { onToggleReading, onTalk } = renderDock(true);
    const read = screen.getByRole('button', { name: 'Read to me' });
    expect(read).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(read);
    await userEvent.click(screen.getByRole('button', { name: 'Talk to me' }));
    expect(onToggleReading).toHaveBeenCalledOnce();
    expect(onTalk).toHaveBeenCalledOnce();
  });

  it('fades the right edge only while there is more to scroll to', () => {
    const sizes = { scrollWidth: 600, clientWidth: 300 };
    const spies = (['scrollWidth', 'clientWidth'] as const).map((key) =>
      vi.spyOn(HTMLElement.prototype, key, 'get').mockImplementation(() => sizes[key]),
    );
    try {
      renderDock();
      const row = screen.getByRole('navigation').querySelector('[data-more]');
      if (!row) throw new Error('no dock row');
      expect(row).toHaveAttribute('data-more', 'true');
      row.scrollLeft = 300;
      fireEvent.scroll(row);
      expect(row).toHaveAttribute('data-more', 'false');
      row.scrollLeft = 100;
      fireEvent.scroll(row);
      expect(row).toHaveAttribute('data-more', 'true');
    } finally {
      for (const spy of spies) spy.mockRestore();
    }
  });
});
