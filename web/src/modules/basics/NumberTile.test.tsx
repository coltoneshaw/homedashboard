import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { OutputAnswer } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { goalUnit, outputAnswer, outputAsk, personList } from '@/test/wireFixtures';
import { NumberTile } from './BasicTiles';
import { numberWidget } from './widgets';

/*
A number as these tests know it: no status or months unless one names them.
*/
function plainAnswer(overrides: Partial<OutputAnswer>): OutputAnswer {
  const made = outputAnswer(overrides);
  delete made.status;
  delete made.months;
  return made;
}

const miles = plainAnswer({
  key: 'fitness.miles',
  standing: 'ok',
  name: 'Miles run',
  unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 }),
  valueMilli: 4000,
  words: '',
  detail: '',
});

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
          follow: outputAsk({ key: 'fitness.miles', personId: 2, window: 'week' }),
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

  it.each<{ name: string; settings: object; heading: string }>([
    {
      name: 'new and linked',
      settings: { follow: outputAsk({ key: 'fitness.miles', window: 'week' }) },
      heading: 'Miles run',
    },
    {
      name: 'linked and saved with the old default title',
      settings: { title: 'Number', follow: outputAsk({ key: 'fitness.miles', window: 'week' }) },
      heading: 'Miles run',
    },
    {
      name: 'linked and given a title',
      settings: { title: 'Running', follow: outputAsk({ key: 'fitness.miles', window: 'week' }) },
      heading: 'Running',
    },
    {
      name: 'typed in with the old default title',
      settings: { title: 'Number' },
      heading: 'Number',
    },
  ])('$name, it is headed $heading', async ({ settings, heading }) => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs/read': () => ({ answers: [miles] }),
    });
    renderUi(
      <>{numberWidget.render({ id: 'n1', widget: 'basics.number', size: '1x1', settings })}</>,
    );
    expect(await screen.findByText(heading)).toBeInTheDocument();
  });

  it.each<{ name: string; title: string; heading: string }>([
    { name: 'no title of its own', title: '', heading: 'Number' },
    { name: 'the title it was saved with', title: 'Number', heading: 'Number' },
  ])('typed in with $name, it is headed $heading', ({ title, heading }) => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(
      <NumberTile settings={{ title, follow: '', value: 12, caption: 'read' }} size="1x1" />,
    );
    expect(screen.getByText(heading)).toBeInTheDocument();
    expect(screen.getByText('12')).toBeInTheDocument();
  });
});
