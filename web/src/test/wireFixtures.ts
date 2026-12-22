/**
One builder per Foundation wire type. Each returns a complete, believable
value (the seed family on Monday 14 December 2026) and takes the fields a test
cares about as overrides, so a test names only what it asserts on.

Every call builds new objects and lists: a test may change what it gets.
*/
import type {
  ApiToken,
  ApiTokenCreated,
  ApiTokenInput,
  ApiTokenList,
  Device,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  GoalUnit,
  GoalPace,
  GoalRunning,
  GoalStreak,
  GoalMark,
  GoalCatchUp,
  GoalRecord,
  GoalAsk,
  GoalCell,
  GoalPoint,
  GoalAmounts,
  GoalTrackCan,
  GoalTrack,
  GoalCan,
  GoalContainerRef,
  Goal,
  GoalStep,
  GoalPerson,
  GoalNeighbour,
  GoalDetail,
  GoalList,
  GoalType,
  GoalTypeList,
  GoalHealthCounts,
  GoalRollupPart,
  GoalRollup,
  GoalContainer,
  GoalContainerList,
  GoalContainerDetail,
  GoalEntry,
  GoalSourceState,
  GoalTypeField,
  GoalChoice,
  GoalChoiceList,
  GoalSourceInput,
  GoalSourceCheckInput,
  GoalSourceCheck,
  GoalEntryList,
  GoalSeenBy,
  GoalPersonInput,
  GoalTargetInput,
  GoalStepInput,
  GoalInput,
  GoalEntryInput,
  GoalOutcomeInput,
  GoalContainerInput,
  GoalPutAwayChoice,
  GoalContainerPutAwayInput,
  GoalSkipInput,
  GoalAwayInput,
  GoalSkip,
  GoalSkipList,
  GoalAway,
  GoalAwayList,
  GoalRevision,
  GoalEntryEdit,
  GoalEntryEditList,
  GoalPaceChoice,
  GoalPaceOffer,
  GoalLookback,
  GoalLookbackLine,
  GoalLookbackRange,
  GoalLookbackTrack,
  GoalPutAwayGroup,
  GoalPutAwayList,
  GoalPutAwayRow,
  GoalRepeatInput,
  GoalRepeatTarget,
  GoalReset,
  GoalResetCheckin,
  GoalResetInput,
  GoalResetRow,
  GoalResetTrack,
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
  MoneyMonth,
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
  StartFaceSession,
  StartPinSession,
  Todo,
  TodoList,
  TodoResult,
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

export function startFaceSession(overrides: Partial<StartFaceSession> = {}): StartFaceSession {
  return { personId: 3, ...overrides };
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
    isPersonNeeded: false,
    ownerIds: [],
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
        isPersonNeeded: false,
        ownerIds: [],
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

// ── Goals, as the Goals screens read them ───────────

export function goalUnit(overrides: Partial<GoalUnit> = {}): GoalUnit {
  return { kind: 'count', label: 'books', decimals: 0, stepMilli: 1000, ...overrides };
}

export function goalPace(overrides: Partial<GoalPace> = {}): GoalPace {
  return {
    text: '1 book each month',
    textInWords: 'About a book each month',
    short: '1 a month',
    shareMilli: 1000,
    dueMilli: 11_000,
    shortBy: 0,
    ...overrides,
  };
}

export function goalRunning(overrides: Partial<GoalRunning> = {}): GoalRunning {
  return {
    from: '2026-12-01',
    to: '2026-12-31',
    doneMilli: 1000,
    ofMilli: 1000,
    isMet: true,
    fraction: 1,
    label: '1 of 1 book this month',
    labelInWords: 'A book this month, done',
    ...overrides,
  };
}

export function goalStreak(overrides: Partial<GoalStreak> = {}): GoalStreak {
  return { count: 5, best: 8, label: '5 wk', ...overrides };
}

export function goalMark(overrides: Partial<GoalMark> = {}): GoalMark {
  return {
    from: '2026-12-07',
    to: '2026-12-13',
    outcome: 'hit',
    label: '7 Dec to 13 Dec',
    ...overrides,
  };
}

export function goalCatchUp(overrides: Partial<GoalCatchUp> = {}): GoalCatchUp {
  return { shortMilli: 1000, needMilli: 4000, by: '2026-12-20', ...overrides };
}

export function goalRecord(overrides: Partial<GoalRecord> = {}): GoalRecord {
  return {
    marks: [
      goalMark({ from: '2026-11-30', to: '2026-12-06', label: '30 Nov to 6 Dec' }),
      goalMark(),
    ],
    ...overrides,
  };
}

export function goalAsk(overrides: Partial<GoalAsk> = {}): GoalAsk {
  return {
    text: 'Add 8 books by Thu 31 Dec',
    textInWords: 'Keep reading to finish the year',
    short: '8 more by 31 Dec',
    amountMilli: 8000,
    by: '2026-12-31',
    isTickable: false,
    ...overrides,
  };
}

export function goalCell(overrides: Partial<GoalCell> = {}): GoalCell {
  return { on: '2026-12-14', state: 'done', label: 'Mon', entryId: 41, ...overrides };
}

export function goalPoint(overrides: Partial<GoalPoint> = {}): GoalPoint {
  return {
    on: '2026-12-14',
    valueMilli: 4000,
    fraction: 0.33,
    dueMilli: 11_000,
    ...overrides,
  };
}

export function goalAmounts(overrides: Partial<GoalAmounts> = {}): GoalAmounts {
  return {
    currentMilli: 4000,
    targetMilli: 12_000,
    remainingMilli: 8000,
    ...overrides,
  };
}

export function goalTrackCan(overrides: Partial<GoalTrackCan> = {}): GoalTrackCan {
  return { canLog: true, logPersonIds: [1, 2], ...overrides };
}

/**
Alex's number on "Read twelve books": four of twelve, a little behind the pace.
*/
export function goalTrack(overrides: Partial<GoalTrack> = {}): GoalTrack {
  return {
    trackId: 11,
    personId: 1,
    fraction: 0.33,
    dueFraction: 0.92,
    pace: goalPace(),
    health: 'behind',
    healthLabel: 'Behind',
    tone: 'attention',
    standing: '4 of 12 books',
    standingInWords: 'A third of the way there',
    hasReachedTarget: false,
    record: goalRecord(),
    ask: goalAsk(),
    cells: [goalCell()],
    series: [goalPoint()],
    amounts: goalAmounts(),
    can: goalTrackCan(),
    ...overrides,
  };
}

export function goalCan(overrides: Partial<GoalCan> = {}): GoalCan {
  return { canManage: true, canLogByHand: true, ...overrides };
}

export function goalContainerReference(
  overrides: Partial<GoalContainerRef> = {},
): GoalContainerRef {
  return { id: 1, name: 'Our year', ...overrides };
}

/**
"Read twelve books", a count goal Alex keeps alone, with one track.
*/
export function goal(overrides: Partial<Goal> = {}): Goal {
  return {
    id: 21,
    seriesId: 21,
    containerId: 2,
    containerPath: [goalContainerReference(), goalContainerReference({ id: 2, name: 'Read more' })],
    title: 'Read twelve books',
    shortTitle: 'Read books',
    typeKey: 'count',
    shape: 'total',
    frame: 'year',
    rhythm: 'month',
    isStepsOrdered: false,
    unit: goalUnit(),
    audience: 'people',
    tracking: 'each',
    ownerIds: [1],
    supportIds: [2],
    state: 'active',
    startOn: '2026-01-01',
    dueOn: '2026-12-31',
    daysLeft: 17,
    isCatchUp: false,
    tracks: [goalTrack()],
    drawings: ['bar', 'number'],
    can: goalCan(),
    ...overrides,
  };
}

export function goalStep(overrides: Partial<GoalStep> = {}): GoalStep {
  return {
    id: 1,
    title: 'Book the ferry',
    sortOrder: 1,
    isGate: false,
    isDone: false,
    ...overrides,
  };
}

export function goalPerson(overrides: Partial<GoalPerson> = {}): GoalPerson {
  return { personId: 1, role: 'owner', note: '', ...overrides };
}

export function goalNeighbour(overrides: Partial<GoalNeighbour> = {}): GoalNeighbour {
  return { id: 20, title: 'Read ten books', kind: 'repeat', ...overrides };
}

export function goalDetail(overrides: Partial<GoalDetail> = {}): GoalDetail {
  return {
    ...goal(),
    why: 'Evenings with a book beat evenings with a screen.',
    steps: [goalStep()],
    people: [goalPerson(), goalPerson({ personId: 2, role: 'support', note: 'Swaps books' })],
    revisions: [goalRevision()],
    skips: [],
    ...overrides,
  };
}

export function goalHealthCounts(overrides: Partial<GoalHealthCounts> = {}): GoalHealthCounts {
  return { onTrack: 3, push: 1, behind: 1, over: 0, none: 0, ...overrides };
}

export function goalRollupPart(overrides: Partial<GoalRollupPart> = {}): GoalRollupPart {
  return { tone: 'good', count: 3, label: '3 on track', ...overrides };
}

export function goalRollup(overrides: Partial<GoalRollup> = {}): GoalRollup {
  return {
    counts: goalHealthCounts(),
    worst: 'behind',
    label: '3 on track · 1 to pick up',
    tone: 'attention',
    parts: [
      goalRollupPart(),
      goalRollupPart({ tone: 'attention', count: 1, label: '1 to pick up' }),
    ],
    goalsOpen: 5,
    goalsDone: 1,
    ...overrides,
  };
}

export function goalList(overrides: Partial<GoalList> = {}): GoalList {
  return {
    goals: [goal()],
    rollup: goalRollup(),
    isMoreForParents: false,
    ...overrides,
  };
}

export function goalType(overrides: Partial<GoalType> = {}): GoalType {
  return {
    key: 'count',
    label: 'Count',
    blurb: 'Add up things as you do them, like books read.',
    shape: 'total',
    direction: 'at_least',
    unit: goalUnit(),
    frames: ['by_date', 'year', 'repeating', 'open'],
    periods: ['week', 'month', 'year'],
    rhythms: ['week', 'month', 'quarter', 'year', 'whole'],
    quickAddsMilli: [1000],
    drawings: ['bar', 'number'],
    canCatchUp: false,
    ...overrides,
  };
}

export function goalTypeField(overrides: Partial<GoalTypeField> = {}): GoalTypeField {
  return {
    key: 'plants',
    label: 'Which plants',
    help: 'Pick the plants that count.',
    kind: 'many',
    isRequired: true,
    ...overrides,
  };
}

export function goalSourceState(overrides: Partial<GoalSourceState> = {}): GoalSourceState {
  return {
    offerKey: 'example.waterings',
    module: 'example',
    state: 'ok',
    detail: '',
    hand: 'beside',
    ...overrides,
  };
}

export function goalChoice(overrides: Partial<GoalChoice> = {}): GoalChoice {
  return { value: 'fern', label: 'Fern', group: '', thing: '', ...overrides };
}

export function goalChoiceList(overrides: Partial<GoalChoiceList> = {}): GoalChoiceList {
  return { choices: [goalChoice()], ...overrides };
}

export function goalSourceInput(overrides: Partial<GoalSourceInput> = {}): GoalSourceInput {
  return { picked: { plants: ['fern'] }, ...overrides };
}

export function goalSourceCheckInput(
  overrides: Partial<GoalSourceCheckInput> = {},
): GoalSourceCheckInput {
  return { picked: { plants: ['fern'] }, ...overrides };
}

export function goalSourceCheck(overrides: Partial<GoalSourceCheck> = {}): GoalSourceCheck {
  return { state: 'ok', detail: '', ...overrides };
}

export function goalTypeList(overrides: Partial<GoalTypeList> = {}): GoalTypeList {
  return { types: [goalType()], ...overrides };
}

export function goalContainer(overrides: Partial<GoalContainer> = {}): GoalContainer {
  return {
    id: 2,
    parentId: 1,
    depth: 2,
    name: 'Read more',
    note: '',
    sortOrder: 1,
    isPutAway: false,
    path: [goalContainerReference(), goalContainerReference({ id: 2, name: 'Read more' })],
    rollup: goalRollup(),
    ...overrides,
  };
}

export function goalContainerList(overrides: Partial<GoalContainerList> = {}): GoalContainerList {
  const top = goalContainer({
    id: 1,
    depth: 1,
    name: 'Our year',
    sortOrder: 0,
    path: [goalContainerReference()],
  });
  delete top.parentId;
  return { containers: [top, goalContainer()], isMoreForParents: false, ...overrides };
}

export function goalContainerDetail(
  overrides: Partial<GoalContainerDetail> = {},
): GoalContainerDetail {
  return {
    ...goalContainer(),
    containers: [],
    goals: [goal()],
    ...overrides,
  };
}

export function goalEntry(overrides: Partial<GoalEntry> = {}): GoalEntry {
  return {
    id: 41,
    trackId: 11,
    on: '2026-12-13',
    valueMilli: 1000,
    personId: 1,
    note: 'Finished the lake book',
    detail: {},
    origin: 'hand',
    isVoided: false,
    isEdited: false,
    isSuperseded: false,
    isPossibleDuplicate: false,
    canChange: true,
    ...overrides,
  };
}

export function goalEntryList(overrides: Partial<GoalEntryList> = {}): GoalEntryList {
  return { entries: [goalEntry()], isMoreForParents: false, ...overrides };
}

// ── What Goals writes, and what its writes answer ───

export function goalSeenBy(overrides: Partial<GoalSeenBy> = {}): GoalSeenBy {
  return { audience: 'people', personIds: [3, 4], ...overrides };
}

export function goalPersonInput(overrides: Partial<GoalPersonInput> = {}): GoalPersonInput {
  return { personId: 1, role: 'owner', note: '', ...overrides };
}

export function goalTargetInput(overrides: Partial<GoalTargetInput> = {}): GoalTargetInput {
  return { personId: 1, targetMilli: 12_000, ...overrides };
}

export function goalStepInput(overrides: Partial<GoalStepInput> = {}): GoalStepInput {
  return { title: 'Book the ferry', isGate: false, ...overrides };
}

/**
"Read twelve books", as the form sends it for Alex alone.
*/
export function goalInput(overrides: Partial<GoalInput> = {}): GoalInput {
  return {
    containerId: 2,
    title: 'Read twelve books',
    shortTitle: 'Read books',
    why: 'Evenings with a book beat evenings with a screen.',
    typeKey: 'count',
    frame: 'year',
    startOn: '2026-01-01',
    dueOn: '2026-12-31',
    rhythm: 'month',
    audience: 'people',
    tracking: 'each',
    people: [goalPersonInput()],
    targets: [goalTargetInput()],
    ...overrides,
  };
}

export function goalEntryInput(overrides: Partial<GoalEntryInput> = {}): GoalEntryInput {
  return {
    trackId: 11,
    valueMilli: 1000,
    on: '2026-12-13',
    note: 'Finished the lake book',
    detail: {},
    via: 'hand',
    ...overrides,
  };
}

export function goalOutcomeInput(overrides: Partial<GoalOutcomeInput> = {}): GoalOutcomeInput {
  return { outcome: 'reached', ...overrides };
}

export function goalContainerInput(
  overrides: Partial<GoalContainerInput> = {},
): GoalContainerInput {
  return { name: 'Read more', note: '', parentId: 1, ...overrides };
}

export function goalPutAwayChoice(overrides: Partial<GoalPutAwayChoice> = {}): GoalPutAwayChoice {
  return { goalId: 21, outcome: 'dropped', ...overrides };
}

export function goalContainerPutAwayInput(
  overrides: Partial<GoalContainerPutAwayInput> = {},
): GoalContainerPutAwayInput {
  return { goals: [], ...overrides };
}

export function goalSkipInput(overrides: Partial<GoalSkipInput> = {}): GoalSkipInput {
  return { goalId: 21, personId: 1, on: '2026-12-09', reason: 'Away at camp', ...overrides };
}

export function goalAwayInput(overrides: Partial<GoalAwayInput> = {}): GoalAwayInput {
  return { personId: 3, fromOn: '2026-12-21', toOn: '2026-12-27', reason: 'Camp', ...overrides };
}

export function goalSkip(overrides: Partial<GoalSkip> = {}): GoalSkip {
  return {
    id: 5,
    goalId: 21,
    personId: 1,
    fromOn: '2026-12-07',
    toOn: '2026-12-13',
    kind: 'skip',
    reason: 'Away at camp',
    createdById: 2,
    createdAt: '2026-12-14T09:00:00Z',
    ...overrides,
  };
}

export function goalSkipList(overrides: Partial<GoalSkipList> = {}): GoalSkipList {
  return { skips: [goalSkip()], ...overrides };
}

export function goalAway(overrides: Partial<GoalAway> = {}): GoalAway {
  return {
    id: 6,
    personId: 3,
    fromOn: '2026-12-21',
    toOn: '2026-12-27',
    reason: 'Camp',
    createdById: 1,
    createdAt: '2026-12-14T09:00:00Z',
    ...overrides,
  };
}

export function goalAwayList(overrides: Partial<GoalAwayList> = {}): GoalAwayList {
  return { away: [goalAway()], ...overrides };
}

export function goalRevision(overrides: Partial<GoalRevision> = {}): GoalRevision {
  return {
    id: 8,
    trackId: 11,
    field: 'target_milli',
    effectiveOn: '2026-11-30',
    reason: 'Raised after a strong month',
    byId: 1,
    at: '2026-11-29T20:00:00Z',
    oldMilli: 8000,
    newMilli: 12_000,
    ...overrides,
  };
}

export function goalEntryEdit(overrides: Partial<GoalEntryEdit> = {}): GoalEntryEdit {
  return {
    at: '2026-12-14T08:00:00Z',
    byId: 1,
    kind: 'changed',
    oldOn: '2026-12-13',
    newOn: '2026-12-13',
    oldValueMilli: 3000,
    newValueMilli: 4000,
    oldNote: '',
    newNote: 'Long loop',
    oldDetail: {},
    newDetail: {},
    ...overrides,
  };
}

export function goalEntryEditList(overrides: Partial<GoalEntryEditList> = {}): GoalEntryEditList {
  return { edits: [goalEntryEdit()], ...overrides };
}

export function goalPaceChoice(overrides: Partial<GoalPaceChoice> = {}): GoalPaceChoice {
  return { rhythm: 'month', shareMilli: 1000, sentence: '1 book each month', ...overrides };
}

export function goalPaceOffer(overrides: Partial<GoalPaceOffer> = {}): GoalPaceOffer {
  return {
    isAsked: true,
    rhythms: [
      goalPaceChoice(),
      goalPaceChoice({ rhythm: 'quarter', shareMilli: 3000, sentence: '3 books each quarter' }),
    ],
    chosen: 'month',
    canCatchUp: false,
    ...overrides,
  };
}

export function goalResetTrack(overrides: Partial<GoalResetTrack> = {}): GoalResetTrack {
  return {
    trackId: 11,
    health: 'on_track',
    healthLabel: 'On track',
    week: 'On track this week',
    nextAsk: '1 book by the end of the month',
    ...overrides,
  };
}

export function goalResetRow(overrides: Partial<GoalResetRow> = {}): GoalResetRow {
  return { goal: goal(), tracks: [goalResetTrack()], note: '', ...overrides };
}

export function goalReset(overrides: Partial<GoalReset> = {}): GoalReset {
  return { monday: '2026-12-14', isFinished: false, rows: [goalResetRow()], ...overrides };
}

export function goalResetCheckin(overrides: Partial<GoalResetCheckin> = {}): GoalResetCheckin {
  return { goalId: 1, note: 'Finished the lake book', ...overrides };
}

export function goalResetInput(overrides: Partial<GoalResetInput> = {}): GoalResetInput {
  return { checkins: [goalResetCheckin()], isFinished: false, ...overrides };
}

export function goalLookbackTrack(overrides: Partial<GoalLookbackTrack> = {}): GoalLookbackTrack {
  return {
    trackId: 11,
    standing: '412 books of 1,000',
    inside: '412 books of 1,000 so far, 310 of them in 2027',
    ...overrides,
  };
}

export function goalLookbackLine(overrides: Partial<GoalLookbackLine> = {}): GoalLookbackLine {
  return {
    goal: goal(),
    containerId: 1,
    result: 'going',
    since: 'Since March 2026',
    runsTo: 'Runs to June 2028',
    keptIn: '',
    tracks: [goalLookbackTrack()],
    ...overrides,
  };
}

export function goalLookbackRange(overrides: Partial<GoalLookbackRange> = {}): GoalLookbackRange {
  return { label: 'This year', from: '2026-01-01', to: '2026-12-21', ...overrides };
}

export function goalLookback(overrides: Partial<GoalLookback> = {}): GoalLookback {
  return {
    from: '2026-01-01',
    to: '2026-12-21',
    containers: [goalContainer()],
    lines: [goalLookbackLine()],
    ranges: [goalLookbackRange()],
    isMoreForParents: false,
    ...overrides,
  };
}

export function goalPutAwayRow(overrides: Partial<GoalPutAwayRow> = {}): GoalPutAwayRow {
  return {
    goal: goal(),
    endedLabel: 'Put away with Summer 2026',
    keptIn: '',
    canRepeat: true,
    ...overrides,
  };
}

export function goalPutAwayGroup(overrides: Partial<GoalPutAwayGroup> = {}): GoalPutAwayGroup {
  return { container: goalContainer(), goals: [goalPutAwayRow()], ...overrides };
}

export function goalPutAwayList(overrides: Partial<GoalPutAwayList> = {}): GoalPutAwayList {
  return { groups: [goalPutAwayGroup()], isMoreForParents: false, ...overrides };
}

export function goalRepeatTarget(overrides: Partial<GoalRepeatTarget> = {}): GoalRepeatTarget {
  return { personId: 1, targetMilli: 52_000, ...overrides };
}

export function goalRepeatInput(overrides: Partial<GoalRepeatInput> = {}): GoalRepeatInput {
  return { dueOn: '2027-12-31', targets: [goalRepeatTarget()], ...overrides };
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
December as a parent is sent it: three limits, one of them reached, and a pot.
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
    ...overrides,
  };
}
