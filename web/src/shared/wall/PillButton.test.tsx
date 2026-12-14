import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Icon } from './Icon';
import { PillButton } from './PillButton';

describe('PillButton', () => {
  it('calls onPress when tapped', async () => {
    const onPress = vi.fn();
    renderUi(
      <PillButton variant="dark" size="md" onPress={onPress}>
        I finished a book
      </PillButton>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'I finished a book' }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('does nothing while disabled', async () => {
    const onPress = vi.fn();
    renderUi(
      <PillButton variant="accent" size="xl" onPress={onPress} disabled>
        Spin
      </PillButton>,
    );
    const button = screen.getByRole('button', { name: 'Spin' });
    expect(button).toBeDisabled();
    await userEvent.click(button);
    expect(onPress).not.toHaveBeenCalled();
  });

  it('carries a sentence for Read to me, and an icon', () => {
    const { container } = renderUi(
      <PillButton
        variant="outlineOnDark"
        size="sm"
        onPress={vi.fn()}
        say="Send this recipe to a phone."
        icon={<Icon name="plus" size={20} />}
      >
        Send to phone
      </PillButton>,
    );
    expect(screen.getByRole('button', { name: 'Send to phone' })).toHaveAttribute(
      'data-say',
      'Send this recipe to a phone.',
    );
    expect(container.querySelector('[data-icon="plus"]')).toBeInTheDocument();
  });
});
