import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { lookColors } from '../theme/lookColors';
import { ColorPicker } from './ColorPicker';

function Picking({ seen }: { seen: string[] }) {
  const [value, setValue] = useState('#2b3a67');
  return (
    <ColorPicker
      label="Primary"
      colors={lookColors.primary}
      value={value}
      onChange={(next) => {
        seen.push(next);
        setValue(next);
      }}
    />
  );
}

describe('ColorPicker', () => {
  it('offers named colors, marks the picked one, and has no field to type in', () => {
    renderUi(<Picking seen={[]} />);
    expect(screen.getByRole('radio', { name: 'Navy' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Plum' })).not.toBeChecked();
    expect(screen.queryByRole('textbox')).toBeNull();
  });

  it('picks by tap and by arrow keys', async () => {
    const seen: string[] = [];
    renderUi(<Picking seen={seen} />);
    await userEvent.click(screen.getByRole('radio', { name: 'Plum' }));
    expect(screen.getByRole('radio', { name: 'Plum' })).toBeChecked();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('radio', { name: 'Pine' })).toBeChecked();
    await userEvent.keyboard('{ArrowLeft}{ArrowLeft}');
    expect(screen.getByRole('radio', { name: 'Navy' })).toBeChecked();
    expect(seen).toEqual(['#4a2c5a', '#1f4d3a', '#4a2c5a', '#2b3a67']);
  });
});
