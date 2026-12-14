import { screen } from '@testing-library/react';
import { Button } from '@mantine/core';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { AdminPage } from './AdminPage';

describe('AdminPage', () => {
  it('shows its title, its actions and its content', () => {
    renderUi(
      <AdminPage title="People" actions={<Button>Add a person</Button>}>
        <p>Four people</p>
      </AdminPage>,
      { theme: 'admin' },
    );
    expect(screen.getByRole('heading', { level: 2, name: 'People' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add a person' })).toBeInTheDocument();
    expect(screen.getByText('Four people')).toBeInTheDocument();
  });

  it('needs no actions', () => {
    renderUi(
      <AdminPage title="Integrations">
        <p>Nothing connected</p>
      </AdminPage>,
      { theme: 'admin' },
    );
    expect(screen.getByRole('heading', { name: 'Integrations' })).toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });
});
