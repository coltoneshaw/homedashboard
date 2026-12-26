import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useLocation } from 'react-router';
import { IconHome } from '@tabler/icons-react';
import { lockAudio } from '@/shared/sounds';
import { PageBar } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, personList, sounds } from '@/test/wireFixtures';
import type { Notice } from '@/lib/wire';
import { defineModule } from './module';
import { defineSheet } from './sheet';
import { Screen } from './Screen';

const notice = {
  subject: '',
  kind: 'standing',
  level: 'attention',
  detail: '',
  count: 1,
  createdAt: '2026-12-14T08:00:00Z',
} as const;

describe('Screen and the notices', () => {
  it('puts a count on the dock and on a face, and draws only moments over the screen', async () => {
    let up: Notice[] = [
      { ...notice, id: 1, type: 'meals.toBuy', module: 'meals', title: '2 to buy', count: 2 },
      {
        ...notice,
        id: 2,
        type: 'chores.left',
        module: 'chores',
        title: 'Jobs',
        count: 3,
        personId: 3,
      },
      {
        ...notice,
        id: 3,
        type: 'house.doorbell',
        module: 'house',
        kind: 'event',
        title: 'Someone is at the front door',
        detail: 'Front porch',
      },
    ];
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: up }),
      'DELETE /notices/{id}': () => {
        up = up.filter((each) => each.id !== 3);
        return new Response(null, { status: 204 });
      },
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );

    const alerts = within(await screen.findByRole('region', { name: 'Alerts' }));
    expect(alerts.getByRole('status')).toHaveTextContent('Someone is at the front door');
    expect(alerts.getByRole('status')).toHaveTextContent('Front porch');
    // A count that only stands is not drawn over the screen.
    expect(alerts.queryByText('2 to buy')).not.toBeInTheDocument();

    expect(screen.getByRole('link', { name: /Meals/ })).toHaveTextContent('2 to look at');
    expect(screen.getByRole('link', { name: /Chores/ })).toHaveTextContent('3 to look at');
    expect(screen.getByRole('link', { name: /Today/ })).not.toHaveTextContent('to look at');

    await userEvent.click(
      screen.getByRole('button', { name: 'Got it: Someone is at the front door' }),
    );
    expect(screen.queryByRole('region', { name: 'Alerts' })).not.toBeInTheDocument();
  });

  it('stands two alerts in one band before the page, and each has its own Got it', async () => {
    let up: Notice[] = [
      {
        ...notice,
        id: 5,
        type: 'house.doorbell',
        module: 'house',
        kind: 'event',
        title: 'Someone is at the front door',
      },
      {
        ...notice,
        id: 6,
        type: 'house.garage',
        module: 'house',
        level: 'urgent',
        title: 'The garage is open',
      },
    ];
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: up }),
      'DELETE /notices/{id}': () => {
        up = up.filter((each) => each.id !== 6);
        return new Response(null, { status: 204 });
      },
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    const band = await screen.findByRole('region', { name: 'Alerts' });
    // The band is in the page's flow, ahead of the page, not drawn over it.
    expect(band.compareDocumentPosition(screen.getByText('The page'))).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
    expect(within(band).getByRole('status')).toBeVisible();
    expect(within(band).getByRole('alert')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Got it: The garage is open' }));
    await waitFor(() => {
      expect(screen.queryByText('The garage is open')).not.toBeInTheDocument();
    });
    // The other one stands, and the one put away stays down.
    expect(within(band).getByRole('status')).toHaveTextContent('Someone is at the front door');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('draws the alerts above an open sheet, by height and not by order', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({
        notices: [
          {
            ...notice,
            id: 5,
            type: 'house.doorbell',
            module: 'house',
            kind: 'event',
            title: 'Someone is at the front door',
          },
        ],
      }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today?sheet=voice.talk&subject=' },
    );
    const band = await screen.findByRole('region', { name: 'Alerts' });
    // Over the page, not in it, and above every overlay layer.
    expect(screen.getByText('The page').parentElement?.contains(band)).toBe(false);
    expect(Number(getComputedStyle(band).zIndex)).toBeGreaterThan(400); // Mantine overlay layer
    expect(getComputedStyle(band).position).toBe('fixed');
    expect(screen.getAllByRole('region', { name: 'Alerts' })).toHaveLength(1);
    expect(
      within(band).getByRole('button', { name: 'Got it: Someone is at the front door' }),
    ).toBeVisible();
  });

  it('draws an urgent notice as an alert, whatever kind it is', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({
        notices: [
          {
            ...notice,
            id: 4,
            type: 'house.garage',
            module: 'house',
            level: 'urgent',
            title: 'The garage is open',
          },
        ],
      }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('The garage is open');
  });

  it('draws nothing over the screen when there is no server', () => {
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    expect(screen.getByText('The page')).toBeVisible();
    expect(screen.queryByRole('region', { name: 'Alerts' })).not.toBeInTheDocument();
  });

  it.each([
    { name: 'a face with a notice in its number', left: 7, notice: true, shows: '7' },
    { name: 'a face with no notice', left: 5, notice: false, shows: '5' },
  ])('shows the server number once on $name', async ({ left, notice: hasNotice, shows }) => {
    const person = { initial: 'A', role: 'kid', sortOrder: 1, hasPin: false } as const;
    stubApi({
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({
        notices: hasNotice
          ? [
              {
                ...notice,
                id: 5,
                type: 'meals.toBuy',
                module: 'meals',
                title: '2 to buy',
                count: 2,
                personId: 12,
              },
            ]
          : [],
      }),
      'GET /people': () => ({
        people: [
          { ...person, id: 11, name: 'Ada', color: '#9ec9ff', role: 'parent', leftCount: 0 },
          { ...person, id: 12, name: 'Bo', color: '#9be7b8', leftCount: left },
        ],
      }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <p>The page</p>
      </Screen>,
      { route: '/today' },
    );
    // leftCount already holds the person's notices: the face adds nothing.
    const face = await screen.findByRole('button', { name: 'Bo' });
    await waitFor(() => {
      expect(face).toHaveTextContent(shows);
    });
    expect(face).not.toHaveTextContent(String(left + 2));
    expect(screen.getByRole('button', { name: 'Ada' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Alex' })).not.toBeInTheDocument();
  });
});

describe('Screen and its header', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  // jsdom lays nothing out: every control is 120px wide, the header 320.
  it.each([
    { muted: false, pill: 'Turn on sound' },
    { muted: true, pill: 'Muted' },
  ])(
    'on a phone the bell stays in the row and the sound speaker folds under More: $pill',
    async ({ muted, pill }) => {
      lockAudio();
      vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(320);
      vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(120);
      stubApi({
        'GET /people': () => personList(),
        'GET /modules': () => moduleList(),
        'GET /notices': () => ({ notices: [] }),
        'GET /calendar/sounds': () => sounds({ muted }),
      });
      renderUi(
        <Screen active="/goals" header={<PageBar title="Goals" />}>
          <p>The page</p>
        </Screen>,
        { route: '/goals' },
      );
      const bell = await screen.findByRole('button', { name: /^Notifications/ });
      await userEvent.click(screen.getByRole('button', { name: 'More controls' }));
      const more = screen.getByRole('group', { name: 'More controls' });
      expect(more).not.toContainElement(bell);
      expect(more).toContainElement(await screen.findByRole('button', { name: pill }));
    },
  );

  it('on a phone no two buttons in the header and the dock share a name', async () => {
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(320);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(120);
    // The dock measures with getBoundingClientRect (Dock.test.tsx stubWidths):
    // a 320 row, each page link 100 wide, the controls beside them 300.
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: Element,
    ) {
      const parent = this.parentElement;
      let width = 0;
      if ('step' in (this as HTMLElement).dataset) width = 320;
      else if (parent !== null && 'step' in parent.dataset && this === parent.lastElementChild)
        width = 300;
      else if (parent?.getAttribute('aria-hidden') === 'true') width = 100;
      return DOMRect.fromRect({ width, height: 40 });
    });
    // Eight pages: more than a phone's dock holds, so some go under its More.
    const pages = ['Today', 'Calendar', 'Chores', 'Meals', 'Goals', 'House', 'Movies', 'Money'];
    const manifests = pages.map((label) => {
      const to = `/${label.toLowerCase()}`;
      return defineModule({
        id: label.toLowerCase(),
        name: label,
        nav: { to, label, icon: IconHome },
        routes: [{ path: to, Component: () => null }],
      });
    });
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () =>
        moduleList({
          modules: manifests.map((each) => ({
            id: each.id,
            name: each.name,
            about: '',
            isEnabled: true,
            isCore: false,
            pages: [each.nav?.to ?? ''],
          })),
        }),
      'GET /notices': () => ({ notices: [] }),
      'GET /calendar/sounds': () => sounds(),
    });
    renderUi(
      <Screen active="/goals" header={<PageBar title="Goals" />}>
        <p>The page</p>
      </Screen>,
      { route: '/goals', modules: manifests },
    );
    await screen.findByRole('button', { name: 'More controls' });
    expect(await screen.findByRole('button', { name: /^More pages/ })).toBeInTheDocument();
    const names = screen
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label') ?? button.textContent);
    expect(names.length).toBe(new Set(names).size);
  });
});

function Where() {
  return <p>{`at ${useLocation().search}`}</p>;
}

/**
A page that can (or cannot) open a microphone.
*/
function hasMicrophone(canOpen: boolean) {
  vi.stubGlobal('isSecureContext', canOpen);
  vi.stubGlobal('navigator', {
    userAgent: navigator.userAgent,
    mediaDevices: canOpen ? { getUserMedia: () => Promise.resolve() } : undefined,
  });
}

function hearing(state: 'ready' | 'connected' | 'needs_setup' | 'failing') {
  return () => ({ states: [{ key: 'hear', name: 'Hearing', state, sample: false }] });
}

describe('Screen and Talk', () => {
  // The last list said to a reader is kept in the browser: each row starts with nothing kept.
  beforeEach(() => {
    localStorage.clear();
    hasMicrophone(true);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const voice = defineModule({
    id: 'voice',
    name: 'Talk',
    talk: 'voice.talk',
    sheets: [defineSheet({ id: 'voice.talk', Component: () => null })],
  });
  const listed = {
    id: 'voice',
    name: 'Talk',
    about: '',
    isEnabled: true,
    isCore: false,
    pages: [],
  };

  it('draws Talk to me when the server lists the voice module, and it opens the Talk sheet', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList({ modules: [listed] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /integrations/states': hearing('ready'),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <Where />
      </Screen>,
      { route: '/today', modules: [voice], isServerless: false },
    );
    const talks = await screen.findAllByRole('button', { name: 'Talk to me' });
    await userEvent.click(talks[0] ?? document.body);
    expect(await screen.findByText('at ?sheet=voice.talk&subject=')).toBeInTheDocument();
  });

  it("draws no Talk to me while the list of modules is not yet this reader's", async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => new Promise<never>(() => undefined),
      'GET /notices': () => ({ notices: [] }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <Where />
      </Screen>,
      { route: '/today', modules: [voice], isServerless: false },
    );
    await screen.findByText('at');
    expect(screen.queryByRole('button', { name: 'Talk to me' })).toBeNull();
  });

  it('draws no Talk to me while the voice module is off', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList({ modules: [{ ...listed, isEnabled: false }] }),
      'GET /notices': () => ({ notices: [] }),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <Where />
      </Screen>,
      { route: '/today', modules: [voice], isServerless: false },
    );
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Talk to me' })).toBeNull();
    });
  });

  it.each([
    ['hearing is not set up', 'needs_setup', true],
    ['hearing is failing', 'failing', true],
    ['the page cannot open a microphone', 'ready', false],
  ] as const)('draws no Talk to me when %s', async (_name, state, canOpen) => {
    hasMicrophone(canOpen);
    stubApi({
      'GET /people': () => personList(),
      'GET /modules': () => moduleList({ modules: [listed] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /integrations/states': hearing(state),
    });
    renderUi(
      <Screen active="/today" header={<h1>Today</h1>}>
        <Where />
      </Screen>,
      { route: '/today', modules: [voice], isServerless: false },
    );
    await screen.findByText('at');
    await new Promise((resolve) => {
      setTimeout(resolve, 50);
    });
    expect(screen.queryByRole('button', { name: 'Talk to me' })).toBeNull();
  });
});
