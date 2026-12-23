import { IconSun, IconTarget } from '@tabler/icons-react';
import { act, cleanup, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { holdArranging } from './arranging';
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

// What the controls beside the links take at each fold step: the wider the
// dock's controls, the less room the links have.
const controlsAt = [900, 800, 700, 600, 500, 400, 300, 200];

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

  it('goes quiet while a board is arranged: no My page and no Done, page links stay', () => {
    renderDock({ here: { personId: 11 } });
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
    let release: (() => void) | undefined;
    act(() => {
      release = holdArranging();
    });
    expect(screen.queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'My page' })).not.toBeInTheDocument();
    expect(screen.getByRole('navigation', { name: 'Screens' })).toBeVisible();
    act(() => {
      release?.();
    });
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'My page' })).toBeVisible();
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

  // The row that settles on each step (see controlsAt), and what a user sees there. Four page links stay in the row at every step: the controls fold on before a link goes under Pages.
  const steps = [
    {
      step: 0,
      row: 1400,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'words',
      myPage: 'dock',
      pages: 'word',
      linksQuiet: false,
    },
    {
      step: 1,
      row: 1250,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'icons',
      myPage: 'dock',
      pages: 'word',
      linksQuiet: false,
    },
    {
      step: 2,
      row: 1150,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'icons',
      myPage: 'pages',
      pages: 'word',
      linksQuiet: false,
    },
    {
      step: 3,
      row: 1050,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'icons',
      myPage: 'pages',
      pages: 'icon',
      linksQuiet: false,
    },
    {
      step: 4,
      row: 950,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'icons',
      myPage: 'pages',
      pages: 'icon',
      linksQuiet: false,
    },
    {
      step: 5,
      row: 850,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'icons',
      myPage: 'pages',
      pages: 'icon',
      linksQuiet: false,
    },
    {
      step: 6,
      row: 750,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'pages',
      myPage: 'pages',
      pages: 'icon',
      linksQuiet: false,
    },
    {
      step: 7,
      row: 650,
      inDock: ['Today', 'Goals', 'Meals', 'Money'],
      voice: 'pages',
      myPage: 'pages',
      pages: 'icon',
      linksQuiet: true,
    },
  ] as const;
  const whos = [
    { who: 'a parent', here: { personId: 11 }, words: 'Alex', isHere: true },
    {
      who: 'a parent arranging the wall for a kid',
      here: { personId: 11, actingForId: 13 },
      words: 'Alex for Finn',
      isHere: true,
    },
    { who: 'a kid', here: { personId: 13 }, words: 'Finn', isHere: true },
    { who: 'nobody', here: null, words: 'Tap your face', isHere: false },
  ] as const;
  const rows = whos.flatMap((who) => steps.map((step) => ({ ...who, ...step })));

  it.each(rows)(
    'folds for $who at step $step ($row wide)',
    async ({ step, here, words, isHere, row, inDock, voice, myPage, pages, linksQuiet }) => {
      const spy = stubWidths(row);
      try {
        const onFace = vi.fn();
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
            {...(here !== null && { here: { ...here, onFace, onDone: () => undefined } })}
          />,
        );
        const dock = screen.getByRole('navigation', { name: 'Screens' });
        const links = within(dock)
          .queryAllByRole('link')
          .filter((link) => link.textContent !== 'My page')
          .map((link) => link.textContent);
        expect(links).toEqual(inDock);

        // The words beside the faces go with the first fold.
        if (voice === 'words') expect(within(dock).getByText(words)).toBeInTheDocument();
        else expect(within(dock).queryByText(words)).not.toBeInTheDocument();

        // Talk to me: in the dock until it moves under Pages.
        const talk = within(dock).queryByRole('button', { name: 'Talk to me' });
        if (voice === 'pages') expect(talk).not.toBeInTheDocument();
        else expect(talk).toBeInTheDocument();
        expect(within(dock).queryByText('Pages')).toBe(
          pages === 'word' ? within(dock).getByText('Pages') : null,
        );
        expect(within(dock).getByRole('button', { name: 'Pages' })).toBeInTheDocument();

        // The link words are still read aloud once they are hidden.
        for (const link of within(dock).queryAllByRole('link')) {
          const word = within(link).queryByText(link.textContent);
          expect(word?.closest('.mantine-VisuallyHidden-root') !== null).toBe(linksQuiet);
        }

        // Who is here, Done and My page: the same at every width, in the dock or under Pages.
        // From step 5 only whoever is here keeps a face in the row; the rest are under Who.
        const isFolded = step >= 5;
        const hereIn = words.split(' for ').at(-1);
        const inRow = new Set(
          family.filter((person) => !isFolded || (isHere && person.name === hereIn)),
        );
        for (const person of family) {
          const face = within(dock).queryByRole('button', { name: person.name });
          if (inRow.has(person)) expect(face).toBeInTheDocument();
          else expect(face).not.toBeInTheDocument();
        }
        const who = within(dock).queryByRole('button', { name: /^Who/ });
        if (isFolded) {
          expect(who).toBeInTheDocument();
          await userEvent.click(within(dock).getByRole('button', { name: /^Who/ }));
          for (const person of family)
            expect(await screen.findAllByRole('button', { name: person.name })).not.toHaveLength(0);
          await userEvent.keyboard('{Escape}');
        } else expect(who).not.toBeInTheDocument();
        const done = within(dock).queryByRole('button', { name: 'Done' });
        if (isHere) expect(done).toBeInTheDocument();
        else expect(done).not.toBeInTheDocument();
        const myPageLink = within(dock).queryByRole('link', { name: 'My page' });
        if (isHere && myPage === 'dock') expect(myPageLink).toBeInTheDocument();
        else expect(myPageLink).not.toBeInTheDocument();

        await userEvent.click(within(dock).getByRole('button', { name: 'Pages' }));
        await screen.findByRole('link', { name: "Alex's day" });
        const body = within(document.body);
        for (const name of ['Today', 'Goals', 'Meals', 'Money'])
          if (!inDock.includes(name as never))
            expect(body.getByRole('link', { name })).toBeVisible();
        if (voice === 'pages') {
          expect(body.getByRole('button', { name: 'Talk to me' })).toBeVisible();
          expect(body.getByRole('button', { name: 'Read to me' })).toBeVisible();
        }
        const pageLink = body.queryByRole('link', { name: 'My page' });
        if (isHere && myPage === 'pages') expect(pageLink).toBeVisible();
        else if (myPage === 'pages' || !isHere) expect(pageLink).not.toBeInTheDocument();
      } finally {
        spy.mockRestore();
      }
    },
  );

  it('says how many are under Pages to a reader who cannot see the count', () => {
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
      expect(screen.getByRole('button', { name: 'Pages, 3 to look at' })).toBeInTheDocument();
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

// The dock as a browser lays it out: `row` wide, page links 100 wide, the controls as `controlsAt` says, and the faces 48 wide 20 apart (`xl`) until they get smaller at step 4, then 40 wide 16 apart (`lg`), with a count hanging 8 past each: at no step do neighbors touch.
function stubDock(row: number, linkWidth = 100) {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: Element,
  ) {
    const step = Number(this.closest<HTMLElement>('[data-step]')?.dataset['step'] ?? 0);
    const faceButton = this.closest('button[data-size]');
    const faces = faceButton?.parentElement;
    if (faceButton && faces) {
      const index = [...faces.children].indexOf(faceButton);
      const face = step < 4 ? 48 : 40;
      const pitch = face + (step < 4 ? 20 : 16);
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
    else if (parent?.getAttribute('aria-hidden') === 'true') width = linkWidth;
    return DOMRect.fromRect({ width, height: 40 });
  });
}

const sevenScreens = [
  { to: '/today', label: 'Today', icon: IconSun },
  { to: '/goals', label: 'Goals', icon: IconTarget },
  { to: '/meals', label: 'Meals', icon: IconSun },
  { to: '/money', label: 'Money', icon: IconTarget },
  { to: '/chores', label: 'Chores', icon: IconSun },
  { to: '/house', label: 'House', icon: IconTarget },
  { to: '/movies', label: 'Movies', icon: IconSun },
];

function renderSeven(here: Partial<DockHere> | null, count = sevenScreens.length) {
  renderUi(
    <Dock
      active="/today"
      items={sevenScreens.slice(0, count)}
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
  const links = within(dock)
    .queryAllByRole('link')
    .filter((link) => link.textContent !== 'My page');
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
    [1100, 2],
    [1024, 3],
  ] as const;
  it.each(
    widths.flatMap(([width, step]) =>
      people.map(([who, here]) => [who, here, width, step] as const),
    ),
  )('$0 at $2 wide: the full dock at step $3, nothing under Who', (_who, here, width, step) => {
    const stub = stubDock(width, 75);
    const dock = renderSeven(here, 5);
    expect(dock.step).toBe(step);
    expect(screen.queryByRole('button', { name: /^Who/ })).not.toBeInTheDocument();
    for (const name of ['Alex', 'Jo', 'Finn', 'Wren']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument();
    }
    expect(screen.getByRole('button', { name: 'Talk to me' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Pages' })).toBeInTheDocument();
    stub.mockRestore();
  });

  it.each(people)(
    '%s: from 320 to 2560 wide the page links never decrease, and no gap wider than a link is left while one is under Pages',
    (_who, here) => {
      let before = 0;
      for (const width of [
        320, 360, 390, 430, 480, 560, 640, 768, 900, 1024, 1100, 1280, 1440, 1920, 2560,
      ]) {
        const stub = stubDock(width);
        const { step, links } = renderSeven(here);
        expect(links, `links at ${String(width)}`).toBeGreaterThanOrEqual(before);
        before = links;
        // 100 wide each, with the controls beside them: what is left over is the gap.
        const gap = width - links * 100 - (controlsAt[step] ?? 0);
        if (links < sevenScreens.length && step < 7)
          expect(gap, `gap at ${String(width)}`).toBeLessThan(100);
        stub.mockRestore();
        cleanup();
      }
    },
  );
});
