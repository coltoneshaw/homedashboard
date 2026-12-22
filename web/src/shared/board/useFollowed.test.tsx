import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Text } from '@/shared/ds';
import { defineModule } from './module';
import type { Metric } from './metric';
import { useFollowed } from './useFollowed';
import { WidgetTile } from './WidgetTile';

const pot: Metric = {
  id: 'pot',
  name: 'Camp pot',
  place: 'Money',
  type: 'limit',
  progress: { kind: 'number', value: 3, target: 5, unit: 'jobs' },
  status: 'on-track',
};

function Tile({ id }: { id: string }) {
  const followed = useFollowed(id);
  return (
    <WidgetTile label="Linked" followed={followed} ifUnlinked={<Text>By hand</Text>}>
      {(metric) => <Text>{`Value ${metric.name}`}</Text>}
    </WidgetTile>
  );
}

const moduleReading = (read: () => Promise<readonly Metric[]>) =>
  defineModule({ id: 'money', name: 'Money', metrics: { queryKey: ['money', 'metrics'], read } });

describe('useFollowed', () => {
  it('is unlinked when nothing is followed', () => {
    renderUi(<Tile id="" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(screen.getByText('By hand')).toBeVisible();
  });

  it('is loading, then the value', async () => {
    renderUi(<Tile id="pot" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByText('Value Camp pot')).toBeVisible();
  });

  it('is gone when the number is not sent', async () => {
    renderUi(<Tile id="closed" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(await screen.findByText('This is no longer there')).toBeVisible();
  });

  it('is gone when no module sends numbers', async () => {
    renderUi(<Tile id="pot" />, { modules: [] });
    expect(await screen.findByText('This is no longer there')).toBeVisible();
  });

  it('has failed when the module cannot be reached, and tries again', async () => {
    let isUp = false;
    const read = () =>
      isUp ? Promise.resolve([pot]) : Promise.reject(new Error('Money is down.'));
    renderUi(<Tile id="pot" />, { modules: [moduleReading(read)] });
    expect(await screen.findByRole('alert')).toHaveTextContent('Money is down.');
    isUp = true;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Value Camp pot')).toBeVisible();
  });
});
