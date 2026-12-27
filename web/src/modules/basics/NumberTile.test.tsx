import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { OutputAnswer } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { NumberTile } from './BasicTiles';

const miles: OutputAnswer = {
  key: 'fitness.miles',
  standing: 'ok',
  name: 'Miles run',
  unit: { kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 },
  valueMilli: 4000,
  words: '',
  detail: '',
};

describe('a number', () => {
  it('follows one person’s miles, named for them', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs/read': () => ({ answers: [miles] }),
    });
    renderUi(
      <NumberTile
        settings={{
          title: '',
          follow: { key: 'fitness.miles', personId: 2, window: 'week' },
          value: 0,
          caption: '',
        }}
        size="2x1"
      />,
    );
    expect(await screen.findByText('4')).toBeInTheDocument();
    expect(screen.getByText('Miles run')).toBeInTheDocument();
    expect(screen.getByText('Jo')).toBeInTheDocument();
    expect(screen.getByText('miles this week')).toBeInTheDocument();
    expect(screen.queryByText(/ of /)).not.toBeInTheDocument();
  });

  it('shows what was typed in when it follows nothing', () => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(
      <NumberTile
        settings={{ title: 'Books', follow: '', value: 12, caption: 'read' }}
        size="1x1"
      />,
    );
    expect(screen.getByText('12')).toBeInTheDocument();
    expect(screen.getByText('read')).toBeInTheDocument();
  });
});
