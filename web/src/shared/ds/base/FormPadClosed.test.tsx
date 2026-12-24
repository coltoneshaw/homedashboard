import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { PadClosed } from '@/lib/api';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';

interface Draft {
  title: string;
}

/**
A form that sends the way every module's does: it tells the person the server's words when the
send refuses, and says nothing else.
*/
function Sample({ send }: { send: (draft: Draft) => Promise<void> }) {
  const [draft, setDraft] = useState<Draft>({ title: '' });
  const [refusal, setRefusal] = useState<string>();
  return (
    <Form
      fields={[{ kind: 'text', key: 'title', label: 'Title' }]}
      value={draft}
      onChange={setDraft}
      error={refusal}
      onSubmit={async (given) => {
        setRefusal(undefined);
        try {
          await send(given);
        } catch (error: unknown) {
          setRefusal(error instanceof Error ? error.message : 'That did not save.');
          throw error;
        }
      }}
    />
  );
}

describe('a form whose PIN pad was closed', () => {
  it.each([
    { what: 'a pad closed without a PIN', error: new PadClosed(403), says: false },
    { what: 'a refusal with a sentence', error: new Error('A parent must.'), says: true },
  ])(
    'for $what: the sentence shows only when there is one, and what was typed stays',
    async ({ error, says }) => {
      renderUi(
        <Sample
          send={() => {
            throw error;
          }}
        />,
      );
      await userEvent.type(screen.getByRole('textbox', { name: 'Title' }), 'Wash the car');
      await userEvent.click(screen.getByRole('button', { name: /save|add|send|done/i }));
      if (says) expect(await screen.findByText('A parent must.')).toBeVisible();
      else expect(screen.queryByText('That did not work')).not.toBeInTheDocument();
      expect(screen.getByRole('textbox', { name: 'Title' })).toHaveValue('Wash the car');
    },
  );
});
