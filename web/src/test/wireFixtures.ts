/**
One builder per Foundation wire type. Each returns a complete, believable
value (the seed family on Monday 14 December 2026) and takes the fields a test
cares about as overrides, so a test names only what it asserts on.

Every call builds new objects and lists: a test may change what it gets.
*/
import type {
  MoneyCategoryKind,
  ApiToken,
  ApiTokenCreated,
  ApiTokenInput,
  ApiTokenList,
  Device,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  GoalSlice,
  GoalStatus,
  GoalViz,
  Health,
  CalendarEvent,
  CalendarEventDetail,
  CalendarFeed,
  Integration,
  IntegrationAccount,
  IntegrationAuthorize,
  IntegrationAuthorizeInput,
  IntegrationChoice,
  IntegrationChoiceList,
  IntegrationField,
  IntegrationHeld,
  IntegrationHeldList,
  IntegrationInput,
  IntegrationList,
  LogEntry,
  LogActor,
  LogCall,
  LogChange,
  LogList,
  LiveChange,
  LiveHello,
  LivePing,
  MoneyBudget,
  MoneyCategory,
  MoneyComing,
  MoneyGroup,
  MoneyMonth,
  MoneyReview,
  Person,
  PersonDetail,
  PersonDetailList,
  PersonInput,
  PersonList,
  Pillar,
  PillarList,
  Session,
  SetPin,
  Settings,
  SettingsInput,
  StarBank,
  StarLight,
  ScreenLock,
  StartPinSession,
  Todo,
  TodoList,
  TodoResult,
  VizCell,
} from '@/lib/wire';

/**
10:05 on Monday 14 December 2026 in America/Chicago, the instant the seed data
and the screenshots are laid out around.
*/
const NOW = '2026-12-14T16:05:00Z';
const TODAY = '2026-12-14';
const VERSION = 'test';

// ── System ──────────────────────────────────────────

export function health(overrides: Partial<Health> = {}): Health {
  return { status: 'ok', version: VERSION, database: 'ok', ...overrides };
}

export function liveHello(overrides: Partial<LiveHello> = {}): LiveHello {
  return { version: VERSION, ...overrides };
}

export function liveChange(overrides: Partial<LiveChange> = {}): LiveChange {
  return { type: 'chore.completed', topics: ['todos', 'stars', 'chores'], ...overrides };
}

export function livePing(overrides: Partial<LivePing> = {}): LivePing {
  return { at: NOW, ...overrides };
}

export function integration(overrides: Partial<Integration> = {}): Integration {
  return {
    key: 'home_assistant',
    name: 'Home Assistant',
    detail: 'Weather, sensors and controls.',
    module: 'house',
    state: 'connected',
    missingEnv: [],
    fields: [integrationField()],
    canCheck: true,
    checkedAt: NOW,
    okAt: NOW,
    failure: '',
    failures: 0,
    canSync: false,
    isPerPerson: false,
    isShared: false,
    holdsLabel: '',
    holds: [],
    canOpenHolds: false,
    accounts: [],
    ...overrides,
  };
}

export function integrationHeld(overrides: Partial<IntegrationHeld> = {}): IntegrationHeld {
  return { id: '1', name: 'Family', detail: '88 events', syncedAt: NOW, ...overrides };
}

export function integrationHeldList(
  overrides: Partial<IntegrationHeldList> = {},
): IntegrationHeldList {
  return { items: [integrationHeld()], ...overrides };
}

export function integrationAccount(
  overrides: Partial<IntegrationAccount> = {},
): IntegrationAccount {
  return {
    personId: 1,
    state: 'connected',
    authorizedAt: NOW,
    checkedAt: NOW,
    okAt: NOW,
    failure: '',
    label: '',
    ...overrides,
  };
}

export function integrationAuthorizeInput(
  overrides: Partial<IntegrationAuthorizeInput> = {},
): IntegrationAuthorizeInput {
  return { personId: 1, ...overrides };
}

export function integrationChoice(overrides: Partial<IntegrationChoice> = {}): IntegrationChoice {
  return { value: 'family', label: 'Family', ...overrides };
}

export function integrationChoiceList(
  overrides: Partial<IntegrationChoiceList> = {},
): IntegrationChoiceList {
  return { choices: [integrationChoice()], ...overrides };
}

// ── The log ─────────────────────────────────────────

export function logActor(overrides: Partial<LogActor> = {}): LogActor {
  return { kind: 'system', name: '', ...overrides };
}

export function logCall(overrides: Partial<LogCall> = {}): LogCall {
  return {
    request: 'GET ha.local/api/states',
    status: '200',
    isOk: true,
    durationMs: 120,
    note: '',
    ...overrides,
  };
}

export function logChange(overrides: Partial<LogChange> = {}): LogChange {
  return {
    did: 'added',
    what: 'event',
    name: 'Soccer practice',
    in: 'Family',
    how: '',
    ...overrides,
  };
}

export function logEntry(overrides: Partial<LogEntry> = {}): LogEntry {
  return {
    id: 1,
    time: NOW,
    level: 'info',
    message: 'Read Home Assistant',
    code: '',
    error: '',
    detail: '',
    source: 'sync',
    module: 'house',
    moduleName: 'House',
    kind: 'sync',
    caller: 'house.sync',
    subject: 'home_assistant',
    method: '',
    path: '',
    status: 0,
    actor: logActor(),
    ip: '',
    requestId: '',
    durationMs: 420,
    fields: { why: 'timer', fetched: '12', changed: '2' },
    calls: [logCall()],
    changes: [logChange()],
    ...overrides,
  };
}

export function logList(overrides: Partial<LogList> = {}): LogList {
  return {
    entries: [logEntry()],
    hasMore: false,
    codes: ['forbidden', 'upstream_refused', 'upstream_unreachable', 'internal'],
    ...overrides,
  };
}

export function integrationAuthorize(
  overrides: Partial<IntegrationAuthorize> = {},
): IntegrationAuthorize {
  return { url: 'https://accounts.example.test/authorize?state=abc', ...overrides };
}

// ── Calendar ────────────────────────────────────────

export function calendarEvent(overrides: Partial<CalendarEvent> = {}): CalendarEvent {
  return {
    id: 'feed-1',
    title: 'Soccer practice',
    start: '2026-12-14T23:00:00Z',
    end: '2026-12-15T00:00:00Z',
    isAllDay: false,
    isFamily: true,
    isMasked: false,
    personIds: [],
    kind: 'event',
    timeLabel: '5:00 to 6:00',
    isEditable: false,
    isRepeating: false,
    ...overrides,
  };
}

export function calendarEventDetail(
  overrides: Partial<CalendarEventDetail> = {},
): CalendarEventDetail {
  return {
    event: calendarEvent({ entryId: 1 }),
    location: 'Field 3',
    notes: 'Bring water',
    link: 'https://calendar.example.test/event',
    guests: [{ name: 'Haley', response: 'yes' }],
    ...overrides,
  };
}

export function calendarFeed(overrides: Partial<CalendarFeed> = {}): CalendarFeed {
  return {
    id: 1,
    canWrite: true,
    eventCount: 0,
    name: 'Family',
    shows: 'everything',
    readAsPersonId: 1,
    syncedAt: NOW,
    ...overrides,
  };
}

export function integrationField(overrides: Partial<IntegrationField> = {}): IntegrationField {
  return {
    key: 'url',
    label: 'Address',
    help: 'Where Home Assistant answers.',
    value: 'http://ha.local:8123',
    isRequired: true,
    kind: 'text',
    ...overrides,
  };
}

export function integrationInput(overrides: Partial<IntegrationInput> = {}): IntegrationInput {
  return { settings: { url: 'http://ha.local:8123' }, ...overrides };
}

/**
One the plan names and no module has built: what most of Admin's list is.
*/
export function plannedIntegration(overrides: Partial<Integration> = {}): Integration {
  return {
    key: 'strava',
    name: 'Strava',
    detail: 'Runs and workouts that tick goal steps by themselves. Phase 8: fitness.',
    module: '',
    state: 'planned',
    missingEnv: [],
    fields: [],
    canCheck: false,
    failure: '',
    failures: 0,
    canSync: false,
    isPerPerson: false,
    isShared: false,
    holdsLabel: '',
    holds: [],
    canOpenHolds: false,
    accounts: [],
    ...overrides,
  };
}

export function integrationList(overrides: Partial<IntegrationList> = {}): IntegrationList {
  return {
    integrations: [integration(), plannedIntegration()],
    ...overrides,
  };
}

// ── Session and settings ────────────────────────────

/**
An enrolled wall with nobody signed in: what the kiosk sees most of the day.
*/
export function session(overrides: Partial<Session> = {}): Session {
  return {
    authenticated: true,
    kind: 'device',
    deviceId: 1,
    deviceName: 'Living room wall',
    deviceKind: 'wall',
    isLocked: false,
    canAdmin: false,
    serverTime: NOW,
    clockFrozen: true,
    timezone: 'America/Chicago',
    idleSeconds: 90,
    pinIdleSeconds: 300,
    layoutMode: 'auto',
    colorScheme: 'auto',
    publicUrl: 'http://dashboard.test',
    version: VERSION,
    ...overrides,
  };
}

export function enrollDevice(overrides: Partial<EnrollDevice> = {}): EnrollDevice {
  return { token: 'hdd_0123456789abcdefghijklmnopqrstuv', ...overrides };
}

export function screenLock(overrides: Partial<ScreenLock> = {}): ScreenLock {
  return { isLocked: true, ...overrides };
}

export function startPinSession(overrides: Partial<StartPinSession> = {}): StartPinSession {
  return { pin: '1234', ...overrides };
}

export function settings(overrides: Partial<Settings> = {}): Settings {
  return {
    timezone: 'America/Chicago',
    resetWeekday: 7,
    dinnerTime: '18:00',
    idleSeconds: 90,
    ...overrides,
  };
}

export function settingsInput(overrides: Partial<SettingsInput> = {}): SettingsInput {
  return { ...settings(), ...overrides };
}

// ── People and pillars ──────────────────────────────

/**
Colton, the first of the seed family.
*/
export function person(overrides: Partial<Person> = {}): Person {
  return {
    id: 1,
    name: 'Colton',
    initial: 'C',
    color: '#9ec9ff',
    role: 'parent',
    sortOrder: 1,
    hasPin: true,
    leftCount: 3,
    ...overrides,
  };
}

/**
The seed family in order: two parents with PINs, two kids without.
*/
export function personList(overrides: Partial<PersonList> = {}): PersonList {
  return {
    people: [
      person(),
      person({ id: 2, name: 'Haley', initial: 'H', color: '#ffb3d4', sortOrder: 2, leftCount: 7 }),
      person({
        id: 3,
        name: 'Philip',
        initial: 'P',
        color: '#9be7b8',
        role: 'kid',
        sortOrder: 3,
        hasPin: false,
        leftCount: 7,
      }),
      person({
        id: 4,
        name: 'Winston',
        initial: 'W',
        color: '#cbb8ff',
        role: 'kid',
        sortOrder: 4,
        hasPin: false,
        leftCount: 6,
      }),
    ],
    ...overrides,
  };
}

export function personDetail(overrides: Partial<PersonDetail> = {}): PersonDetail {
  return {
    id: 1,
    name: 'Colton',
    initial: 'C',
    color: '#9ec9ff',
    role: 'parent',
    birthday: '1988-03-09',
    ssoSubject: 'colton',
    hasPin: true,
    sortOrder: 1,
    active: true,
    boardLocked: false,
    ...overrides,
  };
}

export function personDetailList(overrides: Partial<PersonDetailList> = {}): PersonDetailList {
  return {
    people: [
      personDetail(),
      // A kid has no sign-in of any kind, so the optional fields are absent.
      {
        id: 3,
        name: 'Philip',
        initial: 'P',
        color: '#9be7b8',
        role: 'kid',
        hasPin: false,
        sortOrder: 3,
        active: true,
        boardLocked: false,
      },
    ],
    ...overrides,
  };
}

export function personInput(overrides: Partial<PersonInput> = {}): PersonInput {
  return {
    name: 'Winston',
    initial: 'W',
    color: '#cbb8ff',
    role: 'kid',
    sortOrder: 4,
    active: true,
    ...overrides,
  };
}

export function setPin(overrides: Partial<SetPin> = {}): SetPin {
  return { pin: '1234', ...overrides };
}

export function pillar(overrides: Partial<Pillar> = {}): Pillar {
  return {
    id: 1,
    key: 'financial',
    name: 'Financial',
    longName: 'Financial health',
    description:
      'Build security, reduce debt, grow savings, protect our family, and spend in line with our values.',
    sortOrder: 1,
    ...overrides,
  };
}

export function pillarList(overrides: Partial<PillarList> = {}): PillarList {
  return {
    pillars: [
      pillar(),
      pillar({
        id: 2,
        key: 'physical',
        name: 'Physical',
        longName: 'Physical health',
        description:
          'Move regularly, eat well, recover, and make outdoor activity part of family life.',
        sortOrder: 2,
      }),
      pillar({
        id: 3,
        key: 'relational',
        name: 'Relational',
        longName: 'Relational health',
        description:
          'Be present, strengthen our marriage, raise confident and independent children, and share experiences.',
        sortOrder: 3,
      }),
    ],
    ...overrides,
  };
}

// ── Devices and service tokens ──────────────────────

export function device(overrides: Partial<Device> = {}): Device {
  return {
    id: 1,
    name: 'Living room wall',
    kind: 'wall',
    layoutMode: 'auto',
    colorScheme: 'auto',
    lastSeenAt: NOW,
    createdAt: '2026-11-30T15:00:00Z',
    ...overrides,
  };
}

export function deviceList(overrides: Partial<DeviceList> = {}): DeviceList {
  return {
    devices: [
      device(),
      // Never opened yet, with an idle time of its own.
      {
        id: 2,
        name: "Haley's phone",
        kind: 'browser',
        idleSeconds: 600,
        layoutMode: 'stack',
        colorScheme: 'dark',
        createdAt: '2026-12-01T15:00:00Z',
      },
    ],
    ...overrides,
  };
}

export function deviceInput(overrides: Partial<DeviceInput> = {}): DeviceInput {
  return {
    name: 'Kitchen tablet',
    kind: 'browser',
    layoutMode: 'auto',
    colorScheme: 'auto',
    ...overrides,
  };
}

export function deviceCreated(overrides: Partial<DeviceCreated> = {}): DeviceCreated {
  const token = enrollDevice().token;
  return {
    // Just made, so never seen.
    device: {
      id: 3,
      name: 'Kitchen tablet',
      kind: 'browser',
      layoutMode: 'auto',
      colorScheme: 'auto',
      createdAt: NOW,
    },
    token,
    enrollUrl: `http://dashboard.test/enroll#${token}`,
    ...overrides,
  };
}

export function apiToken(overrides: Partial<ApiToken> = {}): ApiToken {
  return {
    id: 1,
    name: 'Home Assistant',
    scope: 'write',
    lastUsedAt: NOW,
    createdAt: '2026-12-01T15:00:00Z',
    ...overrides,
  };
}

export function apiTokenList(overrides: Partial<ApiTokenList> = {}): ApiTokenList {
  return {
    tokens: [
      apiToken(),
      // Never used.
      { id: 2, name: 'Backup script', scope: 'read', createdAt: '2026-12-02T15:00:00Z' },
    ],
    ...overrides,
  };
}

export function apiTokenInput(overrides: Partial<ApiTokenInput> = {}): ApiTokenInput {
  return { name: 'Home Assistant', scope: 'write', ...overrides };
}

export function apiTokenCreated(overrides: Partial<ApiTokenCreated> = {}): ApiTokenCreated {
  return {
    token: { id: 3, name: 'Home Assistant', scope: 'write', createdAt: NOW },
    secret: 'hds_0123456789abcdefghijklmnopqrstuv',
    ...overrides,
  };
}

// ── Todos and stars ─────────────────────────────────

/**
A weekly chore of Philip's, not done yet, worth one star.
*/
export function todo(overrides: Partial<Todo> = {}): Todo {
  return {
    source: 'chore',
    id: '11',
    title: 'Feed the dogs',
    personId: 3,
    helperIds: [],
    done: false,
    due: 'today',
    cadence: 'weekly',
    stars: 1,
    note: '',
    ...overrides,
  };
}

export function todoList(overrides: Partial<TodoList> = {}): TodoList {
  return {
    date: TODAY,
    items: [
      todo(),
      todo({ id: '12', title: 'Make my bed', done: true }),
      // A team chore: the kid does it, the team's lead helps.
      todo({ id: '21', title: 'Help fold the laundry', due: 'later', helperIds: [2] }),
      // A task is not a chore, so it has no cadence and earns nothing.
      {
        source: 'task',
        id: '5',
        title: 'Book the dentist',
        personId: 2,
        helperIds: [],
        done: false,
        due: 'today',
        stars: 0,
        note: 'Due Friday',
      },
    ],
    ...overrides,
  };
}

export function todoResult(overrides: Partial<TodoResult> = {}): TodoResult {
  return { todo: todo({ done: true }), starsAdded: 1, starBalance: 13, ...overrides };
}

export function starLight(overrides: Partial<StarLight> = {}): StarLight {
  return { personId: 3, ...overrides };
}

/**
Twelve stars toward a spin that costs twenty. The first eight were carried
over by an adjustment, so nobody in particular earned them.
*/
export function starBank(overrides: Partial<StarBank> = {}): StarBank {
  const carriedOver: StarLight[] = Array.from({ length: 8 }, () => ({}));
  return {
    balance: 12,
    spinCost: 20,
    starsToSpin: 8,
    addedThisWeek: 4,
    lights: [
      ...carriedOver,
      starLight({ personId: 1 }),
      starLight({ personId: 3 }),
      starLight({ personId: 3 }),
      starLight({ personId: 4 }),
    ],
    ...overrides,
  };
}

// ── Goals, as other screens carry them ──────────────

export function goalStatus(overrides: Partial<GoalStatus> = {}): GoalStatus {
  return { tone: 'ok', label: 'On track', ...overrides };
}

export function vizCell(overrides: Partial<VizCell> = {}): VizCell {
  return { label: 'M', state: 'done', height: 0, ...overrides };
}

/**
A week of a rhythm goal: Monday done, Wednesday and Friday planned.
*/
export function goalViz(overrides: Partial<GoalViz> = {}): GoalViz {
  return {
    type: 'days',
    total: 3,
    filled: 1,
    cells: [
      vizCell(),
      vizCell({ label: 'T', state: 'open' }),
      vizCell({ label: 'W', state: 'planned' }),
      vizCell({ label: 'T', state: 'open' }),
      vizCell({ label: 'F', state: 'planned' }),
      vizCell({ label: 'S', state: 'open' }),
      vizCell({ label: 'S', state: 'open' }),
    ],
    value: '1',
    unit: 'of 3',
    text: '',
    ...overrides,
  };
}

export function goalSlice(overrides: Partial<GoalSlice> = {}): GoalSlice {
  return {
    goalId: 4,
    personId: 1,
    kind: 'keep_rhythm',
    kindLabel: 'Keep a rhythm',
    title: 'Run three times a week',
    shortTitle: 'Run 3x a week',
    caption: '1 of 3 this week',
    segments: 3,
    filled: 1,
    footer: 'Next run Wednesday',
    actionLabel: 'I went for a run',
    viz: goalViz(),
    ...overrides,
  };
}

// ── Money ───────────────────────────────────────────

function moneyMonth(overrides: Partial<MoneyMonth> = {}): MoneyMonth {
  return { month: '2026-12-01', percent: 52, ...overrides };
}

/**
Groceries, a little over half used with a little under half the month gone.
*/
export function moneyCategory(overrides: Partial<MoneyCategory> = {}): MoneyCategory {
  return {
    id: 'money.category.c-groceries',
    name: 'Groceries',
    group: 'Everyday',
    kind: 'limit',
    percent: 52,
    months: [moneyMonth({ month: '2026-11-01', percent: 88 }), moneyMonth()],
    ...overrides,
  };
}

/**
December as a parent is sent it: three limits, one of them over, and a pot.
*/
export function moneyBudget(overrides: Partial<MoneyBudget> = {}): MoneyBudget {
  return {
    month: '2026-12-01',
    day: 14,
    days: 31,
    gone: 45,
    categories: [
      moneyCategory(),
      moneyCategory({
        id: 'money.category.c-eating',
        name: 'Eating out',
        percent: 132,
        months: [
          moneyMonth({ month: '2026-10-01', percent: 80 }),
          moneyMonth({ month: '2026-11-01', percent: 115 }),
          moneyMonth({ percent: 132 }),
        ],
      }),
      moneyCategory({
        id: 'money.category.c-kids',
        name: 'Kids activities',
        group: 'Kids',
        percent: 72,
        months: [moneyMonth({ percent: 72 })],
      }),
      moneyCategory({
        id: 'money.category.c-camp',
        name: 'Summer camp',
        group: 'Saving',
        kind: 'pot',
        percent: 42,
        months: [moneyMonth({ month: '2026-11-01', percent: 39 }), moneyMonth({ percent: 42 })],
      }),
    ],
    groups: [
      moneyGroup(),
      moneyGroup({
        id: 'money.group.g-kids',
        name: 'Kids',
        percent: 72,
        months: [moneyMonth({ percent: 72 })],
      }),
    ],
    total: moneyGroup({ id: 'money.budget', name: 'The whole budget', percent: 61 }),
    ...overrides,
  };
}

/**
Several limits together: Everyday, a little over half used.
*/
function moneyGroup(overrides: Partial<MoneyGroup> = {}): MoneyGroup {
  return {
    id: 'money.group.g-everyday',
    name: 'Everyday',
    percent: 58,
    months: [moneyMonth({ month: '2026-11-01', percent: 95 }), moneyMonth({ percent: 58 })],
    ...overrides,
  };
}

/**
The next two weeks from December 14: pay coming in tomorrow, rent on Friday.
*/
export function moneyComing(overrides: Partial<MoneyComing> = {}): MoneyComing {
  return {
    until: '2026-12-27',
    items: [
      {
        id: 's-pay',
        payee: 'Work',
        on: '2026-12-15',
        category: '',
        every: 'every_other_week',
        isIncome: true,
      },
      {
        id: 's-rent',
        payee: 'Rent',
        on: '2026-12-18',
        category: 'Home',
        every: 'monthly',
        isIncome: false,
      },
    ],
    ...overrides,
  };
}

/**
Two to approve and one without a category, in YNAB.
*/
export function moneyReview(overrides: Partial<MoneyReview> = {}): MoneyReview {
  return {
    unapproved: 2,
    uncategorized: 1,
    app: 'YNAB',
    link: 'https://app.ynab.com/family/budget',
    linkLabel: 'Open in YNAB',
    ...overrides,
  };
}

/**
A category as a parent sorts it: Groceries, spending money as its target says.
*/
export function moneyCategoryKind(overrides: Partial<MoneyCategoryKind> = {}): MoneyCategoryKind {
  return {
    id: 'money.category.c-groceries',
    name: 'Groceries',
    group: 'Everyday',
    is: 'spending',
    byTarget: 'spending',
    target: 'Spent every month',
    chosen: 'target',
    ...overrides,
  };
}
