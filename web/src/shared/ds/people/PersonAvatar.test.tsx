import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { PersonAvatar } from './PersonAvatar';

const [colton] = samplePeople;

describe('PersonAvatar', () => {
  it('shows the initial', () => {
    renderUi(<PersonAvatar name={colton.name} color={colton.color} />);
    expect(screen.getByText('C')).toBeVisible();
  });

  it('shows how many things are left', () => {
    renderUi(<PersonAvatar name={colton.name} color={colton.color} left={3} />);
    expect(screen.getByLabelText('Colton, 3 left')).toBeVisible();
    expect(screen.getByText('3')).toBeVisible();
  });

  it('hides the badge at zero', () => {
    renderUi(<PersonAvatar name={colton.name} color={colton.color} left={0} />);
    expect(screen.queryByText('0')).not.toBeInTheDocument();
  });
});
