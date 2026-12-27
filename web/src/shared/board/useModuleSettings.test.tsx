import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { moduleSettings } from '@/test/wireFixtures';
import { useModuleSettings, useSaveModuleSettings } from './useModuleSettings';

interface MealSettings {
  store: string;
}

const parse = (stored: unknown): MealSettings => {
  const store =
    typeof stored === 'object' && stored !== null && 'store' in stored ? stored.store : undefined;
  return { store: typeof store === 'string' ? store : 'Costco' };
};

function Probe() {
  const settings = useModuleSettings('meals', parse);
  const save = useSaveModuleSettings<MealSettings>('meals');
  return (
    <>
      <p>{`Shops at ${settings.store}`}</p>
      {save.error ? <p role="alert">{save.error.message}</p> : null}
      <button
        type="button"
        onClick={() => {
          save.mutate({ store: 'Aldi' });
        }}
      >
        Change
      </button>
    </>
  );
}

describe('useModuleSettings', () => {
  it('gives the defaults with no server, and for a shape it does not know', async () => {
    renderUi(<Probe />);
    expect(screen.getByText('Shops at Costco')).toBeVisible();

    stubApi({ 'GET /modules/{id}/settings': () => moduleSettings({ settings: { store: 7 } }) });
    renderUi(<Probe />);
    expect(await screen.findAllByText('Shops at Costco')).toHaveLength(2);
  });

  it('reads what is stored, and shows what was saved at once', async () => {
    let sent: unknown;
    stubApi({
      'GET /modules/{id}/settings': () => moduleSettings({ settings: { store: "Trader Joe's" } }),
      'PUT /modules/{id}/settings': ({ body }) => {
        sent = body;
        return body;
      },
    });
    renderUi(<Probe />);
    expect(await screen.findByText("Shops at Trader Joe's")).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Change' }));
    expect(await screen.findByText('Shops at Aldi')).toBeVisible();
    expect(sent).toEqual({ settings: { store: 'Aldi' } });
  });

  it('says why when the save is refused', async () => {
    stubApi({
      'GET /modules/{id}/settings': () => moduleSettings({ settings: {} }),
      'PUT /modules/{id}/settings': () => refuse(403, 'A parent has to do this.'),
    });
    renderUi(<Probe />);
    await userEvent.click(await screen.findByRole('button', { name: 'Change' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(/parent/i);
    expect(screen.getByText('Shops at Costco')).toBeVisible();
  });
});
