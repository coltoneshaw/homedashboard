import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { IconDeviceDesktop, IconDeviceMobile } from '@tabler/icons-react';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { FlowBar } from '../layout/FlowBar';
import { Form } from './Form';
import type { FormField } from './Form';

interface Draft {
  color: string;
  kind: string;
}

const fields: readonly FormField<Draft>[] = [
  {
    kind: 'color',
    key: 'color',
    label: 'Color',
    swatches: [
      { name: 'Teal', value: '#008080' },
      { name: 'Coral', value: '#ff7f50' },
      { name: 'Plum', value: '#4a2c5a' },
    ],
    taken: [{ color: '#008080', name: 'Alex' }],
  },
  {
    kind: 'select',
    key: 'kind',
    label: 'What it is',
    isBig: true,
    options: [
      { value: 'wall', label: 'Wall or tablet', icon: IconDeviceDesktop },
      { value: 'browser', label: 'Phone', icon: IconDeviceMobile },
    ],
  },
];

function Picking({ start }: { start: Draft }) {
  const [draft, setDraft] = useState(start);
  return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={() => undefined} />;
}

describe('the color and choice fields of a flow', () => {
  it('names a taken color for its owner and refuses it', async () => {
    renderUi(<Picking start={{ color: '#ff7f50', kind: 'wall' }} />);
    const teal = screen.getByRole('radio', { name: 'Teal, taken by Alex' });
    await userEvent.click(teal);
    expect(teal).not.toBeChecked();
    expect(screen.getByRole('radio', { name: 'Coral' })).toBeChecked();
  });

  it.each([
    ['ArrowRight', 'Plum'],
    ['ArrowLeft', 'Plum'],
  ])('%s passes over a taken color to %s', async (key, name) => {
    renderUi(<Picking start={{ color: '#ff7f50', kind: 'wall' }} />);
    screen.getByRole('radio', { name: 'Coral' }).focus();
    await userEvent.keyboard(`{${key}}`);
    expect(screen.getByRole('radio', { name })).toBeChecked();
  });

  it('picks one of two big choices', async () => {
    renderUi(<Picking start={{ color: '#ff7f50', kind: 'wall' }} />);
    expect(screen.getByRole('radio', { name: 'Wall or tablet' })).toBeChecked();
    await userEvent.click(screen.getByRole('radio', { name: 'Phone' }));
    expect(screen.getByRole('radio', { name: 'Phone' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Wall or tablet' })).not.toBeChecked();
    // The picked one carries a check, so it is told by more than its color.
    expect(
      screen.getByRole('radio', { name: 'Phone' }).querySelector('svg.tabler-icon-check'),
    ).not.toBeNull();
    expect(
      screen.getByRole('radio', { name: 'Wall or tablet' }).querySelector('svg.tabler-icon-check'),
    ).toBeNull();
  });
});

describe('a form submitted from the flow bar', () => {
  it('draws no submit of its own and is sent by the bar', async () => {
    const sent: string[] = [];
    renderUi(
      <>
        <Form
          formId="step"
          isSubmittedFromBar
          fields={[{ kind: 'text', key: 'name', label: 'Name' }]}
          value={{ name: 'Alex' }}
          onChange={() => undefined}
          onSubmit={(draft) => {
            sent.push(draft.name);
          }}
        />
        <FlowBar next="Next" form="step" />
      </>,
    );
    expect(screen.getAllByRole('button')).toHaveLength(1);
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(sent).toEqual(['Alex']);
  });
});
