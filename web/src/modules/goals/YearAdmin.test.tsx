import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { sampleYear } from './goalsFixtures';
import { YearAdmin } from './YearAdmin';

describe('YearAdmin', () => {
  it('saves the words for the year only when none is empty', async () => {
    renderUi(<YearAdmin />, { surface: 'admin' });
    const word = screen.getByRole('textbox', { name: 'The year’s word' });
    expect(word).toHaveValue(sampleYear.word);
    await userEvent.clear(word);
    await userEvent.click(screen.getByRole('button', { name: 'Save our year' }));
    expect(screen.getByText('The word is needed')).toBeVisible();
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
    await userEvent.type(word, 'Steady');
    await userEvent.clear(screen.getByRole('textbox', { name: 'Third pillar' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Third pillar' }), 'Family');
    await userEvent.click(screen.getByRole('button', { name: 'Save our year' }));
    expect(screen.getByText('Saved')).toBeVisible();
  });
});
