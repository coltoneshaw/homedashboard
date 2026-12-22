import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { PersonAvatar } from './PersonAvatar';

const [alex] = samplePeople;

describe('PersonAvatar', () => {
  it('shows the initial', () => {
    renderUi(<PersonAvatar name={alex.name} color={alex.color} />);
    expect(screen.getByText('A')).toBeVisible();
  });

  it('shows how many things are left', () => {
    renderUi(<PersonAvatar name={alex.name} color={alex.color} left={3} />);
    expect(screen.getByLabelText('Alex, 3 left')).toBeVisible();
    expect(screen.getByText('3')).toBeVisible();
  });

  it('hides the badge at zero', () => {
    renderUi(<PersonAvatar name={alex.name} color={alex.color} left={0} />);
    expect(screen.queryByText('0')).not.toBeInTheDocument();
  });
});
