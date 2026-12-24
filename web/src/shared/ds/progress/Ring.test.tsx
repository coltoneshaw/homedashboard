import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Ring } from './Ring';

describe('Ring', () => {
  it('says the percent by default', () => {
    renderUi(<Ring value={42} label="Saved" />);
    expect(screen.getByRole('img', { name: 'Saved: 42 percent' })).toBeInTheDocument();
    expect(screen.getByText('42%')).toBeInTheDocument();
  });

  it('draws and speaks the words a caller gives', () => {
    renderUi(<Ring value={60} label="Runs" center={{ text: '3 of 5', spoken: '3 of 5 done' }} />);
    expect(screen.getByRole('img', { name: 'Runs: 3 of 5 done' })).toBeInTheDocument();
    expect(screen.getByText('3 of 5')).toBeInTheDocument();
    expect(screen.queryByText('60%')).not.toBeInTheDocument();
  });
});
