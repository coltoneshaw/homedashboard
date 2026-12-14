import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { NotesPage } from './NotesPage';

const note = { id: 1, body: 'first note', createdAt: '2026-01-02T03:04:05Z' };

describe('NotesPage', () => {
  it('lists notes', async () => {
    stubApi({ 'GET /api/v1/notes': () => json({ notes: [note] }) });
    renderUi(<NotesPage />);
    expect(await screen.findByText('first note')).toBeInTheDocument();
  });

  it('says so when there are none', async () => {
    stubApi({ 'GET /api/v1/notes': () => json({ notes: [] }) });
    renderUi(<NotesPage />);
    expect(await screen.findByText('No notes yet.')).toBeInTheDocument();
  });

  // The error branch must render, not spin: the failure QueryState exists for.
  it('shows the server error instead of spinning', async () => {
    stubApi({
      'GET /api/v1/notes': () =>
        json({ title: 'Internal Server Error', detail: 'internal error' }, 500),
    });
    renderUi(<NotesPage />);
    expect(await screen.findByRole('alert')).toHaveTextContent('internal error');
  });

  it('only enables Add once there is something to add', async () => {
    stubApi({ 'GET /api/v1/notes': () => json({ notes: [] }) });
    renderUi(<NotesPage />);
    const add = await screen.findByRole('button', { name: 'Add' });
    expect(add).toBeDisabled();
    await userEvent.type(screen.getByLabelText('New note'), 'hello');
    expect(add).toBeEnabled();
  });
});
