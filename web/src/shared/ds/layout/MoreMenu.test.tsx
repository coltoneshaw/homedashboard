import { IconChecklist, IconPlus, IconSettings, IconToolsKitchen2 } from '@tabler/icons-react';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { MoreMenu } from './MoreMenu';
import type { MoreEntry } from './MoreMenu';

const pages: MoreEntry[] = [
  { to: '/chores', label: 'Chores', icon: IconChecklist, count: 3 },
  { to: '/meals', label: 'Meals', icon: IconToolsKitchen2 },
  { to: '/admin', label: 'Admin', icon: IconSettings },
];

function atPhone(isPhone: boolean) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: isPhone && query.includes('37.49em'),
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  );
}

function menu({
  forName,
  entries = pages,
  onClose = vi.fn(),
  onArrange = vi.fn(),
}: {
  forName?: string;
  entries?: readonly MoreEntry[];
  onClose?: () => void;
  onArrange?: () => void;
}) {
  renderUi(
    <MoreMenu
      face={<Button>More</Button>}
      opened
      onClose={onClose}
      entries={entries}
      active="/meals"
      {...(forName !== undefined && { forName })}
      more={[
        <Button key="notify">Notify this phone</Button>,
        <Button key="arrange" onClick={onArrange}>
          Arrange
        </Button>,
      ]}
    />,
  );
}

describe('MoreMenu', () => {
  it.each([
    { width: 'a phone', isPhone: true, role: 'dialog' },
    { width: 'a tablet', isPhone: false, role: 'dialog' },
  ])(
    'on $width shows every page with its count, then what is below the line',
    async ({ isPhone, role }) => {
      atPhone(isPhone);
      menu({});
      const box = await screen.findByRole(role, { name: 'More' });
      expect(within(box).getByRole('link', { name: 'Chores, 3 to look at' })).toBeVisible();
      expect(within(box).getByRole('link', { name: 'Meals' })).toHaveAttribute(
        'aria-current',
        'page',
      );
      expect(within(box).getByRole('button', { name: 'Notify this phone' })).toBeVisible();
      expect(within(box).queryByText(/^For /)).not.toBeInTheDocument();
    },
  );

  it('puts the pages with a count first, by name, for whoever is signed in', async () => {
    atPhone(true);
    menu({ forName: 'Alex' });
    const box = await screen.findByRole('dialog', { name: 'More' });
    expect(within(box).getByText('For Alex')).toBeVisible();
    const links = within(box).getAllByRole('link');
    expect(links.map((link) => link.getAttribute('aria-label') ?? link.textContent)).toEqual([
      'Chores, 3 to look at',
      'Meals',
      'Admin',
    ]);
  });

  it('has no For row when nothing has a count', async () => {
    atPhone(true);
    menu({ forName: 'Fi', entries: pages.slice(1) });
    const box = await screen.findByRole('dialog', { name: 'More' });
    expect(within(box).queryByText('For Fi')).not.toBeInTheDocument();
  });

  it.each([
    { what: 'a button entry', name: 'New board' },
    { what: 'Arrange, folded in from the header', name: 'Arrange' },
  ])('closes once $what below the line is picked', async ({ name }) => {
    atPhone(true);
    const onPress = vi.fn();
    const onClose = vi.fn();
    menu({
      onClose,
      onArrange: onPress,
      entries: [...pages, { to: '/new-board', label: 'New board', icon: IconPlus, onPress }],
    });
    await userEvent.click(await screen.findByRole('button', { name }));
    expect(onPress).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalled();
  });

  it('closes on Escape while the focus is outside it', async () => {
    atPhone(false);
    const onClose = vi.fn();
    menu({ onClose });
    await screen.findByRole('dialog');
    (document.activeElement as HTMLElement | null)?.blur();
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalled();
  });
});
