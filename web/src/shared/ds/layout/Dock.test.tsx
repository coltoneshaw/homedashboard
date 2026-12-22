import { IconSun, IconTarget } from '@tabler/icons-react';
import { cleanup, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Dock } from './Dock';
import type { DockHere } from './Dock';

// The made-up family: Alex and Jo are parents, Finn and Wren are kids.
const family = [
  { id: 11, name: 'Alex', color: '#9ec9ff', left: 0 },
  { id: 12, name: 'Jo', color: '#ffb3d4', left: 0 },
  { id: 13, name: 'Finn', color: '#9be7b8', left: 2 },
  { id: 14, name: 'Wren', color: '#cbb8ff', left: 0 },
];

function renderDock({
  isReading = false,
  here = {},
}: { isReading?: boolean; here?: Partial<DockHere> } = {}) {
  const onToggleReading = vi.fn();
  const onTalk = vi.fn();
  const onFace = vi.fn();
  const onDone = vi.fn();
  renderUi(
    <Dock
      active="/goals"
      items={[
        { to: '/today', label: 'Today', icon: IconSun },
        { to: '/goals', label: 'Goals', icon: IconTarget },
      ]}
      people={family}
      isReading={isReading}
      onToggleReading={onToggleReading}
      onTalk={onTalk}
      here={{ onFace, onDone, ...here }}
    />,
  );
  return { onToggleReading, onTalk, onFace, onDone };
}

// A dock of a given width: the row is `row` wide, the controls beside the
// links take `controls`, and every page link is 100 wide.
function stubWidths(row: number, controls: number) {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    const parent = this.parentElement;
    let width = 0;
    if ('step' in (this as HTMLElement).dataset) width = row;
    else if (parent !== null && 'step' in parent.dataset && this === parent.lastElementChild)
      width = controls;
    else if (parent?.getAttribute('aria-hidden') === 'true') width = 100;
    return DOMRect.fromRect({ width, height: 40 });
  });
}

describe('Dock', () => {
  it('marks the screen being shown', () => {
    renderDock();
    expect(screen.getByRole('link', { name: 'Goals' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Today' })).not.toHaveAttribute('aria-current');
  });

  it('makes no face a link', async () => {
    const { onFace } = renderDock();
    expect(screen.queryByRole('link', { name: /Finn/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Finn' }));
    expect(onFace).toHaveBeenCalledExactlyOnceWith(13);
    expect(screen.getByText('Tap your face')).toBeInTheDocument();
  });

  it("lists everyone's page under Pages and signs nobody in", async () => {
    const { onFace } = renderDock();
    await userEvent.click(screen.getByRole('button', { name: 'Pages' }));
    const pages = await screen.findAllByRole('link', { name: /'s day$/ });
    expect(pages.map((link) => link.getAttribute('href'))).toEqual([
      '/me/11',
      '/me/12',
      '/me/13',
      '/me/14',
    ]);
    expect(screen.getByRole('link', { name: "Wren's day" })).toBeVisible();
    expect(onFace).not.toHaveBeenCalled();
  });

  it('shows My page and Done only while someone is here', async () => {
    renderDock();
    expect(screen.queryByRole('link', { name: 'My page' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'false');
    cleanup();

    const { onDone } = renderDock({ here: { personId: 13 } });
    expect(screen.getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText('Finn')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'My page' })).toHaveAttribute('href', '/me/13');
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(onDone).toHaveBeenCalledOnce();
  });

  it('reads both names while a parent acts for a kid', () => {
    renderDock({ here: { personId: 11, actingForId: 13 } });
    expect(screen.getByText('Alex for Finn')).toBeInTheDocument();
    // The kid is who a write names; the parent keeps a mark.
    expect(screen.getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('link', { name: 'My page' })).toHaveAttribute('href', '/me/13');
  });

  it('toggles reading aloud and starts talking', async () => {
    const { onToggleReading, onTalk } = renderDock({ isReading: true });
    const read = screen.getByRole('button', { name: 'Read to me' });
    expect(read).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(read);
    await userEvent.click(screen.getByRole('button', { name: 'Talk to me' }));
    expect(onToggleReading).toHaveBeenCalledOnce();
    expect(onTalk).toHaveBeenCalledOnce();
  });

  it('leads Pages where the screen says', async () => {
    renderUi(
      <Dock
        active="/goals"
        items={[]}
        people={family}
        isReading={false}
        onToggleReading={() => undefined}
        onTalk={() => undefined}
        faces={{
          href: (id) => `/goals/${String(id)}`,
          label: (name) => `${name}'s goals`,
          activeId: 14,
        }}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Pages' }));
    const wren = await screen.findByRole('link', { name: "Wren's goals" });
    expect(wren).toHaveAttribute('href', '/goals/14');
    expect(wren).toHaveAttribute('aria-current', 'page');
    expect(within(document.body).queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
  });

  it.each([
    {
      when: 'room for two links',
      row: 500,
      controls: 300,
      inDock: ['Today', 'Goals'],
      underPages: ['Meals', 'Money'],
    },
    {
      when: 'no room for even this page',
      row: 300,
      controls: 290,
      inDock: [],
      underPages: ['Today', 'Goals', 'Meals', 'Money', 'Talk to me', 'My page'],
    },
  ])('puts what does not fit under Pages: $when', async ({ row, controls, inDock, underPages }) => {
    const spy = stubWidths(row, controls);
    try {
      renderUi(
        <Dock
          active="/goals"
          items={[
            { to: '/today', label: 'Today', icon: IconSun },
            { to: '/goals', label: 'Goals', icon: IconTarget },
            { to: '/meals', label: 'Meals', icon: IconSun },
            { to: '/money', label: 'Money', icon: IconTarget },
          ]}
          people={family}
          isReading={false}
          onToggleReading={() => undefined}
          onTalk={() => undefined}
          here={{ personId: 11, onFace: () => undefined, onDone: () => undefined }}
        />,
      );
      const dock = screen.getByRole('navigation', { name: 'Screens' });
      expect(
        within(dock)
          .queryAllByRole('link')
          .map((link) => link.textContent),
      ).toEqual(inDock);
      expect(within(dock).getByRole('button', { name: 'Done' })).toBeInTheDocument();
      await userEvent.click(within(dock).getByRole('button', { name: 'Pages' }));
      await screen.findByRole('link', { name: "Alex's day" });
      for (const name of underPages)
        expect(
          within(document.body).getByRole(name === 'Talk to me' ? 'button' : 'link', { name }),
        ).toBeVisible();
    } finally {
      spy.mockRestore();
    }
  });
});
