import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { CheckRow } from './CheckRow';
import { Pill } from './Pill';

describe('CheckRow', () => {
  it('is an unticked checkbox named by its title', () => {
    renderUi(<CheckRow size="sm" title="Feed the dogs" done={false} onToggle={vi.fn()} />);
    expect(screen.getByRole('checkbox', { name: 'Feed the dogs' })).not.toBeChecked();
  });

  it('is ticked when done', () => {
    renderUi(<CheckRow size="md" title="Make my bed" done onToggle={vi.fn()} />);
    expect(screen.getByRole('checkbox', { name: /Make my bed/ })).toBeChecked();
  });

  it('calls onToggle when the row is tapped', async () => {
    const onToggle = vi.fn();
    renderUi(
      <CheckRow
        size="lg"
        title="Feed the dogs"
        sub="Before school"
        done={false}
        onToggle={onToggle}
      />,
    );
    await userEvent.click(screen.getByText('Before school'));
    expect(onToggle).toHaveBeenCalledTimes(1);
  });

  it('waits while a tick is being saved', async () => {
    const onToggle = vi.fn();
    renderUi(<CheckRow size="sm" title="Feed the dogs" done={false} busy onToggle={onToggle} />);
    const row = screen.getByRole('checkbox', { name: 'Feed the dogs' });
    expect(row).toHaveAttribute('aria-busy', 'true');
    await userEvent.click(row);
    expect(onToggle).not.toHaveBeenCalled();
  });

  it('shows what trails it and carries a sentence for Read to me', () => {
    renderUi(
      <CheckRow
        size="md"
        title="Feed the dogs"
        done={false}
        onToggle={vi.fn()}
        textSize="kid"
        circleColor="#9be7b8"
        say="Feed the dogs. For Philip."
        trailing={
          <Pill tone="accent" size="md">
            Weekly
          </Pill>
        }
      />,
    );
    expect(screen.getByText('Weekly')).toBeInTheDocument();
    expect(screen.getByRole('checkbox')).toHaveAttribute('data-say', 'Feed the dogs. For Philip.');
  });
});
