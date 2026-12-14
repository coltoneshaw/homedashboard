import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { QrCode } from './QrCode';

describe('QrCode', () => {
  it('draws a code named for what it opens', () => {
    renderUi(
      <QrCode value="http://dashboard.test/enroll#hdd_abc" label="Enrol link for Kitchen tablet" />,
      { theme: 'admin' },
    );
    const code = screen.getByRole('img', { name: 'Enrol link for Kitchen tablet' });
    expect(code).toHaveAttribute('width', '220');
    expect(code.querySelectorAll('path').length).toBeGreaterThan(0);
  });

  it('draws a different code for a different address, at the size asked', () => {
    const modules = (name: string) =>
      screen.getByRole('img', { name }).querySelectorAll('path')[1]?.getAttribute('d');
    renderUi(
      <>
        <QrCode value="http://dashboard.test/a" label="First" size={120} />
        <QrCode value="http://dashboard.test/b" label="Second" size={120} />
      </>,
      { theme: 'admin' },
    );
    expect(screen.getByRole('img', { name: 'Second' })).toHaveAttribute('width', '120');
    expect(modules('First')).toBeTruthy();
    expect(modules('Second')).not.toBe(modules('First'));
  });
});
