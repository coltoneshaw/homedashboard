import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { IconDeviceDesktop, IconDeviceMobile } from '@tabler/icons-react';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { FlowBar } from '../layout/FlowBar';
import { personColours, surfaces } from '../theme/tokens';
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

  it('moves the big choices with arrow keys, one tab stop, and picks as it goes', async () => {
    renderUi(<Picking start={{ color: '#ff7f50', kind: 'wall' }} />);
    const wall = screen.getByRole('radio', { name: 'Wall or tablet' });
    const phone = screen.getByRole('radio', { name: 'Phone' });
    expect([wall, phone].map((one) => one.getAttribute('tabindex'))).toEqual(['0', '-1']);
    wall.focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(phone).toBeChecked();
    expect(phone).toHaveFocus();
    expect([wall, phone].map((one) => one.getAttribute('tabindex'))).toEqual(['-1', '0']);
    await userEvent.keyboard('{ArrowRight}');
    expect(wall).toBeChecked();
  });

  // Laid out by a grid that stacks them full width when the row is tight, so at
  // 320 'Wall or tablet' keeps its words on one line and both are one height.
  it('lays the big choices in a row that stacks when tight', () => {
    renderUi(<Picking start={{ color: '#ff7f50', kind: 'wall' }} />);
    const group = screen.getByRole('radiogroup', { name: 'What it is' });
    expect(group.className).toContain('bigRow');
    expect(group.className).not.toContain('mantine-Group');
  });

  it('shows locked big choices that cannot be pressed or moved', async () => {
    renderUi(
      <Form
        fields={[{ ...fields[1], isDisabled: true } as FormField<Draft>]}
        value={{ color: '', kind: 'wall' }}
        onChange={() => undefined}
        onSubmit={() => undefined}
      />,
    );
    const phone = screen.getByRole('radio', { name: 'Phone' });
    expect(phone).toBeDisabled();
    await userEvent.click(phone);
    expect(screen.getByRole('radio', { name: 'Wall or tablet' })).toBeChecked();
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

const hexToRgb = (hex: string) =>
  [1, 3, 5].map((at) => Number.parseInt(hex.slice(at, at + 2), 16) / 255);
const luminance = (hex: string) => {
  const [r = 0, g = 0, b = 0] = hexToRgb(hex).map((value) =>
    value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4,
  );
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const contrast = (one: string, other: string) => {
  const [light = 0, dark = 0] = [Math.max, Math.min].map((pick) =>
    pick(luminance(one), luminance(other)),
  );
  return (light + 0.05) / (dark + 0.05);
};
// The dimmed fill over the page's ground, as the eye sees it.
const dimmed = (hex: string, ground: string) => {
  const mixed = hexToRgb(hex).map((value, at) => value * 0.45 + (hexToRgb(ground)[at] ?? 0) * 0.55);
  return `#${mixed
    .map((value) =>
      Math.round(value * 255)
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
};

describe('the initial on a taken color', () => {
  it.each(personColours)('is the wall ink and reads on $name', ({ value, name }) => {
    renderUi(
      <Form
        fields={[
          {
            kind: 'color',
            key: 'color',
            label: 'Color',
            swatches: personColours.map((one) => one.value),
            taken: [{ color: value, name: 'Alex' }],
          },
        ]}
        value={{ color: '' }}
        onChange={() => undefined}
        onSubmit={() => undefined}
      />,
    );
    const initial = within(screen.getByRole('radio', { name: `${name}, taken by Alex` })).getByText(
      'A',
    );
    expect(initial).toHaveTextContent('A');
    expect(initial).toHaveStyle({ color: surfaces.light.text });
    expect(
      contrast(surfaces.light.text, dimmed(value, surfaces.light.ground)),
    ).toBeGreaterThanOrEqual(4.5);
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
