import { IconPlus, IconSun, IconTarget } from '@tabler/icons-react';
import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation } from 'react-router';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Dock } from './Dock';
import { holdArranging } from './arranging';
import { DOCK_LAST_STEP, DOCK_STEPS } from './dockFit';
import type { DockHere } from './Dock';

// The made-up family: Alex and Jo are parents, Fi and Wren are kids.
const family = [
  { id: 11, name: 'Alex', color: '#9ec9ff', left: 0 },
  { id: 12, name: 'Jo', color: '#ffb3d4', left: 0 },
  { id: 13, name: 'Fi', color: '#9be7b8', left: 2 },
  { id: 14, name: 'Wren', color: '#cbb8ff', left: 0 },
];

// Where the screen is now, for a test to read.
function Where() {
  return <span data-testid="where">{useLocation().pathname}</span>;
}

// What the Add list offers in these tests.
const ADD_LABELS = ['To-do', 'Grocery item'];

function renderDock({
  isReading = false,
  here = {},
  addLabels = ADD_LABELS,
}: { isReading?: boolean; here?: Partial<DockHere>; addLabels?: readonly string[] } = {}) {
  const onIntent = vi.fn<(to: string) => void>();
  const onToggleReading = vi.fn();
  const onTalk = vi.fn();
  const onAdd = vi.fn<(label: string) => void>();
  const onFace = vi.fn<DockHere['onFace']>();
  const onDone = vi.fn();
  renderUi(
    <>
      <Dock
        active="/goals"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/goals', label: 'Goals', icon: IconTarget },
        ]}
        onIntent={onIntent}
        people={family}
        isReading={isReading}
        onToggleReading={onToggleReading}
        onTalk={onTalk}
        adds={addLabels.map((label) => ({
          id: label,
          label,
          icon: IconPlus,
          onPick: () => {
            onAdd(label);
          },
        }))}
        here={{ onFace, onDone, ...here }}
      />
      <Where />
    </>,
    { route: '/goals' },
  );
  return { onIntent, onToggleReading, onTalk, onAdd, onFace, onDone };
}

// What the controls beside the links take at each fold step: the wider the
// dock's controls, the less room the links have.
const controlsAt = [900, 700, 600, 500, 300, 250];

// A link as the dock measures it: 100 wide, and 40 wider with its words once the links are icons (the last step), so a dock with nothing to spare gives none back.
function measuredLink(element: Element, linkWidth: number): number {
  const copies = element.parentElement?.children;
  const step = Number(
    element.closest('nav')?.querySelector<HTMLElement>('[data-step]')?.dataset['step'] ?? 0,
  );
  const half = ((copies?.length ?? 1) - 1) / 2;
  const isWordsCopy = [...(copies ?? [])].indexOf(element) < half;
  return isWordsCopy && step >= DOCK_STEPS.quietLinks ? linkWidth + 40 : linkWidth;
}

// A dock `row` wide. Every page link is 100 wide and the controls take what
// `controlsAt` says for the step the dock is on, so each row settles on a
// known step.
function stubWidths(row: number) {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    const parent = this.parentElement;
    let width = 0;
    if ('step' in (this as HTMLElement).dataset) width = row;
    else if (parent !== null && 'step' in parent.dataset && this === parent.lastElementChild)
      width = controlsAt[Number(parent.dataset['step'])] ?? 0;
    else if (parent?.getAttribute('aria-hidden') === 'true') width = measuredLink(this, 100);
    return DOMRect.fromRect({ width, height: 40 });
  });
}

describe('Dock', () => {
  it('marks the screen being shown', () => {
    renderDock();
    expect(screen.getByRole('link', { name: 'Goals' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: 'Today' })).not.toHaveAttribute('aria-current');
  });

  // Who is here, and what is in the row and the pill. The faces of everyone not in the pill stay in the row.
  const readers = [
    { who: 'nobody', here: {}, row: ['Alex', 'Jo', 'Fi', 'Wren'], pill: null, ringed: null },
    {
      who: 'a parent',
      here: { personId: 11 },
      row: ['Jo', 'Fi', 'Wren'],
      pill: 'Alex',
      ringed: null,
    },
    {
      who: 'a parent acting for a kid',
      here: { personId: 11, actingForId: 13 },
      row: ['Jo', 'Fi', 'Wren'],
      pill: 'Alex for Fi',
      ringed: 'Fi',
    },
    { who: 'a kid', here: { personId: 13 }, row: ['Alex', 'Jo', 'Wren'], pill: 'Fi', ringed: null },
  ] as const;

  it.each(readers)('$who: the row, the pill and Done', ({ here, row, pill, ringed }) => {
    renderDock({ here });
    const faces = family
      .map((person) => person.name)
      .filter((name) => screen.queryByRole('button', { name }) !== null);
    expect(faces).toEqual(row);
    for (const name of row)
      expect(screen.getByRole('button', { name })).toHaveAttribute(
        'aria-pressed',
        String(name === ringed),
      );
    if (pill === null) {
      expect(screen.getByText('Tap your face')).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: /^Signed in/ })).not.toBeInTheDocument();
      expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    } else {
      expect(screen.queryByText('Tap your face')).not.toBeInTheDocument();
      const signedIn = screen.getByRole('button', { name: `Signed in: ${pill}` });
      expect(within(signedIn).getByText(pill)).toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Done' })).toBeInTheDocument();
    }
    // Pages and My page are gone: a face is the way to a page.
    expect(screen.queryByRole('button', { name: /^(Pages|More)/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'My page' })).not.toBeInTheDocument();
  });

  // What a tap gives the shell, and where the dock goes once the shell says so.
  const taps = [
    { who: 'nobody', here: {}, tap: 'Fi', id: 13, to: '/me/13' },
    { who: 'a kid, another face', here: { personId: 13 }, tap: 'Wren', id: 14, to: '/me/14' },
    {
      who: 'a kid, their own pill',
      here: { personId: 13 },
      tap: 'Signed in: Fi',
      id: 13,
      to: '/me/13',
    },
    { who: 'a parent, a kid', here: { personId: 11 }, tap: 'Fi', id: 13, to: '/me/13' },
    { who: 'a parent, the other parent', here: { personId: 11 }, tap: 'Jo', id: 12, to: '/me/12' },
    {
      who: 'a parent acting for a kid, their pill',
      here: { personId: 11, actingForId: 13 },
      tap: 'Signed in: Alex for Fi',
      id: 11,
      to: '/me/11',
    },
  ] as const;

  it.each(taps)(
    '$who: one tap asks the shell, and goes only when it says',
    async ({ here, tap, id, to }) => {
      const { onFace } = renderDock({ here });
      expect(screen.queryByRole('link', { name: tap })).not.toBeInTheDocument();
      await userEvent.click(screen.getByRole('button', { name: tap }));
      expect(onFace).toHaveBeenCalledExactlyOnceWith(id, expect.any(Function));
      // Not yet: the pad is open, or the server has not answered.
      expect(screen.getByTestId('where')).toHaveTextContent('/goals');
      const go = onFace.mock.calls[0]?.[1];
      act(() => {
        go?.();
      });
      expect(screen.getByTestId('where')).toHaveTextContent(to);
    },
  );

  it('ends being here with Done', async () => {
    const { onDone } = renderDock({ here: { personId: 13 } });
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(onDone).toHaveBeenCalledOnce();
  });

  it('hides under the arrange bar while a board is arranged, keeping its place', () => {
    renderDock({ here: { personId: 11 } });
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
    let release: (() => void) | undefined;
    act(() => {
      release = holdArranging();
    });
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    // Hidden, it has no name a screen reader reads: found by the mark the arrange bar finds it by.
    const dock = document.querySelector('[data-dock]');
    expect(dock).toHaveAttribute('data-arranging');
    expect(dock).not.toBeVisible();
    act(() => {
      release?.();
    });
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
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

  // A wall opens the list above the button; a phone, as a sheet from the bottom.
  it.each([
    { screenIs: 'a wall', isPhone: false },
    { screenIs: 'a phone', isPhone: true },
  ])('opens the Add list on $screenIs and starts the one picked', async ({ isPhone }) => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: isPhone && query.includes('max-width'),
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }));
    const { onAdd } = renderDock();
    const add = screen.getByRole('button', { name: 'Add new' });
    expect(add).toHaveAttribute('aria-expanded', 'false');
    await userEvent.click(add);
    const list = await screen.findByRole('dialog', { name: /^Add( new)?$/ });
    expect(
      within(list)
        .getAllByRole('button')
        .map((b) => b.textContent),
    ).toEqual(isPhone ? ['', ...ADD_LABELS] : ADD_LABELS);
    await userEvent.click(within(list).getByRole('button', { name: 'Grocery item' }));
    expect(onAdd).toHaveBeenCalledExactlyOnceWith('Grocery item');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: /^Add( new)?$/ })).not.toBeInTheDocument();
    });
  });

  it('has no Add when nothing can be added', () => {
    renderDock({ addLabels: [] });
    expect(screen.queryByRole('button', { name: 'Add new' })).not.toBeInTheDocument();
  });

  it('leads a face where the screen says, and marks whose page it is', async () => {
    const onFace = vi.fn((_id: number, go: () => void) => {
      go();
    });
    renderUi(
      <>
        <Dock
          active="/goals"
          items={[]}
          people={family}
          isReading={false}
          onToggleReading={() => undefined}
          onTalk={() => undefined}
          faces={{ href: (id) => `/goals/${String(id)}`, activeId: 14 }}
          here={{ onFace, onDone: () => undefined }}
        />
        <Where />
      </>,
      { route: '/goals' },
    );
    expect(screen.getByRole('button', { name: 'Wren' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('button', { name: 'Fi' })).not.toHaveAttribute('aria-current');
    await userEvent.click(screen.getByRole('button', { name: 'Fi' }));
    expect(screen.getByTestId('where')).toHaveTextContent('/goals/13');
  });

  // The row that settles on each step (see controlsAt), and what a user sees there. Four page links stay in the row at every step: the controls fold on before a link goes under More.
  const steps = [
    { step: 0, row: 1400, voice: 'icons', more: 'none', linksQuiet: false },
    { step: 1, row: 1200, voice: 'icons', more: 'none', linksQuiet: false },
    { step: 2, row: 1050, voice: 'icons', more: 'none', linksQuiet: false },
    { step: 3, row: 950, voice: 'icons', more: 'none', linksQuiet: false },
    { step: 4, row: 850, voice: 'more', more: 'tab', linksQuiet: false },
    { step: 5, row: 775, voice: 'more', more: 'tab', linksQuiet: true },
  ].map((each) => ({ ...each, inDock: ['Today', 'Goals', 'Meals', 'Money'] }));
  const whos = [
    { who: 'a parent', here: { personId: 11 }, words: 'Alex', isHere: true },
    {
      who: 'a parent acting for a kid',
      here: { personId: 11, actingForId: 13 },
      words: 'Alex for Fi',
      isHere: true,
    },
    { who: 'a kid', here: { personId: 13 }, words: 'Fi', isHere: true },
    { who: 'nobody', here: null, words: 'Tap your face', isHere: false },
  ] as const;
  const rows = whos.flatMap((who) => steps.map((step) => ({ ...who, ...step })));

  it('at the last step gives the page being shown its word back when there is room, and the rest stay icons', () => {
    const spy = stubWidths(790);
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
        />,
      );
      const dock = screen.getByRole('navigation', { name: 'Screens' });
      const words = within(dock)
        .getAllByRole('link')
        .map((link) => {
          const word = within(link).getByText(link.textContent);
          return `${link.textContent}:${word.closest('.mantine-VisuallyHidden-root') === null ? 'word' : 'icon'}`;
        });
      expect(words).toEqual(['Today:icon', 'Goals:word', 'Meals:icon', 'Money:icon']);
    } finally {
      spy.mockRestore();
    }
  });

  it.each(rows)(
    'folds for $who at step $step ($row wide)',
    async ({ step, here, words, isHere, row, inDock, voice, more, linksQuiet }) => {
      const spy = stubWidths(row);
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
            {...(here !== null && {
              here: { ...here, onFace: () => undefined, onDone: () => undefined },
            })}
          />,
        );
        const dock = screen.getByRole('navigation', { name: 'Screens' });
        const links = within(dock)
          .queryAllByRole('link')
          .map((link) => link.textContent);
        expect(links).toEqual(inDock);

        // "Tap your face" goes with the first fold; the pill's name is drawn until the faces get smaller, and read out always.
        const isWordShown = step < (isHere ? DOCK_STEPS.smallerFaces : DOCK_STEPS.quietHint);
        if (isWordShown) expect(within(dock).getByText(words)).toBeInTheDocument();
        else expect(within(dock).queryByText(words)).not.toBeInTheDocument();
        const pill = within(dock).queryByRole('button', { name: `Signed in: ${words}` });
        if (isHere) expect(pill).toBeInTheDocument();
        else expect(pill).not.toBeInTheDocument();

        // Talk to me: in the dock until it moves under More. More is there only while something is in it.
        const talk = within(dock).queryByRole('button', { name: 'Talk to me' });
        if (voice === 'more') expect(talk).not.toBeInTheDocument();
        else expect(talk).toBeInTheDocument();
        // More is a tab: its word is under its dots in the visible row, and goes quiet with the other tabs' words.
        const visibleRow = dock.querySelector<HTMLElement>('[data-step]');
        const moreWord = within(visibleRow ?? dock).queryByText('More');
        if (more === 'none') expect(moreWord).not.toBeInTheDocument();
        else expect(moreWord?.closest('.mantine-VisuallyHidden-root') !== null).toBe(linksQuiet);
        const moreButton = within(dock).queryByRole('button', { name: /^More/ });
        if (more === 'none') expect(moreButton).not.toBeInTheDocument();
        else expect(moreButton).toBeInTheDocument();

        // The link words are still read aloud once they are hidden.
        for (const link of within(dock).queryAllByRole('link')) {
          const word = within(link).queryByText(link.textContent);
          expect(word?.closest('.mantine-VisuallyHidden-root') !== null).toBe(linksQuiet);
        }

        // The row: everyone but whoever is in the pill, until it goes under Who.
        const isFolded = step >= DOCK_STEPS.facesInWho;
        const me = isHere ? words.split(' for ', 1)[0] : undefined;
        const others = family.filter((person) => person.name !== me);
        for (const person of others) {
          const face = within(dock).queryByRole('button', { name: person.name });
          if (isFolded) expect(face).not.toBeInTheDocument();
          else expect(face).toBeInTheDocument();
        }
        const who = within(dock).queryByRole('button', { name: /^Who/ });
        if (isFolded) {
          expect(who).toBeInTheDocument();
          await userEvent.click(within(dock).getByRole('button', { name: /^Who/ }));
          for (const person of others)
            expect(await screen.findByRole('button', { name: person.name })).toBeVisible();
          await userEvent.keyboard('{Escape}');
        } else expect(who).not.toBeInTheDocument();
        const done = within(dock).queryByRole('button', { name: 'Done' });
        if (isHere) expect(done).toBeInTheDocument();
        else expect(done).not.toBeInTheDocument();

        if (more !== 'none') {
          await userEvent.click(within(dock).getByRole('button', { name: /^More/ }));
          const body = within(document.body);
          expect(await body.findByRole('button', { name: 'Talk to me' })).toBeVisible();
          expect(body.getByRole('button', { name: 'Read to me' })).toBeVisible();
          // Nobody's page is listed: a face is the way there.
          expect(body.queryByRole('link', { name: /'s day$/ })).not.toBeInTheDocument();
        }
      } finally {
        spy.mockRestore();
      }
    },
  );

  it('says how many are under More to a reader who cannot see the count', () => {
    const spy = stubWidths(500);
    try {
      renderUi(
        <Dock
          active="/goals"
          items={[
            { to: '/today', label: 'Today', icon: IconSun },
            { to: '/goals', label: 'Goals', icon: IconTarget },
            { to: '/meals', label: 'Meals', icon: IconSun },
            { to: '/money', label: 'Money', icon: IconTarget },
            { to: '/chores', label: 'Chores', icon: IconSun },
            { to: '/house', label: 'House', icon: IconTarget, count: 3 },
          ]}
          people={family}
          isReading={false}
          onToggleReading={() => undefined}
          onTalk={() => undefined}
        />,
      );
      expect(screen.getByRole('button', { name: 'More pages, 3 to look at' })).toBeInTheDocument();
    } finally {
      spy.mockRestore();
    }
  });
});

// Faces 48 wide with a count hanging 8 past; what they are given grows a little with each fold.
function stubFaces(row: number, faceWidth: number) {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    const step = Number(this.closest<HTMLElement>('[data-step]')?.dataset['step'] ?? 0);
    const faceButton = this.closest('button[data-size]');
    const faces = faceButton?.parentElement;
    if (faceButton && faces) {
      const index = [...faces.children].indexOf(faceButton);
      const pitch = row / 8 + step * 3;
      const left = index * pitch;
      return DOMRect.fromRect({
        x: left,
        width: faceWidth + (this === faceButton ? 0 : 8),
        height: 48,
      });
    }
    return DOMRect.fromRect({ width: 0, height: 0 });
  });
}

describe('Dock faces', () => {
  // Who is here, and what the Who button says it holds: everyone's count but the one here.
  const hereRows = [
    ['signed out', {}, 'Who, 2 to look at'],
    ['a parent', { personId: 11 }, 'Who, 2 to look at'],
    ['a kid with things left', { personId: 13 }, 'Who'],
    ['a kid with none', { personId: 14 }, 'Who, 2 to look at'],
  ] as const;
  const widths = [320, 360, 390, 430, 480, 540, 560, 600, 640];
  it.each(
    hereRows.flatMap(([who, here, name]) => widths.map((row) => [who, here, name, row] as const)),
  )(
    '%s at %i: faces that cannot clear each other go under Who, saying its count',
    (_who, here, name, row) => {
      const stub = stubFaces(row, 120);
      renderDock({ here });
      expect(screen.getByRole('button', { name })).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: 'Jo' })).not.toBeInTheDocument();
      stub.mockRestore();
    },
  );

  it('keeps all four faces when they clear each other', () => {
    const stub = stubFaces(430, 40);
    renderDock();
    expect(screen.queryByRole('button', { name: /^Who/ })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Wren' })).toBeInTheDocument();
    stub.mockRestore();
  });
});

// The dock as a browser lays it out: `row` wide, page links 100 wide, the controls as `controlsAt` says, and the faces 48 wide 20 apart (`xl`) until they get smaller at step 3, then 40 wide 16 apart (`lg`), with a count hanging 8 past each: at no step do neighbors touch.
function stubDock(row: number, linkWidth = 100) {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    const step = Number(this.closest<HTMLElement>('[data-step]')?.dataset['step'] ?? 0);
    const faceButton = this.closest('button[data-size]');
    const faces = faceButton?.parentElement;
    if (faceButton && faces) {
      const index = [...faces.children].indexOf(faceButton);
      const face = step < DOCK_STEPS.smallerFaces ? 48 : 40;
      const pitch = face + (step < DOCK_STEPS.smallerFaces ? 20 : 16);
      return DOMRect.fromRect({
        x: index * pitch,
        width: this === faceButton ? face : face + 8,
        height: 48,
      });
    }
    const parent = this.parentElement;
    let width = 0;
    if ('step' in (this as HTMLElement).dataset) width = row;
    else if (parent !== null && 'step' in parent.dataset && this === parent.lastElementChild)
      width = controlsAt[Number(parent.dataset['step'])] ?? 0;
    else if (parent?.getAttribute('aria-hidden') === 'true') width = measuredLink(this, linkWidth);
    return DOMRect.fromRect({ width, height: 40 });
  });
}

const allScreens = [
  { to: '/today', label: 'Today', icon: IconSun },
  { to: '/goals', label: 'Goals', icon: IconTarget },
  { to: '/meals', label: 'Meals', icon: IconSun },
  { to: '/money', label: 'Money', icon: IconTarget },
  { to: '/chores', label: 'Chores', icon: IconSun },
  { to: '/house', label: 'House', icon: IconTarget },
  { to: '/movies', label: 'Movies', icon: IconSun },
  { to: '/calendar', label: 'Calendar', icon: IconTarget },
  { to: '/admin', label: 'Admin', icon: IconSun },
];

function renderAll(here: Partial<DockHere> | null, count = allScreens.length) {
  renderUi(
    <Dock
      active="/today"
      items={allScreens.slice(0, count)}
      people={family}
      isReading={false}
      onToggleReading={() => undefined}
      onTalk={() => undefined}
      {...(here !== null && {
        here: { onFace: () => undefined, onDone: () => undefined, ...here },
      })}
    />,
  );
  const dock = screen.getByRole('navigation', { name: 'Screens' });
  const row = dock.querySelector<HTMLElement>('[data-step]');
  const links = within(dock).queryAllByRole('link');
  return { dock, step: Number(row?.dataset['step']), links: links.length };
}

describe('Dock with room', () => {
  const people = [
    ['signed out', null],
    ['a parent', { personId: 11 }],
    ['a kid', { personId: 13 }],
  ] as const;
  // Each width settles on the step the controls need (five links, 75 wide each); the faces never touch in the stub.
  const widths = [
    [1440, 0],
    [1280, 0],
    [1100, 1],
    [1000, 2],
  ] as const;
  it.each(
    widths.flatMap(([width, step]) =>
      people.map(([who, here]) => [who, here, width, step] as const),
    ),
  )('$0 at $2 wide: the full dock at step $3, nothing under Who', (_who, here, width, step) => {
    const stub = stubDock(width, 75);
    const dock = renderAll(here, 5);
    expect(dock.step).toBe(step);
    expect(screen.queryByRole('button', { name: /^Who/ })).not.toBeInTheDocument();
    // Everyone is in the row, or in the pill if signed in.
    for (const name of ['Alex', 'Jo', 'Fi', 'Wren']) {
      expect(
        screen.getByRole('button', {
          name: (label) => [name, `Signed in: ${name}`].includes(label),
        }),
      ).toBeInTheDocument();
    }
    expect(screen.getByRole('button', { name: 'Talk to me' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    stub.mockRestore();
  });

  it.each(people)(
    '%s: from 320 to 2560 wide the page links never decrease, and no gap wider than a link is left while one is under More',
    (_who, here) => {
      let before = 0;
      for (const width of [
        320, 360, 390, 430, 480, 560, 640, 768, 900, 1024, 1100, 1280, 1440, 1920, 2560,
      ]) {
        const stub = stubDock(width);
        const { step, links } = renderAll(here);
        expect(links, `links at ${String(width)}`).toBeGreaterThanOrEqual(before);
        before = links;
        // 100 wide each, with the controls beside them: what is left over is the gap.
        const gap = width - links * 100 - (controlsAt[step] ?? 0);
        if (links < allScreens.length && step < DOCK_LAST_STEP)
          expect(gap, `gap at ${String(width)}`).toBeLessThan(100);
        stub.mockRestore();
        cleanup();
      }
    },
  );
});

describe('a screen about to be opened', () => {
  it.each([
    {
      how: 'a touch starting',
      start: (link: HTMLElement) => {
        fireEvent.pointerDown(link);
      },
    },
    {
      how: 'a pointer over it',
      start: (link: HTMLElement) => {
        fireEvent.pointerEnter(link);
      },
    },
    {
      how: 'a focus',
      start: (link: HTMLElement) => {
        link.focus();
      },
    },
  ])('says which, on $how', ({ start }) => {
    const { onIntent } = renderDock();
    start(
      within(screen.getByRole('navigation', { name: 'Screens' })).getByRole('link', {
        name: 'Today',
      }),
    );
    expect(onIntent).toHaveBeenCalledWith('/today');
  });
});

describe('Dock and boards a parent made', () => {
  it('draws a button item as a button and keeps an isMore item under More', async () => {
    const user = userEvent.setup();
    const onPress = vi.fn();
    renderUi(
      <Dock
        active="/today"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/new-board', label: 'New board', icon: IconTarget, onPress },
          { to: '/boards/far', label: 'Far board', icon: IconTarget, isMore: true },
        ]}
        people={family}
        isReading={false}
        onToggleReading={vi.fn()}
        onTalk={vi.fn()}
      />,
    );
    const dock = screen.getByRole('navigation', { name: 'Screens' });
    await user.click(within(dock).getByRole('button', { name: /New board/ }));
    expect(onPress).toHaveBeenCalledOnce();
    expect(within(dock).queryByRole('link', { name: /Far board/ })).not.toBeInTheDocument();
    await user.click(within(dock).getByRole('button', { name: /More/ }));
    expect(await screen.findByRole('link', { name: /Far board/ })).toBeInTheDocument();
  });

  it('closes More when arranging starts from outside it', async () => {
    const user = userEvent.setup();
    renderUi(
      <Dock
        active="/today"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/boards/far', label: 'Far board', icon: IconTarget, isMore: true },
        ]}
        people={family}
        isReading={false}
        onToggleReading={vi.fn()}
        onTalk={vi.fn()}
      />,
    );
    const dock = screen.getByRole('navigation', { name: 'Screens' });
    await user.click(within(dock).getByRole('button', { name: /More/ }));
    expect(await screen.findByRole('link', { name: /Far board/ })).toBeInTheDocument();
    let release: (() => void) | undefined;
    act(() => {
      release = holdArranging();
    });
    await waitFor(() => {
      expect(screen.queryByRole('link', { name: /Far board/ })).not.toBeInTheDocument();
    });
    act(() => {
      release?.();
    });
  });
});

const isAfter = (first: Element, second: Element) =>
  (first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;

describe('Dock voice buttons and More', () => {
  it('draws Talk to me and Read to me only when the screen gives them something to do', () => {
    renderUi(
      <Dock
        active="/today"
        items={[{ to: '/today', label: 'Today', icon: IconSun }]}
        people={family}
      />,
    );
    expect(screen.queryByRole('button', { name: 'Talk to me' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Read to me' })).not.toBeInTheDocument();
    cleanup();
    renderUi(
      <Dock
        active="/today"
        items={[{ to: '/today', label: 'Today', icon: IconSun }]}
        people={family}
        onTalk={vi.fn()}
        onToggleReading={vi.fn()}
      />,
    );
    // Read to me has no words on its button.
    expect(screen.getByRole('button', { name: 'Talk to me' })).toHaveTextContent('Talk');
    expect(screen.getByRole('button', { name: 'Read to me' })).toHaveTextContent('');
  });

  it('puts Talk to me and Read to me last in the page list, after the tabs and before the faces', () => {
    renderUi(
      <Dock
        active="/today"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/chores', label: 'Chores', icon: IconSun },
        ]}
        people={family}
        onTalk={vi.fn()}
        onToggleReading={vi.fn()}
      />,
    );
    const talk = screen.getByRole('button', { name: 'Talk to me' });
    const read = screen.getByRole('button', { name: 'Read to me' });
    const lastTab = screen.getByRole('link', { name: /Chores/ });
    const face = screen.getByRole('button', { name: family[0]?.name ?? '' });
    expect(isAfter(lastTab, talk)).toBe(true);
    expect(isAfter(talk, read)).toBe(true);
    expect(isAfter(read, face)).toBe(true);
  });

  it('puts More after the last tab and before the faces', () => {
    renderUi(
      <Dock
        active="/today"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/boards/far', label: 'Far board', icon: IconTarget, isMore: true },
        ]}
        people={family}
      />,
    );
    const dock = screen.getByRole('navigation', { name: 'Screens' });
    const today = within(dock).getByRole('link', { name: 'Today' });
    const more = within(dock).getByRole('button', { name: /^More/ });
    const face = within(dock).getByRole('button', { name: 'Alex' });
    expect(today.compareDocumentPosition(more) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(more.compareDocumentPosition(face) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('lights More when the page on screen is under it', () => {
    renderUi(
      <Dock
        active="/boards/far"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/boards/far', label: 'Far board', icon: IconTarget, isMore: true },
        ]}
        people={family}
      />,
    );
    const dock = screen.getByRole('navigation', { name: 'Screens' });
    expect(within(dock).getByRole('button', { name: /^More/ })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(dock).getByRole('link', { name: 'Today' })).not.toHaveAttribute('aria-current');
  });

  it('closes the More list once something in it is picked', async () => {
    const user = userEvent.setup();
    const onPress = vi.fn();
    renderUi(
      <Dock
        active="/today"
        items={[
          { to: '/today', label: 'Today', icon: IconSun },
          { to: '/new-board', label: 'New board', icon: IconTarget, onPress, isMore: true },
        ]}
        people={family}
      />,
    );
    await user.click(screen.getByRole('button', { name: /^More/ }));
    await user.click(await screen.findByRole('button', { name: /New board/ }));
    expect(onPress).toHaveBeenCalledOnce();
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: /New board/ })).not.toBeInTheDocument();
    });
  });
});
