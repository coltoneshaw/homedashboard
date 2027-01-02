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
  Away,
  Board,
  BoardItem,
  CalendarEvent,
  CalendarEventDetail,
  CalendarEventSource,
  CalendarFeed,
  ChoreAhead,
  ChoreDay,
  ChoreExtra,
  ChoreFamily,
  ChoreItem,
  ChoreJob,
  ChoreJobs,
  ChorePerson,
  ChoreTick,
  ChoreTickInput,
  ChoreTickResult,
  ChoreTicks,
  ChoreTrip,
  ChoreTripDay,
  ChoreTripJob,
  ChoreTripWeek,
  ChoreTrips,
  ChoreWeek,
  ChoreWeekJob,
  ChoreWinner,
  ChoresBoard,
  ConnectionState,
  ConnectionStateList,
  DayItem,
  DayLink,
  HouseLinkStatus,
  HouseLinkToken,
  HouseLinkTokenMade,
  Device,
  DeviceClaim,
  DeviceClaimState,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  Film,
  FilmDetail,
  FilmList,
  FitnessComing,
  FitnessExercise,
  FitnessLift,
  FitnessNext,
  FitnessNextLift,
  FitnessPlates,
  FitnessRecent,
  FitnessRegular,
  FitnessRegulars,
  FitnessSet,
  FitnessStrengthList,
  FitnessWeek,
  Friday,
  PeopleContact,
  PeopleTouch,
  PeopleDate,
  PeopleNextDate,
  Goal,
  GoalAmounts,
  GoalAsk,
  GoalByGoal,
  GoalCan,
  GoalCatchUp,
  GoalCell,
  GoalChoice,
  GoalContainer,
  GoalContainerChange,
  GoalContainerDetail,
  GoalContainerInput,
  GoalContainerList,
  GoalContainerRef,
  GoalDetail,
  GoalEntry,
  GoalEntryList,
  GoalEntryLog,
  GoalHealthCounts,
  GoalList,
  GoalPlusItem,
  GoalPlusList,
  GoalLostStreak,
  GoalMark,
  GoalNeighbor,
  GoalPace,
  GoalPerson,
  GoalPoint,
  GoalRecord,
  GoalRollup,
  GoalRollupPart,
  GoalRunning,
  GoalSeriesList,
  GoalSkip,
  GoalSourceCheck,
  GoalSourceState,
  GoalStep,
  GoalStreak,
  GoalTrack,
  GoalTrackCan,
  GoalType,
  GoalTypeField,
  GoalTypeList,
  GoalUnit,
  GoalUse,
  GoalYear,
  GoalYearMark,
  Health,
  House,
  HouseBins,
  HouseCamera,
  HouseDoor,
  HouseGarage,
  HouseLaundry,
  HouseLight,
  HouseSensor,
  HouseSwitch,
  HouseScene,
  HouseSignals,
  HouseSpeaker,
  HouseThermostat,
  HouseVacuum,
  HouseVacuumMapChoice,
  HouseVacuumRoomChoice,
  HouseVacuumRooms,
  HouseThing,
  IdleAlbum,
  IdleAlbums,
  IdlePhoto,
  IdlePhotos,
  IdlePreview,
  IdleSettings,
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
  IntegrationNeeds,
  IntegrationOAuth,
  IntegrationSecret,
  IntegrationSecretInput,
  IntegrationTest,
  LeaveTime,
  LiveChange,
  LiveHello,
  LivePing,
  LogActor,
  LogCall,
  LogChange,
  LogEntry,
  LogList,
  MadeBoard,
  ListDetail,
  ListItem,
  ListsCleared,
  ListSummaries,
  ListSummary,
  ListTotals,
  MealGroceryItem,
  MealIngredient,
  MealPlan,
  MealPlanCopy,
  MealPlanDay,
  MealPlanPrep,
  MealRecipe,
  MealRecipeList,
  MealRecipeSummary,
  MealStep,
  MealStockItem,
  MealStockList,
  MealToBuy,
  Module,
  ModuleList,
  ModuleSettings,
  MoneyAccounts,
  MoneyBudget,
  MoneyCategory,
  MoneyCategoryKind,
  MoneyCheckin,
  MoneyCheckinNote,
  MoneyComing,
  MoneyComingItem,
  MoneyDay,
  MoneyFlowMonth,
  MoneyGroup,
  MoneyKid,
  MoneyMonth,
  MoneyReview,
  MoneySavings,
  MoneySpend,
  NewsHeadlines,
  Notice,
  Output,
  OutputAnswer,
  OutputAsk,
  OutputFact,
  OutputField,
  OutputMonth,
  OutputReaders,
  OutputStatus,
  Person,
  PersonDay,
  PersonDetail,
  PersonDetailList,
  PersonInput,
  PersonList,
  PersonLog,
  PersonLogEntry,
  PersonLogLink,
  PersonLogSeen,
  PersonTodoList,
  PhoneQuietHours,
  Pillar,
  PillarList,
  PlanItem,
  PlusAction,
  Push,
  PushPhone,
  PushPhones,
  PushThisPhone,
  PushType,
  Redemption,
  RedemptionResult,
  Redemptions,
  Repeat,
  Reward,
  RewardChoice,
  RewardGot,
  RewardShop,
  ScreenLock,
  SeerrUser,
  Session,
  SetPin,
  Settings,
  SettingsInput,
  SetupCheck,
  SetupCheckInput,
  SetupInput,
  ShopReward,
  ShowWhen,
  ShownState,
  Sounds,
  StarAdjust,
  StarBank,
  StarEntry,
  StarLedger,
  StarLight,
  StarRules,
  StartFaceSession,
  StartPinSession,
  StockQuotes,
  Sun,
  Task,
  TaskList,
  TemplateTile,
  Theme,
  ThemeBanner,
  ThemeLook,
  Themes,
  Todo,
  TodoList,
  TodoNotice,
  TodoResult,
  TomorrowPlan,
  Uses,
  Visibility,
  VisibilityAudience,
  VisibilityRule,
  VisibleThing,
  VoiceGuess,
  VoiceItem,
  VoiceListened,
  VoiceProposal,
  Weather,
  Project,
  ProjectChanged,
  ProjectGuest,
  ProjectList,
  ProjectListAway,
  ProjectTemplate,
  ProjectTemplateDetail,
} from '@/lib/wire';
import { modules } from '@/app/modules';

/**
A built row with some of its optional fields left out, as the server leaves
them out: `without(chorePerson(), 'place')`.
*/
export function without<T extends object, K extends keyof T>(row: T, ...keys: K[]): Omit<T, K> {
  return Object.fromEntries(
    Object.entries(row).filter(([key]) => keys.every((each) => each !== key)),
  ) as Omit<T, K>;
}

/**
10:05 on Monday 14 December 2026 in America/Chicago, the instant the seed data
and the screenshots are laid out around.
*/
const NOW = '2026-12-14T16:05:00Z';
const TODAY = '2026-12-14';
const VERSION = 'test';

// ── Idle photos ─────────────────────────────────────

export function idleSettings(overrides: Partial<IdleSettings> = {}): IdleSettings {
  return {
    album: 'Dashboard',
    slotSeconds: 10,
    bigSlotMinutes: 5,
    fadeSeconds: 2,
    shuffle: true,
    dimPercent: 40,
    ...overrides,
  };
}

const IDLE_SIZES = {
  wide: { width: 2400, height: 1500 },
  tall: { width: 1500, height: 2400 },
  square: { width: 1800, height: 1800 },
} as const;

/**
One photo, a wide one unless `shape` says otherwise. The id is `sample-01`
unless `id` names it.
*/
export function idlePhoto(overrides: Partial<IdlePhoto> = {}): IdlePhoto {
  const id = overrides.id ?? 'sample-01';
  const shape = overrides.shape ?? 'wide';
  return {
    id,
    shape,
    ...IDLE_SIZES[shape],
    color: '#9bd0f5',
    url: `/api/v1/idle/photos/${id}/image`,
    ...overrides,
  };
}

/**
One album of a photo service, as its list gives it.
*/
export function idleAlbum(overrides: Partial<IdleAlbum> = {}): IdleAlbum {
  return { id: 'a-1', name: 'Family', count: 120, ...overrides };
}

/**
The albums of a photo service, answering.
*/
export function idleAlbums(overrides: Partial<IdleAlbums> = {}): IdleAlbums {
  return { state: 'connected', albums: [idleAlbum()], more: false, ...overrides };
}

/**
Up to six photos of one album, answering.
*/
export function idlePreview(overrides: Partial<IdlePreview> = {}): IdlePreview {
  return {
    state: 'connected',
    photos: ['p-1', 'p-2', 'p-3'].map((id) => idlePhoto({ id })),
    ...overrides,
  };
}

/**
The sample set as the server sends it before a photo service is connected:
nine wide, six tall and nine square.
*/
export function idlePhotos(overrides: Partial<IdlePhotos> = {}): IdlePhotos {
  const cycle = ['wide', 'square', 'tall', 'square', 'wide', 'tall', 'square', 'wide'] as const;
  return {
    isSameForWall: true,
    state: 'placeholder',
    photos: Array.from({ length: 24 }, (_, n) =>
      idlePhoto({
        shape: cycle[n % cycle.length] ?? 'wide',
        id: `sample-${String(n + 1).padStart(2, '0')}`,
      }),
    ),
    settings: idleSettings(),
    version: 'sample',
    ...overrides,
  };
}

// ── System ──────────────────────────────────────────

export function health(overrides: Partial<Health> = {}): Health {
  return { status: 'ok', version: VERSION, database: 'ok', ...overrides };
}

export function repeat(overrides: Partial<Repeat> = {}): Repeat {
  return { every: 'day', interval: 1, ...overrides };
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
    failureMissing: '',
    failures: 0,
    canSync: false,
    isPerPerson: false,
    isShared: false,
    canTypeSecrets: true,
    holdsLabel: '',
    holds: [],
    canOpenHolds: false,
    accounts: [],
    secrets: [],
    ...overrides,
  };
}

export function integrationSecret(overrides: Partial<IntegrationSecret> = {}): IntegrationSecret {
  return {
    name: 'API_KEY',
    label: 'API key',
    isSet: false,
    source: 'none',
    canType: true,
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

export function integrationOAuth(overrides: Partial<IntegrationOAuth> = {}): IntegrationOAuth {
  return {
    redirectUrl: 'http://wall.test/api/v1/integrations/ynab/authorize/callback',
    canConnect: true,
    ...overrides,
  };
}

export function integrationNeeds(overrides: Partial<IntegrationNeeds> = {}): IntegrationNeeds {
  return { field: 'budget', message: 'Pick which budget to use.', ...overrides };
}

export function integrationTest(overrides: Partial<IntegrationTest> = {}): IntegrationTest {
  return { state: 'connected', at: NOW, ...overrides };
}

export function integrationChoice(overrides: Partial<IntegrationChoice> = {}): IntegrationChoice {
  return { value: 'family', label: 'Family', ...overrides };
}

export function integrationChoiceList(
  overrides: Partial<IntegrationChoiceList> = {},
): IntegrationChoiceList {
  return { choices: [integrationChoice()], ...overrides };
}

// ── A person's log ──────────────────────────────────

/**
One entry in Fi's log, a little before the fixtures' now. It names no one who did it: that is Fi herself.
*/
export function personLogEntry(overrides: Partial<PersonLogEntry> = {}): PersonLogEntry {
  return {
    id: 1,
    personId: 3,
    at: '2026-12-14T15:30:00Z',
    module: 'me',
    kind: 'given',
    title: 'Jo gave you Pack the library books',
    isParents: false,
    isNew: false,
    ...overrides,
  };
}

/**
A page of a person's log: newest first, nothing older, nothing new.
*/
export function personLog(overrides: Partial<PersonLog> = {}): PersonLog {
  return { entries: [personLogEntry()], more: false, hasNew: false, ...overrides };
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
    isHealth: false,
    location: '',
    personIds: [],
    sources: [{ feedId: 1, feedName: 'Family' }],
    kind: 'event',
    timeLabel: '5:00 to 6:00',
    startLabel: '5:00',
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
    guests: [{ name: 'Jo', response: 'yes' }],
    repeatLabel: '',
    seenBy: { audience: 'everyone', personIds: [] },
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
    isHealth: false,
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
    isLink: false,
    // The address is the field the server names; no other setting is.
    isAddress: (overrides.key ?? 'url') === 'url',
    isPickedAlone: false,
    kind: 'text',
    ...overrides,
  };
}

export function integrationSecretInput(
  overrides: Partial<IntegrationSecretInput> = {},
): IntegrationSecretInput {
  return { value: 'typed-key', ...overrides };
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
    failureMissing: '',
    failures: 0,
    canSync: false,
    isPerPerson: false,
    isShared: false,
    canTypeSecrets: false,
    holdsLabel: '',
    holds: [],
    canOpenHolds: false,
    accounts: [],
    secrets: [],
    ...overrides,
  };
}

export function connectionState(overrides: Partial<ConnectionState> = {}): ConnectionState {
  return { key: 'ynab', name: 'YNAB', state: 'connected', sample: false, ...overrides };
}

export function connectionStateList(
  overrides: Partial<ConnectionStateList> = {},
): ConnectionStateList {
  return { states: [connectionState()], ...overrides };
}

export function integrationList(overrides: Partial<IntegrationList> = {}): IntegrationList {
  return {
    integrations: [integration(), plannedIntegration()],
    ...overrides,
  };
}

// ── Boards ──────────────────────────────────────────

/**
A board nobody has arranged, as the server answers for whoever asked.
*/
export function board(overrides: Partial<Board> = {}): Board {
  return {
    key: 'today',
    isArranged: false,
    canArrange: false,
    isLocked: false,
    items: [],
    ...overrides,
  };
}

/**
The answer to GET /modules: every module as the server lists it, and every
widget whoever asked may see a tile of. Left out, `widgets` is every widget
the app knows, as a parent is sent; a test about a reader who sees less names
the ones they are sent.
*/
export function moduleList(overrides: Partial<ModuleList> = {}): ModuleList {
  return {
    modules: [],
    widgets: modules.flatMap((module) => (module.widgets ?? []).map((widget) => widget.id)),
    ...overrides,
  };
}

/**
One module as `GET /modules` lists it: on, not core, its own page open.
*/
export function moduleEntry(overrides: Partial<Module> = {}): Module {
  return {
    id: 'chores',
    name: 'Chores',
    about: 'Jobs, stars and what is up for grabs.',
    isEnabled: true,
    isCore: false,
    pages: ['/chores'],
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
    away: false,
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

export function setupCheck(overrides: Partial<SetupCheck> = {}): SetupCheck {
  return { firstParent: 'new', ...overrides };
}

export function setupCheckInput(overrides: Partial<SetupCheckInput> = {}): SetupCheckInput {
  return { setupCode: 'K7QM-3XPD-HR4T', ...overrides };
}

export function setupInput(overrides: Partial<SetupInput> = {}): SetupInput {
  return {
    setupCode: 'K7QM-3XPD-HR4T',
    name: 'Sam',
    pin: '2468',
    deviceName: 'Living room wall',
    kind: 'wall',
    ...overrides,
  };
}

export function startFaceSession(overrides: Partial<StartFaceSession> = {}): StartFaceSession {
  return { personId: 3, ...overrides };
}

export function startPinSession(overrides: Partial<StartPinSession> = {}): StartPinSession {
  return { pin: '1234', ...overrides };
}

export function settings(overrides: Partial<Settings> = {}): Settings {
  return {
    householdName: 'The Alder House',
    timezone: 'America/Chicago',
    resetWeekday: 7,
    dinnerTime: '18:00',
    idleSeconds: 90,
    placeSet: false,
    ...overrides,
  };
}

export function phoneQuietHours(overrides: Partial<PhoneQuietHours> = {}): PhoneQuietHours {
  return { enabled: true, start: '22:00', end: '06:00', ...overrides };
}

export function settingsInput(overrides: Partial<SettingsInput> = {}): SettingsInput {
  return { ...settings(), ...overrides };
}

// ── People and pillars ──────────────────────────────

/**
Alex, the first of the seed family.
*/
export function person(overrides: Partial<Person> = {}): Person {
  return {
    id: 1,
    name: 'Alex',
    initial: 'A',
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
      person({ id: 2, name: 'Jo', initial: 'J', color: '#ffb3d4', sortOrder: 2, leftCount: 7 }),
      person({
        id: 3,
        name: 'Fi',
        initial: 'F',
        color: '#9be7b8',
        role: 'kid',
        sortOrder: 3,
        hasPin: false,
        leftCount: 7,
      }),
      person({
        id: 4,
        name: 'Wren',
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
    name: 'Alex',
    initial: 'A',
    color: '#9ec9ff',
    role: 'parent',
    birthday: '1990-01-01',
    ssoSubject: 'alex',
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
        name: 'Fi',
        initial: 'F',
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
    name: 'Wren',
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

/**
A screen that took too many wrong PINs: no PIN sign-in on it until
pinLockedUntil, a day after the first of them, unless a parent unlocks it.
*/
export function pinLockedDevice(overrides: Partial<Device> = {}): Device {
  return device({
    id: 3,
    name: 'Kitchen tablet',
    kind: 'browser',
    pinLockedUntil: '2026-12-15T16:05:00Z',
    ...overrides,
  });
}

export function deviceList(overrides: Partial<DeviceList> = {}): DeviceList {
  return {
    devices: [
      device(),
      // Never opened yet, with an idle time of its own.
      {
        id: 2,
        name: "Jo's phone",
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

/**
A code to add this screen, good for years, read again every three seconds.
*/
export function deviceClaim(overrides: Partial<DeviceClaim> = {}): DeviceClaim {
  return { code: 'K7QM-3XPD', expiresAt: '2099-01-01T00:00:00Z', pollSeconds: 3, ...overrides };
}

/**
The code still waits for a parent.
*/
export function deviceClaimState(overrides: Partial<DeviceClaimState> = {}): DeviceClaimState {
  return { state: 'waiting', expiresAt: '2099-01-01T00:00:00Z', ...overrides };
}

export function deviceCreated(overrides: Partial<DeviceCreated> = {}): DeviceCreated {
  const code = enrollDevice().token;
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
    enrollUrl: `http://dashboard.test/enroll#${code}`,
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
Fi's task with no due day, given by Alex, as GET /tasks sends it.
*/
export function task(overrides: Partial<Task> = {}): Task {
  return {
    id: 5,
    title: 'Pack the library books',
    personId: 3,
    note: '',
    createdById: 1,
    repeatLabel: '',
    ...overrides,
  };
}

export function taskList(overrides: Partial<TaskList> = {}): TaskList {
  return { items: [task()], ...overrides };
}

/**
A weekly chore of Fi's, not done yet, worth one star.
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
      // A task is not a chore, so it earns nothing.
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

export function todoNotice(overrides: Partial<TodoNotice> = {}): TodoNotice {
  return {
    id: 1,
    type: 'meals.toBuy',
    module: 'meals',
    title: '2 to buy',
    detail: '',
    level: 'attention',
    count: 2,
    ...overrides,
  };
}

/**
One thing in a person's day: an event at 9:00 to 10:00 on Monday, December 14
in the household's zone, Alex's.
*/
export function dayItem(overrides: Partial<DayItem> = {}): DayItem {
  return {
    kind: 'event',
    id: 'e-1',
    title: 'Dentist',
    startsAt: '2026-12-14T09:00:00-06:00',
    endsAt: '2026-12-14T10:00:00-06:00',
    timeLabel: '9:00 to 10:00',
    isAllDay: false,
    isFamily: false,
    personIds: [1],
    isCook: false,
    ...overrides,
  };
}

/**
A person's day on Monday, December 14, with what the test puts in it.
*/
export function personDay(overrides: Partial<PersonDay> = {}): PersonDay {
  return {
    date: '2026-12-14',
    now: NOW,
    items: [],
    isMoreForParents: false,
    ...overrides,
  };
}

export function personTodoList(overrides: Partial<PersonTodoList> = {}): PersonTodoList {
  return { left: 0, overdue: [], today: [], notices: [], comingUp: [], ...overrides };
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
    spentThisWeek: 0,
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

// ── Chores, stars and rewards ───────────────────────

export function choreItem(overrides: Partial<ChoreItem> = {}): ChoreItem {
  return {
    id: 1,
    title: 'Feed the cat',
    note: '',
    repeatLabel: 'Every day',
    stretchLabel: '',
    stretchName: '',
    isEveryDay: true,
    stars: 1,
    dayPart: 'morning',
    sortOrder: 1,
    due: 'today',
    isDone: false,
    // As the server sends it: only a done job can be taken back, and the reader here may.
    canUntick: overrides.isDone === true,
    ...overrides,
  };
}

export function choreJob(overrides: Partial<ChoreJob> = {}): ChoreJob {
  return {
    id: 10,
    title: 'Feed the cat',
    repeat: { every: 'day', interval: 1 },
    startsOn: TODAY,
    repeatLabel: 'Every day',
    stars: 1,
    dayPart: 'morning',
    sortOrder: 1,
    ...overrides,
  };
}

export function choreJobs(overrides: Partial<ChoreJobs> = {}): ChoreJobs {
  return { jobs: [choreJob()], ...overrides };
}

export function choreAhead(overrides: Partial<ChoreAhead> = {}): ChoreAhead {
  return { personId: 2, stars: 1, ...overrides };
}

export function choreExtra(overrides: Partial<ChoreExtra> = {}): ChoreExtra {
  return { personId: 2, jobs: 1, stars: 2, ...overrides };
}

export function choreTripJob(overrides: Partial<ChoreTripJob> = {}): ChoreTripJob {
  return { jobId: 10, standInId: 3, ...overrides };
}

export function choreTrip(overrides: Partial<ChoreTrip> = {}): ChoreTrip {
  return {
    id: 1,
    firstDay: '2026-12-22',
    lastDay: '2026-12-26',
    jobs: [choreTripJob()],
    ...overrides,
  };
}

export function choreTrips(overrides: Partial<ChoreTrips> = {}): ChoreTrips {
  return { trips: [choreTrip()], ...overrides };
}

/**
A job on a day. Passing `ownerId` or `doerId` as undefined leaves it off the wire, as the server does.
*/
export function choreWeekJob(
  overrides: Partial<Omit<ChoreWeekJob, 'ownerId' | 'doerId'>> & {
    ownerId?: number | undefined;
    doerId?: number | undefined;
  } = {},
): ChoreWeekJob {
  const { ownerId, doerId, ...rest } = { ownerId: 3, doerId: 3, ...overrides };
  return {
    jobId: 10,
    title: 'Feed the cat',
    isExcused: false,
    isHandedOver: false,
    ...rest,
    ...(ownerId !== undefined && { ownerId }),
    ...(doerId !== undefined && { doerId }),
  };
}

export function choreTripDay(overrides: Partial<ChoreTripDay> = {}): ChoreTripDay {
  return { day: '2026-12-14', away: [], jobs: [choreWeekJob()], ...overrides };
}

/**
The week of Monday 14 December, seven plain days; a test changes the days it cares about.
*/
export function choreTripWeek(overrides: Partial<ChoreTripWeek> = {}): ChoreTripWeek {
  const days = Array.from({ length: 7 }, (_, index) =>
    choreTripDay({ day: `2026-12-${String(14 + index)}` }),
  );
  return { weekStart: '2026-12-14', days, extra: [], ...overrides };
}

export function reward(overrides: Partial<Reward> = {}): Reward {
  return { id: 1, title: 'Pick the film', cost: 10, isOnWheel: false, sortOrder: 1, ...overrides };
}

export function shopReward(overrides: Partial<ShopReward> = {}): ShopReward {
  return { ...reward(), starsToGo: 0, ...overrides };
}

export function rewardShop(overrides: Partial<RewardShop> = {}): RewardShop {
  return { balance: 12, spinCost: 20, starsToSpin: 8, rewards: [shopReward()], ...overrides };
}

export function choreWeek(overrides: Partial<ChoreWeek> = {}): ChoreWeek {
  return { weekStart: '2026-12-07', stars: 6, place: 1, ...overrides };
}

export function chorePerson(overrides: Partial<ChorePerson> = {}): ChorePerson {
  return {
    personId: 1,
    starsThisWeek: 0,
    starsLastWeek: 0,
    place: 1,
    placeLastWeek: 1,
    weeks: [],
    doneSoFar: 0,
    dueSoFar: 0,
    leftThisWeek: 0,
    leftStars: 0,
    leftToday: 0,
    canTick: true,
    jobs: [],
    ...overrides,
  };
}

export function choreWinner(overrides: Partial<ChoreWinner> = {}): ChoreWinner {
  return { personId: 1, stars: 9, ...overrides };
}

export function choreFamily(overrides: Partial<ChoreFamily> = {}): ChoreFamily {
  return { doneSoFar: 0, dueSoFar: 0, starsThisWeek: 0, starsLastWeek: 0, ...overrides };
}

export function choreDay(overrides: Partial<ChoreDay> = {}): ChoreDay {
  return { date: '2026-12-14', done: [], ...overrides };
}

export function choresBoard(overrides: Partial<ChoresBoard> = {}): ChoresBoard {
  return {
    date: '2026-12-14',
    weekStart: '2026-12-14',
    weekEnd: '2026-12-20',
    monthStart: '2026-12-01',
    family: choreFamily(),
    people: [],
    grabs: [],
    days: [],
    isMoreForParents: false,
    defaultStars: 1,
    ...overrides,
  };
}

export function choreTickInput(overrides: Partial<ChoreTickInput> = {}): ChoreTickInput {
  return { ...overrides };
}

export function choreTickResult(overrides: Partial<ChoreTickResult> = {}): ChoreTickResult {
  return {
    item: choreItem({ isDone: true, doneOn: '2026-12-14' }),
    starsAdded: 1,
    starBalance: 13,
    ...overrides,
  };
}

export function choreTick(overrides: Partial<ChoreTick> = {}): ChoreTick {
  return {
    id: 1,
    jobId: 1,
    title: 'Feed the cat',
    personId: 1,
    tickedOn: '2026-12-14',
    periodStart: '2026-12-14',
    stars: 1,
    ...overrides,
  };
}

export function choreTicks(overrides: Partial<ChoreTicks> = {}): ChoreTicks {
  return { ticks: [choreTick()], ...overrides };
}

export function rewardGot(overrides: Partial<RewardGot> = {}): RewardGot {
  return { at: '2026-12-13T10:00:00Z', ...overrides };
}

export function rewardChoice(overrides: Partial<RewardChoice> = {}): RewardChoice {
  return { ...overrides };
}

export function redemption(overrides: Partial<Redemption> = {}): Redemption {
  return {
    id: 1,
    kind: 'buy',
    rewardId: 1,
    title: 'Pick the film',
    cost: 10,
    at: '2026-12-13T10:00:00Z',
    isRefunded: false,
    canUndo: false,
    undoUntil: null,
    ...overrides,
  };
}

export function redemptionResult(overrides: Partial<RedemptionResult> = {}): RedemptionResult {
  return { redemption: redemption(), starBalance: 2, ...overrides };
}

export function redemptionList(overrides: Partial<Redemptions> = {}): Redemptions {
  return { redemptions: [redemption()], ...overrides };
}

export function starRules(overrides: Partial<StarRules> = {}): StarRules {
  return { starsPerWeeklyJob: 2, starsPerMonthlyJob: 4, spinCost: 20, ...overrides };
}

export function starAdjust(overrides: Partial<StarAdjust> = {}): StarAdjust {
  return { amount: 1, note: 'Helped with the move', ...overrides };
}

export function starEntry(overrides: Partial<StarEntry> = {}): StarEntry {
  return {
    id: 1,
    kind: 'earn',
    amount: 1,
    personId: 1,
    source: 'Feed the cat',
    note: '',
    at: '2026-12-14T08:00:00Z',
    ...overrides,
  };
}

export function starLedger(overrides: Partial<StarLedger> = {}): StarLedger {
  return { entries: [starEntry()], ...overrides };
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
  return { count: 5, best: 8, label: '5 week streak', ...overrides };
}

export function goalMark(overrides: Partial<GoalMark> = {}): GoalMark {
  return {
    from: '2026-12-07',
    to: '2026-12-13',
    outcome: 'hit',
    label: 'Dec 7 to Dec 13',
    ...overrides,
  };
}

export function goalYearMark(overrides: Partial<GoalYearMark> = {}): GoalYearMark {
  return {
    from: '2026-12-07',
    to: '2026-12-13',
    mark: 'done',
    inStreak: true,
    isToday: false,
    ...overrides,
  };
}

export function goalLostStreak(overrides: Partial<GoalLostStreak> = {}): GoalLostStreak {
  return { count: 6, label: 'A 6 week streak ended', ...overrides };
}

export function goalYear(overrides: Partial<GoalYear> = {}): GoalYear {
  return {
    marks: [
      goalYearMark({ from: '2026-11-30', to: '2026-12-06', mark: 'streak_ended', inStreak: false }),
      goalYearMark(),
      goalYearMark({
        from: '2026-12-14',
        to: '2026-12-20',
        mark: 'not_yet',
        inStreak: false,
        isToday: true,
      }),
    ],
    doneCount: 1,
    missedCount: 1,
    skippedCount: 0,
    awayCount: 0,
    lostStreak: goalLostStreak(),
    ...overrides,
  };
}

export function goalCatchUp(overrides: Partial<GoalCatchUp> = {}): GoalCatchUp {
  return { shortMilli: 1000, needMilli: 4000, by: '2026-12-20', ...overrides };
}

export function goalRecord(overrides: Partial<GoalRecord> = {}): GoalRecord {
  return {
    marks: [
      goalMark({ from: '2026-11-30', to: '2026-12-06', label: 'Nov 30 to Dec 6' }),
      goalMark(),
    ],
    ...overrides,
  };
}

export function goalAsk(overrides: Partial<GoalAsk> = {}): GoalAsk {
  return {
    text: 'Add 8 books by Thu, Dec 31',
    textInWords: 'Keep reading to finish the year',
    short: '8 more by Thu, Dec 31',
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
    beside: 'of 12 books',
    ...overrides,
  };
}

/**
Amounts with no target: how far along, and nothing to reach.
*/
export function goalAmountsOpen(overrides: Partial<GoalAmounts> = {}): GoalAmounts {
  return { currentMilli: 4000, ...overrides };
}

export function goalTrackCan(overrides: Partial<GoalTrackCan> = {}): GoalTrackCan {
  return { canLog: true, logPersonIds: [1, 2], ...overrides };
}

/**
A parent's skip of one week of a goal.
*/
export function goalSkip(overrides: Partial<GoalSkip> = {}): GoalSkip {
  return {
    id: 5,
    goalId: 7,
    fromOn: '2026-12-21',
    toOn: '2026-12-27',
    kind: 'skip',
    reason: 'We were away',
    createdById: 1,
    createdAt: '2026-12-22T10:00:00Z',
    ...overrides,
  };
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

/**
A number of a goal that is no longer running, as the server reads it: the
chip it gives and no pace, running line or ask.
*/
function goalTrackStopped(
  chip: Pick<GoalTrack, 'health' | 'healthLabel' | 'tone'>,
  overrides: Partial<GoalTrack>,
): GoalTrack {
  const track = goalTrack({ ...chip, ...overrides });
  delete track.pace;
  delete track.running;
  delete track.ask;
  return track;
}

export function goalTrackReached(overrides: Partial<GoalTrack> = {}): GoalTrack {
  return goalTrackStopped(
    { health: 'on_track', healthLabel: 'Reached', tone: 'good' },
    { hasReachedTarget: true, ...overrides },
  );
}

export function goalTrackNotReached(overrides: Partial<GoalTrack> = {}): GoalTrack {
  return goalTrackStopped({ health: 'none', healthLabel: 'Not reached', tone: 'quiet' }, overrides);
}

export function goalTrackPutAway(overrides: Partial<GoalTrack> = {}): GoalTrack {
  return goalTrackStopped({ health: 'none', healthLabel: 'Put away', tone: 'quiet' }, overrides);
}

/**
A goal dropped or replaced: no chip at all.
*/
export function goalTrackDropped(overrides: Partial<GoalTrack> = {}): GoalTrack {
  return goalTrackStopped({ health: 'none', healthLabel: '', tone: 'quiet' }, overrides);
}

export function goalCan(overrides: Partial<GoalCan> = {}): GoalCan {
  return {
    canManage: true,
    canLogByHand: true,
    canSwitchToHand: false,
    canSkip: true,
    ...overrides,
  };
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
    createdAt: '2026-01-05T14:00:00Z',
    seriesId: 21,
    containerId: 2,
    containerPath: [goalContainerReference(), goalContainerReference({ id: 2, name: 'Read more' })],
    title: 'Read twelve books',
    shortTitle: 'Read books',
    isUnderPlus: false,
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
  return { personId: 1, name: 'Alex', role: 'owner', note: '', ...overrides };
}

export function goalNeighbor(overrides: Partial<GoalNeighbor> = {}): GoalNeighbor {
  return { id: 20, title: 'Read ten books', kind: 'repeat', ...overrides };
}

export function goalDetail(overrides: Partial<GoalDetail> = {}): GoalDetail {
  return {
    ...goal(),
    why: 'Evenings with a book beat evenings with a screen.',
    steps: [goalStep()],
    people: [goalPerson(), goalPerson({ personId: 2, role: 'support', note: 'Swaps books' })],
    skips: [],
    ...overrides,
  };
}

export function goalByGoal(overrides: Partial<GoalByGoal> = {}): GoalByGoal {
  return {
    paused: 0,
    gone: 0,
    done: 1,
    over: 0,
    behind: 1,
    push: 1,
    onTrack: 2,
    none: 0,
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
    paused: 0,
    gone: 0,
    byGoal: goalByGoal(),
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

export function goalPlusItem(overrides: Partial<GoalPlusItem> = {}): GoalPlusItem {
  return { goalId: 21, trackId: 1, title: 'Read books', valueMilli: 1000, ...overrides };
}

export function goalPlusList(overrides: Partial<GoalPlusList> = {}): GoalPlusList {
  return { items: [goalPlusItem()], ...overrides };
}

export function goalChoice(overrides: Partial<GoalChoice> = {}): GoalChoice {
  return { value: 'a1', label: 'Everyday', group: '', ...overrides };
}

export function goalSourceCheck(overrides: Partial<GoalSourceCheck> = {}): GoalSourceCheck {
  return { state: 'ok', detail: '', openLabel: '', openUrl: '', ...overrides };
}

/**
A goal that follows another module's number, read fine and not changed by hand.
*/
export function goalSourceState(overrides: Partial<GoalSourceState> = {}): GoalSourceState {
  return { offerKey: 'tracker.saving', module: 'tracker', state: 'ok', hand: 'none', ...overrides };
}

export function goalSeriesList(overrides: Partial<GoalSeriesList> = {}): GoalSeriesList {
  return { goals: [goalDetail()], isMoreForParents: false, ...overrides };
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
    key: 'account',
    label: 'Account',
    help: '',
    kind: 'one',
    isRequired: true,
    ...overrides,
  };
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
    question: '',
    sortOrder: 1,
    isPutAway: false,
    path: [goalContainerReference(), goalContainerReference({ id: 2, name: 'Read more' })],
    rollup: goalRollup(),
    ...overrides,
  };
}

export function goalContainerInput(
  overrides: Partial<GoalContainerInput> = {},
): GoalContainerInput {
  return { name: 'Read more', ...overrides };
}

export function goalContainerChange(
  overrides: Partial<GoalContainerChange> = {},
): GoalContainerChange {
  return { name: 'Read more', sortOrder: 0, ...overrides };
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
    canVoid: true,
    enteredAt: '2026-12-13T07:10:00Z',
    ...overrides,
  };
}

export function goalEntryLog(overrides: Partial<GoalEntryLog> = {}): GoalEntryLog {
  return { trackId: 11, valueMilli: 1000, ...overrides };
}

export function goalEntryList(overrides: Partial<GoalEntryList> = {}): GoalEntryList {
  return { entries: [goalEntry()], isMoreForParents: false, ...overrides };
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
November's check-in, nothing written yet.
*/
export function moneyCheckin(overrides: Partial<MoneyCheckin> = {}): MoneyCheckin {
  return {
    month: '2026-11',
    steps: ['goals', 'budget', 'savings', 'waiting'],
    notes: [],
    last: [],
    finished: false,
    readOnly: false,
    due: true,
    ...overrides,
  };
}

/**
What waits for a parent: six to approve, two with no category.
*/
export function moneyReview(overrides: Partial<MoneyReview> = {}): MoneyReview {
  return {
    unapproved: 6,
    uncategorized: 2,
    app: 'Budget app',
    link: 'https://budget.example/open',
    linkLabel: 'Open the budget',
    isMoreForParents: false,
    ...overrides,
  };
}

/**
Two weeks ahead: a bill, then a pay day.
*/
export function moneyAccounts(overrides: Partial<MoneyAccounts> = {}): MoneyAccounts {
  return {
    isMoreForParents: false,
    accounts: [
      {
        ref: 'a-checking',
        name: 'Checking',
        kind: 'checking',
        isOwed: false,
        onBudget: true,
        balanceCents: 500_000,
      },
      {
        ref: 'a-savings',
        name: 'Savings',
        kind: 'savings',
        isOwed: false,
        onBudget: true,
        balanceCents: 900_000,
      },
      {
        ref: 'a-card',
        name: 'Credit card',
        kind: 'credit_card',
        isOwed: true,
        onBudget: true,
        balanceCents: 64_000,
      },
    ],
    ...overrides,
  };
}

/**
The same accounts as a reader who is not a parent gets them: no balance, and a flag that more is kept.
*/
export function moneyAccountsHidden(): MoneyAccounts {
  const full = moneyAccounts();
  return {
    isMoreForParents: true,
    accounts: full.accounts.map((account) => ({
      ref: account.ref,
      name: account.name,
      kind: account.kind,
      isOwed: account.isOwed,
      onBudget: account.onBudget,
    })),
  };
}

export function moneyComing(overrides: Partial<MoneyComing> = {}): MoneyComing {
  return {
    until: '2026-12-27',
    isMoreForParents: false,
    items: [
      {
        id: 'a',
        payee: 'Water company',
        on: '2026-12-15',
        category: 'Bills',
        every: 'monthly',
        isIncome: false,
      },
      {
        id: 'b',
        payee: 'Pay day',
        on: '2026-12-18',
        category: '',
        every: 'twice_a_month',
        isIncome: true,
      },
    ],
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
    spending: [
      { day: 1, percent: 40, level: 2 },
      { day: 2, percent: 0, level: 0 },
      { day: 3, percent: 100, level: 4 },
    ],
    savings: [
      { month: '2026-11-01', ofHighest: 90, ofTarget: 38, neededOfTarget: 40 },
      { month: '2026-12-01', ofHighest: 100, ofTarget: 42, neededOfTarget: 46 },
    ],
    went: [
      { id: 'money.category.c-groceries', name: 'Groceries', percent: 70, lastMonthPercent: 64 },
      { id: 'money.category.c-eating', name: 'Eating out', percent: 30, lastMonthPercent: 36 },
    ],
    goals: [
      {
        id: 'money.category.c-camp',
        name: 'Summer camp',
        percent: 42,
        due: '2027-06-01',
        forecast: '2027-08-01',
        lateMonths: 2,
        addsPercent: 6,
        needsPercent: 8,
      },
    ],
    biggestDays: [
      {
        day: 3,
        percent: 100,
        categories: [{ id: 'money.category.c-groceries', name: 'Groceries' }],
      },
      { day: 1, percent: 40, categories: [{ id: 'money.category.c-eating', name: 'Eating out' }] },
    ],
    isMoreForParents: false,
    ...overrides,
  };
}

/**
Several limits together: Everyday, a little over half used.
*/
export function moneyGroup(overrides: Partial<MoneyGroup> = {}): MoneyGroup {
  return {
    id: 'money.group.g-everyday',
    name: 'Everyday',
    percent: 58,
    months: [moneyMonth({ month: '2026-11-01', percent: 95 }), moneyMonth({ percent: 58 })],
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
    quietMonths: 0,
    quiet: false,
    ...overrides,
  };
}

/**
What waits, as a reader who is not a parent is sent it: only the flag that more is kept.
*/
export function moneyReviewHidden(): MoneyReview {
  return { isMoreForParents: true };
}

/**
What is coming, as a reader who is not a parent is sent it.
*/
export function moneyComingHidden(): MoneyComing {
  return { until: '2026-12-27', isMoreForParents: true };
}

export function moneyComingItem(overrides: Partial<MoneyComingItem> = {}): MoneyComingItem {
  return {
    id: 'a',
    payee: 'Water company',
    on: '2026-12-15',
    category: 'Bills',
    every: 'monthly',
    isIncome: false,
    ...overrides,
  };
}

export function moneyCheckinNote(overrides: Partial<MoneyCheckinNote> = {}): MoneyCheckinNote {
  return { step: 'goals', body: 'On track', ...overrides };
}

/**
One month of in and out as a share, the way a reader without amounts is sent it.
*/
export function moneyFlowMonth(overrides: Partial<MoneyFlowMonth> = {}): MoneyFlowMonth {
  return {
    month: '2026-12-01',
    inOutPercent: 82,
    ...overrides,
  };
}

export function moneySpend(overrides: Partial<MoneySpend> = {}): MoneySpend {
  return { spentCents: 122_000, limitCents: 200_000, ...overrides };
}

export function moneySavings(overrides: Partial<MoneySavings> = {}): MoneySavings {
  return { month: '2026-12-01', ofHighest: 100, ...overrides };
}

/**
What the server sends Fi on their Money screen: a goal, spending money and
one family goal, as shares and words.
*/
export function moneyKid(overrides: Partial<MoneyKid> = {}): MoneyKid {
  return {
    goal: {
      name: 'My new bike',
      percent: 18,
      pace: 25,
      words: 'A little behind',
      doneBy: '2027-07-01',
      climb: [
        { month: '2026-07-01', percent: 0 },
        { month: '2026-08-01', percent: 4 },
        { month: '2026-09-01', percent: 9 },
        { month: '2026-10-01', percent: 14 },
        { month: '2026-11-01', percent: 16 },
        { month: '2026-12-01', percent: 18 },
      ],
      streak: 3,
      lastSix: [false, false, false, true, true, true],
    },
    spending: {
      left: 12,
      words: 'Nearly gone',
      buysThisWeek: 4,
      buysByDay: [1, 1, 0, 2, 0, 0, 0],
      keptByMonth: [
        { month: '2026-10-01', percent: 15 },
        { month: '2026-11-01', percent: 8 },
      ],
    },
    family: [
      { id: 'money.category.c-trip', name: 'Family trip', percent: 40, words: 'Getting there' },
    ],
    gone: 45,
    daysLeft: 17,
    ...overrides,
  };
}

export function sounds(overrides: Partial<Sounds> = {}): Sounds {
  return {
    muted: false,
    quietHours: { enabled: true, start: '21:00', end: '07:00' },
    quietNow: false,
    calendars: [
      { feedId: 1, name: 'Family', chime: true, minutesBefore: 10 },
      { feedId: 2, name: 'Jo', chime: false, minutesBefore: 5 },
    ],
    ...overrides,
  };
}

/**
What a planned day still needs from the store: nothing.
*/
export function mealToBuy(overrides: Partial<MealToBuy> = {}): MealToBuy {
  return { count: 0, ...overrides };
}

/**
One thing to do ahead of a dinner.
*/
export function mealPlanPrep(overrides: Partial<MealPlanPrep> = {}): MealPlanPrep {
  return {
    id: 1,
    text: 'Start',
    doOn: '2026-12-14',
    canTick: true,
    // As the server sends it: only a ticked step can be taken back.
    canUntick: overrides.doneAt !== undefined,
    ...overrides,
  };
}

/**
One day of the plan, a dinner from a recipe on Monday 14 December: Jo cooks it
at 6:30 PM, 45 minutes of work, nothing to buy. Pass `planned: false` for a
day with none.
*/
export function mealPlanDay(overrides: Partial<MealPlanDay> = {}): MealPlanDay {
  return {
    date: '2026-12-14',
    planned: true,
    title: 'Pasta bake',
    recipeId: 1,
    cookPersonId: 2,
    serveTime: '18:30',
    servings: 4,
    totalMin: 45,
    toBuy: mealToBuy(),
    prep: [],
    ...overrides,
  };
}

/**
A day nobody has planned: only the date, what to buy and the prep, as the server sends it.
*/
export function mealUnplannedDay(date: string): MealPlanDay {
  return { date, planned: false, toBuy: mealToBuy(), prep: [] };
}

/**
The plan: one day, or the days given.
*/
export function mealPlan(overrides: Partial<MealPlan> = {}): MealPlan {
  return { days: [mealPlanDay()], ...overrides };
}

/**
What copying a week answers: the days, and the ones it filled.
*/
export function mealPlanCopy(overrides: Partial<MealPlanCopy> = {}): MealPlanCopy {
  return { days: [mealPlanDay()], copiedDays: ['2026-12-14'], ...overrides };
}

/**
A recipe as the list and the picker read it.
*/
export function mealRecipeSummary(overrides: Partial<MealRecipeSummary> = {}): MealRecipeSummary {
  return {
    id: 1,
    title: 'Pasta bake',
    cookPersonId: 2,
    prepMin: 15,
    cookMin: 30,
    servings: 4,
    note: '',
    description: '',
    prepCount: 0,
    ...overrides,
  };
}

/**
One ingredient the recipe parsed: a name, an amount and a unit.
*/
export function mealIngredient(overrides: Partial<MealIngredient> = {}): MealIngredient {
  return { id: 1, name: 'penne', text: '', quantity: '2', unit: 'cups', note: '', ...overrides };
}

/**
An ingredient Mealie never parsed: the line as written, no amount, an empty unit.
*/
export function mealUnparsedIngredient(overrides: Partial<MealIngredient> = {}): MealIngredient {
  return {
    id: 1,
    name: '1 lb pizza dough',
    text: '1 lb pizza dough',
    unit: '',
    note: '',
    ...overrides,
  };
}

/**
One step of a recipe, using no ingredients.
*/
export function mealStep(overrides: Partial<MealStep> = {}): MealStep {
  return { id: 1, text: 'Boil the pasta.', uses: [], ...overrides };
}

/**
A recipe in full, as GET /meals/recipes/{id} sends it.
*/
export function mealRecipe(overrides: Partial<MealRecipe> = {}): MealRecipe {
  return {
    ...mealRecipeSummary(),
    baseServings: 4,
    ingredients: [mealIngredient()],
    steps: [mealStep()],
    prep: [],
    ...overrides,
  };
}

/**
The recipes that are not archived.
*/
export function mealRecipeList(overrides: Partial<MealRecipeList> = {}): MealRecipeList {
  return { recipes: [mealRecipeSummary()], ...overrides };
}

/**
One thing on the grocery list, open, that the reader may not take off.
*/
export function mealGroceryItem(overrides: Partial<MealGroceryItem> = {}): MealGroceryItem {
  return {
    id: 1,
    name: 'Milk',
    unit: '',
    store: '',
    note: '',
    isGot: false,
    canRemove: false,
    ...overrides,
  };
}

/**
The grocery list's summary: the Meals kind, with amounts, notes, stores and days.
*/
const grocerySummary = listSummary({
  id: 7,
  name: 'Groceries',
  kind: 'meals.groceries',
  fields: ['amount', 'note', 'label', 'day'],
  labelName: 'Store',
  isOnPlus: false,
  hasPage: false,
});

/**
The reader's lists with the grocery list among them, or without it when
`items` is null (a parent hid it from them).
*/
export function groceryLists(items: readonly ListItem[] | null = [groceryItem()]): ListSummaries {
  return {
    lists:
      items === null
        ? []
        : [{ ...grocerySummary, left: items.filter((item) => !item.isDone).length }],
  };
}

/**
The grocery list as GET /lists/{id} answers: one item, or the ones given.
*/
export function groceryList(items: readonly ListItem[] = [groceryItem()]): ListDetail {
  return listDetail({ ...grocerySummary, items: [...items] });
}

/**
One row of the grocery list: milk, open, not this reader's to remove.
*/
export function groceryItem(overrides: Partial<ListItem> = {}): ListItem {
  return listItem({ name: 'Milk', ...overrides });
}

/**
What clearing a list's ticked rows answers: how many went.
*/
export function listsCleared(removed = 1): ListsCleared {
  return { removed };
}

/**
One thing in the house: a frozen lasagna, two left.
*/
export function mealStockItem(overrides: Partial<MealStockItem> = {}): MealStockItem {
  return { id: 1, name: 'Lasagna', place: 'Freezer', count: 2, isMeal: true, ...overrides };
}

/**
What is in the house: one thing, or the ones given.
*/
export function mealStockList(items: readonly MealStockItem[] = [mealStockItem()]): MealStockList {
  return { items: [...items] };
}

// ── Movies ──────────────────────────────────────────

/**
A film for everyone with a poster, at home.
*/
function film(overrides: Partial<Film> = {}): Film {
  return {
    id: 101,
    title: 'The Night Kite',
    releaseDate: '2019-06-14',
    runtimeMin: 92,
    age: 'everyone',
    certification: 'G',
    posterVersion: 'a1b2c3',
    state: 'home',
    canAnswer: false,
    canRetry: false,
    isFriday: false,
    ...overrides,
  };
}

/**
A film with its few plain lines.
*/
export function filmDetail(overrides: Partial<FilmDetail> = {}): FilmDetail {
  return {
    ...film(),
    overview: 'A girl and her kite chase the weather over the hills.',
    ...overrides,
  };
}

/**
One of Seerr's users, not yet mapped to a person.
*/
export function seerrUser(overrides: Partial<SeerrUser> = {}): SeerrUser {
  return { id: 11, name: 'Living room', ...overrides };
}

/**
One light, on, in the kitchen, that anyone at the wall may switch.
*/
export function houseLight(overrides: Partial<HouseLight> = {}): HouseLight {
  return {
    id: 'light.kitchen_ceiling',
    name: 'Ceiling',
    room: 'Kitchen',
    roomId: 'kitchen',
    isOn: true,
    needsPin: false,
    ...overrides,
  };
}

/**
A scene anyone may run.
*/
export function houseScene(overrides: Partial<HouseScene> = {}): HouseScene {
  return { id: 'scene.movie', name: 'Movie night', needsPin: false, ...overrides };
}

/**
A speaker that is playing a track.
*/
export function houseSpeaker(overrides: Partial<HouseSpeaker> = {}): HouseSpeaker {
  return {
    id: 'media_player.living_room',
    name: 'Living room speaker',
    room: 'Living room',
    isPlaying: true,
    track: 'Jingle Bell Rock',
    artist: 'Bobby Helms',
    volume: 40,
    needsPin: false,
    ...overrides,
  };
}

/**
A door, locked, that asks for a parent's PIN.
*/
export function houseDoor(overrides: Partial<HouseDoor> = {}): HouseDoor {
  return {
    id: 'lock.front_door',
    name: 'Front door',
    isLocked: true,
    needsPin: true,
    ...overrides,
  };
}

/**
A plug in the kitchen, on, that asks for a parent's PIN.
*/
export function houseSwitch(overrides: Partial<HouseSwitch> = {}): HouseSwitch {
  return {
    id: 'switch.coffee_plug',
    name: 'Coffee plug',
    room: 'Kitchen',
    roomId: 'kitchen',
    isOn: true,
    needsPin: true,
    ...overrides,
  };
}

/**
A temperature reading in the kitchen.
*/
export function houseSensor(overrides: Partial<HouseSensor> = {}): HouseSensor {
  return {
    id: 'sensor.kitchen_temperature',
    name: 'Kitchen temperature',
    room: 'Kitchen',
    roomId: 'kitchen',
    what: 'temperature',
    value: '70.2',
    unit: '°F',
    ...overrides,
  };
}

/**
A yes or no sensor, the motion sensor of the kitchen, that says yes.
*/
export function houseContact(overrides: Partial<HouseSensor> = {}): HouseSensor {
  return {
    id: 'binary_sensor.kitchen_motion',
    name: 'Kitchen motion',
    room: 'Kitchen',
    roomId: 'kitchen',
    what: 'motion',
    isOn: true,
    ...overrides,
  };
}

/**
An object without the keys set to undefined, as the server omits a null.
*/
function withoutUndefined<T extends object>(given: { [K in keyof T]?: T[K] | undefined }): T {
  return Object.fromEntries(Object.entries(given).filter(([, value]) => value !== undefined)) as T;
}

/**
The link token as Admin reads it: made by Alex, used this morning.
*/
function houseLinkToken(
  overrides: { [K in keyof HouseLinkToken]?: HouseLinkToken[K] | undefined } = {},
): HouseLinkToken {
  return withoutUndefined({
    createdAt: '2026-12-28T15:00:00Z',
    createdBy: 'Alex',
    lastUsedAt: '2027-01-02T09:14:00Z',
    ...overrides,
  });
}

/**
The answer to making a token, with an obviously made-up secret.
*/
export function houseLinkTokenMade(
  overrides: Partial<HouseLinkTokenMade> = {},
): HouseLinkTokenMade {
  return {
    token: houseLinkToken({ createdAt: '2027-01-02T09:12:00Z', lastUsedAt: undefined }),
    secret: 'hd_link_EXAMPLE_0000_FAKE',
    ...overrides,
  };
}

/**
The Home Assistant link as Admin reads it: a token made and a link open since
a moment ago, from a made-up address. Override for the other states.
*/
export function houseLinkStatus(
  overrides: { [K in keyof HouseLinkStatus]?: HouseLinkStatus[K] | undefined } = {},
): HouseLinkStatus {
  return withoutUndefined({
    hasToken: true,
    token: houseLinkToken(),
    linked: true,
    connectedSince: '2027-01-02T09:14:00Z',
    address: '192.0.2.10',
    integrationVersion: '1.0.0',
    homeAssistantVersion: '2026.12.3',
    things: 48,
    ...overrides,
  });
}

/**
A connected house: one lit kitchen, one scene, one speaker, one door, the
garage shut, the heat at 68, nothing waiting. Pass `isConnected: false` for
a house with no Home Assistant, as the server sends it: empty lists.
*/
export function house(overrides: Partial<House> = {}): House {
  return {
    isConnected: true,
    lights: [
      houseLight(),
      houseLight({ id: 'light.kitchen_island', name: 'Island', isOn: false }),
      houseLight({
        id: 'light.porch',
        name: 'Porch',
        room: 'Porch',
        roomId: 'porch',
        isOn: false,
      }),
    ],
    scenes: [houseScene(), houseScene({ id: 'scene.bedtime', name: 'Bedtime', needsPin: true })],
    speakers: [houseSpeaker()],
    cameras: [{ id: 'camera.driveway', name: 'Driveway' }],
    vacuums: [],
    switches: [],
    sensors: [],
    signals: {
      doors: [houseDoor()],
      garage: { id: 'cover.garage', isOpen: false, needsPin: true },
      thermostat: {
        id: 'climate.house',
        current: 67,
        target: 68,
        min: 50,
        max: 90,
        needsPin: true,
      },
      lightsLeftOn: 0,
    },
    laundry: { isWasherWaiting: false, isDryerRunning: false },
    bins: { areOut: false },
    isMoreForParents: false,
    ...overrides,
  };
}

/**
A light in the kitchen, as the Admin list has it: it does not ask for a PIN.
*/
export function houseThing(overrides: Partial<HouseThing> = {}): HouseThing {
  return {
    id: 'light.kitchen_ceiling',
    name: 'Ceiling',
    kind: 'light',
    room: 'Kitchen',
    needsPin: false,
    isGone: false,
    ...overrides,
  };
}

/**
One answer of GET /outputs/read: a limit's share used this month, with the
months before it, oldest first.
*/
export function outputAnswer(overrides: Partial<OutputAnswer> = {}): OutputAnswer {
  return {
    key: 'money.category.c-eating',
    standing: 'ok',
    name: 'Eating out budget',
    unit: { kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 },
    valueMilli: 132_000,
    words: 'Limit reached',
    status: { tone: 'alert', words: 'Behind' },
    months: [
      { month: '2026-10-01', valueMilli: 80_000 },
      { month: '2026-11-01', valueMilli: 115_000 },
      { month: '2026-12-01', valueMilli: 132_000 },
    ],
    detail: '',
    ...overrides,
  };
}

/**
Money's share of each budget category, as GET /outputs offers it: one
category picked, Groceries a limit and Camp fund a pot.
*/
export function moneyShare(overrides: Partial<Output> = {}): Output {
  return {
    key: 'money.share',
    module: 'money',
    label: 'Share',
    blurb: '',
    kind: 'number',
    for: ['household'],
    isParentsOnly: false,
    fields: [
      {
        key: 'category',
        label: 'Category',
        help: '',
        kind: 'one',
        isRequired: true,
        choices: [
          { value: 'c-groceries', label: 'Groceries budget', group: '', tag: 'limit' },
          { value: 'c-camp', label: 'Camp fund', group: '', tag: 'pot' },
        ],
      },
    ],
    unit: { kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 },
    shape: 'level',
    windows: [],
    isByDay: false,
    ...overrides,
  };
}

/**
A connected house: one lit kitchen, one scene, one speaker, one door, the
garage shut, the heat at 68, nothing waiting. Pass `isConnected: false` for
a house with no Home Assistant, as the server sends it: empty lists.
*/
export function houseCamera(overrides: Partial<HouseCamera> = {}): HouseCamera {
  return { id: 'camera.driveway', name: 'Driveway', ...overrides };
}

/**
The front door shut and no light left on: no garage or thermostat unless the test adds one.
*/
export function houseSignals(overrides: Partial<HouseSignals> = {}): HouseSignals {
  return { doors: [houseDoor()], lightsLeftOn: 0, ...overrides };
}

export function houseVacuum(overrides: Partial<HouseVacuum> = {}): HouseVacuum {
  return {
    id: 'vacuum.robot',
    name: 'Robot vacuum',
    state: 'docked',
    batteryPercent: 80,
    needsPin: false,
    hasMap: false,
    ...overrides,
  };
}

export function houseVacuumRoomChoice(
  overrides: Partial<HouseVacuumRoomChoice> = {},
): HouseVacuumRoomChoice {
  return { id: 'kitchen', name: 'Kitchen', isCleaned: false, ...overrides };
}

export function houseVacuumMapChoice(
  overrides: Partial<HouseVacuumMapChoice> = {},
): HouseVacuumMapChoice {
  return { id: 'camera.vacuum', name: 'Vacuum map', isMap: false, ...overrides };
}

export function houseVacuumRooms(overrides: Partial<HouseVacuumRooms> = {}): HouseVacuumRooms {
  return { canCleanRooms: true, rooms: [], cameras: [], ...overrides };
}

export function houseThermostat(overrides: Partial<HouseThermostat> = {}): HouseThermostat {
  return {
    id: 'climate.house',
    current: 67,
    target: 68,
    min: 50,
    max: 90,
    needsPin: true,
    ...overrides,
  };
}

export function houseLaundry(overrides: Partial<HouseLaundry> = {}): HouseLaundry {
  return { isWasherWaiting: false, isDryerRunning: false, ...overrides };
}

export function houseGarage(overrides: Partial<HouseGarage> = {}): HouseGarage {
  return { id: 'cover.garage', isOpen: false, needsPin: true, ...overrides };
}

export function houseBins(overrides: Partial<HouseBins> = {}): HouseBins {
  return { areOut: false, ...overrides };
}

/**
A standing notice from chores, raised on the morning of the 14th.
*/
export function notice(overrides: Partial<Notice> = {}): Notice {
  return {
    id: 1,
    type: 'chores.due',
    module: 'chores',
    subject: '',
    kind: 'standing',
    level: 'attention',
    title: 'Jobs to do',
    detail: '',
    count: 1,
    createdAt: '2026-12-14T08:00:00Z',
    ...overrides,
  };
}

export function fitnessStrengthList(
  overrides: Partial<FitnessStrengthList> = {},
): FitnessStrengthList {
  return { lifts: [], isKept: false, ...overrides };
}

/**
A week with nobody's workouts in it yet.
*/
export function fitnessWeek(overrides: Partial<FitnessWeek> = {}): FitnessWeek {
  return { weekOf: '2026-12-14', people: [], isKept: false, ...overrides };
}

export function madeBoard(overrides: Partial<MadeBoard> = {}): MadeBoard {
  return { key: 'garage', name: 'Garage', madeAt: '2026-12-20T10:00:00Z', ...overrides };
}

/**
A template that comes with the app: a few tasks and a dinner, on a day.
*/
export function projectTemplate(overrides: Partial<ProjectTemplate> = {}): ProjectTemplate {
  return {
    id: 1,
    name: 'Hosting friends',
    blurb: 'Clean, shop and cook for guests',
    dayLabel: 'On',
    isSaved: false,
    rows: 8,
    lists: 1,
    hasDinner: true,
    ...overrides,
  };
}

/**
A saved template as GET /projects/templates/{id} answers: its tasks list and
the tiles it keeps.
*/
export function projectTemplateDetail(
  overrides: Partial<ProjectTemplateDetail> = {},
): ProjectTemplateDetail {
  return {
    template: projectTemplate({ id: 7, name: 'Movie night', isSaved: true }),
    lists: [{ id: 30, isTasks: true, usesPrice: false, rows: [] }],
    tiles: [templateTile({ fromProject: ['listId'], listAt: 0 })],
    ...overrides,
  };
}

/**
A tile a saved template keeps, across the wall, with nothing taken from the
old project.
*/
export function templateTile(overrides: Partial<TemplateTile> = {}): TemplateTile {
  return { widget: 'lists.list', size: '6x3', ...overrides };
}

/**
A project going, with its board and its tasks list.
*/
export function project(overrides: Partial<Project> = {}): Project {
  return {
    id: 1,
    name: 'Hosting friends',
    day: '2026-12-19',
    dayLabel: 'On',
    personIds: [],
    templateId: 1,
    boardKey: 'hosting-friends',
    lists: [projectList()],
    state: 'going',
    isForEveryone: true,
    ...overrides,
  };
}

/**
A contact coming to a project.
*/
export function projectGuest(overrides: Partial<ProjectGuest> = {}): ProjectGuest {
  return { contactId: 11, name: 'Grandma Rose', ...overrides };
}

/**
A project's tasks list.
*/
export function projectList(overrides: Partial<ProjectList> = {}): ProjectList {
  return { listId: 9, name: 'Hosting friends', isTasks: true, ...overrides };
}

/**
A list a parent put away from a project.
*/
export function projectListAway(overrides: Partial<ProjectListAway> = {}): ProjectListAway {
  return { listId: 15, name: 'Snacks', ...overrides };
}

export function projectChanged(overrides: Partial<ProjectChanged> = {}): ProjectChanged {
  return { project: project(), rowsMoved: 0, ...overrides };
}

export function moduleSettings(overrides: Partial<ModuleSettings> = {}): ModuleSettings {
  return { settings: {}, ...overrides };
}

export function plusAction(overrides: Partial<PlusAction> = {}): PlusAction {
  return { id: 'me.todo', on: true, ...overrides };
}

/**
Everyday and Christmas, with Everyday drawn because the dates decide.
*/
export function themes(overrides: Partial<Themes> = {}): Themes {
  return {
    active: 'everyday',
    shown: '',
    themes: [theme(), theme({ key: 'christmas' })],
    ...overrides,
  };
}

/**
A clear afternoon, with no hours or days ahead.
*/
export function weather(overrides: Partial<Weather> = {}): Weather {
  return {
    connected: true,
    observedAt: NOW,
    tempF: 41,
    feelsF: 37,
    sky: 'sun',
    summary: 'Clear',
    highF: 45,
    lowF: 30,
    windMph: 6,
    humidityPct: 55,
    rainPct: 0,
    hours: [],
    days: [],
    ...overrides,
  };
}

export function theme(overrides: Partial<Theme> = {}): Theme {
  return { key: 'everyday', isCustom: false, ...overrides };
}

/**
Whether the house is away: home.
*/
export function away(overrides: Partial<Away> = {}): Away {
  return { away: false, ...overrides };
}

/**
A tile on a board: its id, widget and size, nothing more.
*/
export function boardItem(overrides: Partial<BoardItem> = {}): BoardItem {
  return { id: 'tile-1', widget: 'numbers.number', size: '1x1', ...overrides };
}

/**
Where a calendar event came from: one feed.
*/
export function calendarEventSource(
  overrides: Partial<CalendarEventSource> = {},
): CalendarEventSource {
  return { feedId: 1, feedName: 'Family', ...overrides };
}

/**
An output another module offers a tile: miles run, a total by week.
*/
export function offeredOutput(overrides: Partial<Output> = {}): Output {
  return {
    key: 'running.miles',
    module: 'running',
    label: 'Miles run',
    blurb: '',
    kind: 'number',
    for: ['people'],
    isParentsOnly: false,
    fields: [],
    unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 }),
    shape: 'total',
    windows: ['week'],
    isByDay: false,
    ...overrides,
  };
}

/**
What a tile asks of an output: its key, nothing more.
*/
export function outputAsk(overrides: Partial<OutputAsk> = {}): OutputAsk {
  return { key: 'running.miles', ...overrides };
}

/**
One field an output asks for: pick one.
*/
export function outputField(overrides: Partial<OutputField> = {}): OutputField {
  return {
    key: 'category',
    label: 'Category',
    help: '',
    kind: 'one',
    isRequired: true,
    choices: [],
    ...overrides,
  };
}

/**
One month of an output's history.
*/
export function outputMonth(overrides: Partial<OutputMonth> = {}): OutputMonth {
  return { month: '2026-12-01', valueMilli: 0, ...overrides };
}

/**
An output's standing, in a tone and words.
*/
export function outputStatus(overrides: Partial<OutputStatus> = {}): OutputStatus {
  return { tone: 'calm', words: 'On track', ...overrides };
}

/**
Phone notices: on, this phone not yet asked.
*/
export function push(overrides: Partial<Push> = {}): Push {
  return { enabled: true, thisPhone: pushThisPhone(), ...overrides };
}

/**
Whether this phone is told: not yet.
*/
export function pushThisPhone(overrides: Partial<PushThisPhone> = {}): PushThisPhone {
  return { subscribed: false, ...overrides };
}

/**
Sunrise and sunset today.
*/
export function sun(overrides: Partial<Sun> = {}): Sun {
  return {
    configured: true,
    sunrise: '2026-12-14T07:15:00-06:00',
    sunset: '2026-12-14T17:20:00-06:00',
    ...overrides,
  };
}

const shades = (color: string) => Array.from({ length: 10 }, () => color);

export function themeBanner(overrides: Partial<ThemeBanner> = {}): ThemeBanner {
  return { fill: shades('#b22222'), greeting: 'Merry Christmas', ...overrides };
}

export function themeLook(overrides: Partial<ThemeLook> = {}): ThemeLook {
  return {
    ground: '#fbf7ef',
    primary: shades('#1f2a44'),
    accent: shades('#c8553d'),
    active: shades('#2a9d8f'),
    decoration: 'none',
    ...overrides,
  };
}

/**
A goal that leans on what a parent is about to switch off or hide.
*/
export function goalUse(overrides: Partial<GoalUse> = {}): GoalUse {
  return { id: 1, title: 'Save for a bike', ...overrides };
}

/**
A parent's phone that takes notices.
*/
export function pushPhone(overrides: Partial<PushPhone> = {}): PushPhone {
  return {
    id: 1,
    personId: 1,
    person: 'Alex',
    deviceId: 4,
    device: 'Red phone',
    service: 'apple',
    needsTurningOnAgain: false,
    createdAt: '2026-12-20T10:00:00Z',
    updatedAt: '2026-12-20T10:00:00Z',
    ...overrides,
  };
}

/**
Phone notices on, with nothing missing, no phones and no kinds.
*/
export function pushPhones(overrides: Partial<PushPhones> = {}): PushPhones {
  return { enabled: true, missing: [], phones: [], types: [], ...overrides };
}

export function pushType(overrides: Partial<PushType> = {}): PushType {
  return {
    type: 'calendar.leave',
    module: 'calendar',
    line: 'Time to leave',
    phone: true,
    ...overrides,
  };
}

/**
What leans on a module or a thing: nothing, unless the test adds it.
*/
export function uses(overrides: Partial<Uses> = {}): Uses {
  return { goals: [], hiddenGoals: 0, tiles: 0, ...overrides };
}

export function visibility(overrides: Partial<Visibility> = {}): Visibility {
  return { things: [visibleThing()], rules: [], ...overrides };
}

/**
A rule that keeps a thing to the parents, not locked.
*/
export function visibilityRule(overrides: Partial<VisibilityRule> = {}): VisibilityRule {
  return {
    thing: 'calendar.feed.2',
    audience: 'parents',
    personIds: [],
    isLocked: false,
    ...overrides,
  };
}

/**
A calendar feed open to everyone by its own default, shown to the parents.
*/
export function visibleThing(overrides: Partial<VisibleThing> = {}): VisibleThing {
  return {
    id: 'calendar.feed.2',
    name: 'Work',
    module: 'calendar',
    isOpen: true,
    effective: visibilityAudience(),
    ...overrides,
  };
}

function visibilityAudience(overrides: Partial<VisibilityAudience> = {}): VisibilityAudience {
  return { audience: 'parents', personIds: [], ...overrides };
}

/**
One person's coming sessions.
*/
export function fitnessComing(overrides: Partial<FitnessComing> = {}): FitnessComing {
  return { personId: 1, sessions: [], ...overrides };
}

/**
One exercise of a plan.
*/
export function fitnessExercise(overrides: Partial<FitnessExercise> = {}): FitnessExercise {
  return { name: 'Squat', sets: 3, tenths: 1350, ...overrides };
}

/**
One lift of a workout and its sets.
*/
export function fitnessLift(overrides: Partial<FitnessLift> = {}): FitnessLift {
  return { name: 'Squat', sets: [], ...overrides };
}

/**
The next session for one person: a run.
*/
export function fitnessNext(overrides: Partial<FitnessNext> = {}): FitnessNext {
  return { personId: 1, day: '2026-12-14', kind: 'run', isPlanned: true, lifts: [], ...overrides };
}

/**
One lift of the next session.
*/
export function fitnessNextLift(overrides: Partial<FitnessNextLift> = {}): FitnessNextLift {
  return {
    exercise: 'Squat',
    sets: 3,
    tenths: 1350,
    stepTenths: 50,
    isAsPlanned: true,
    warmups: 0,
    ...overrides,
  };
}

/**
The plates for a weight.
*/
export function fitnessPlates(overrides: Partial<FitnessPlates> = {}): FitnessPlates {
  return {
    weightUnit: 'lb',
    tenths: 1350,
    barTenth: 450,
    platesPerSideHundredths: [],
    ...overrides,
  };
}

/**
Best weight lifted on one day.
*/
export function fitnessRecent(overrides: Partial<FitnessRecent> = {}): FitnessRecent {
  return { day: '2026-12-14', topTenths: 1350, ...overrides };
}

/**
A regular session: a run.
*/
export function fitnessRegular(overrides: Partial<FitnessRegular> = {}): FitnessRegular {
  return { id: 1, personId: 1, name: 'Easy run', kind: 'run', lifts: [], ...overrides };
}

/**
The regular sessions, none yet.
*/
export function fitnessRegulars(overrides: Partial<FitnessRegulars> = {}): FitnessRegulars {
  return { regulars: [], isKept: true, ...overrides };
}

/**
One set of a lift.
*/
export function fitnessSet(overrides: Partial<FitnessSet> = {}): FitnessSet {
  return { tenths: 1350, ...overrides };
}

/**
Someone who leaves the house early today.
*/
export function leaveTime(overrides: Partial<LeaveTime> = {}): LeaveTime {
  return { personId: 1, start: '2026-12-14T09:00:00-06:00', title: 'School', ...overrides };
}

/**
One thing on tomorrow's plan, with a time.
*/
export function planItem(overrides: Partial<PlanItem> = {}): PlanItem {
  return {
    kind: 'event',
    start: '2026-12-15T14:00:00Z',
    timeLabel: '8:00',
    isAllDay: false,
    title: 'School run',
    personIds: [1],
    ...overrides,
  };
}

/**
Tomorrow, with nothing planned unless a test names it.
*/
export function tomorrowPlan(overrides: Partial<TomorrowPlan> = {}): TomorrowPlan {
  return { date: '2026-12-15', items: [], more: 0, ...overrides };
}

/**
A page of films from one shelf, kept from no earlier read.
*/
export function filmList(overrides: Partial<FilmList> = {}): FilmList {
  return { films: [], kept: false, ...overrides };
}

/**
Christmas Friday, with no film picked yet.
*/
export function friday(overrides: Partial<Friday> = {}): Friday {
  return { on: '2026-12-25', isPicked: false, ...overrides };
}

/**
Live quotes from a connected service, with none listed unless a test names them.
*/
export function stockQuotes(overrides: Partial<StockQuotes> = {}): StockQuotes {
  return { connected: true, quotes: [], stale: false, ...overrides };
}

/**
Live headlines from the local paper, with none listed unless a test names them.
*/
export function newsHeadlines(overrides: Partial<NewsHeadlines> = {}): NewsHeadlines {
  return { connected: true, source: 'local', headlines: [], stale: false, ...overrides };
}

/**
One thing the server says about the days of a number.
*/
export function outputFact(overrides: Partial<OutputFact> = {}): OutputFact {
  return { label: 'weekday', words: 'Most on Mondays', ...overrides };
}

/**
Where a row of a day leads: a calendar event.
*/
export function dayLink(overrides: Partial<DayLink> = {}): DayLink {
  return { module: 'calendar', id: 'dentist', ...overrides };
}

/**
Where a line of a person's log leads: a goal.
*/
export function personLogLink(overrides: Partial<PersonLogLink> = {}): PersonLogLink {
  return { module: 'goals', id: '7', ...overrides };
}

/**
The answer to marking a person's log seen.
*/
export function personLogSeen(overrides: Partial<PersonLogSeen> = {}): PersonLogSeen {
  return { seenAt: '2026-12-10T20:00:00Z', ...overrides };
}

/**
One day of the month's spending: the first, the busiest level.
*/
export function moneyDay(overrides: Partial<MoneyDay> = {}): MoneyDay {
  return { day: 1, percent: 100, level: 4, ...overrides };
}

/**
What the home server heard of a spoken sentence.
*/
export function voiceListened(overrides: Partial<VoiceListened> = {}): VoiceListened {
  return { heard: 'add milk', ...overrides };
}

/**
A sentence placed as things to add: nothing yet, placed by the rules.
*/
export function voiceProposal(overrides: Partial<VoiceProposal> = {}): VoiceProposal {
  return { items: [], unclear: [], placedBy: 'rules', ...overrides };
}

/**
One thing to add from a sentence: milk on the groceries, sure of it.
*/
export function voiceItem(overrides: Partial<VoiceItem> = {}): VoiceItem {
  return {
    kind: 'grocery',
    summary: 'Add milk to the groceries',
    fields: { name: 'milk' },
    isSure: true,
    ...overrides,
  };
}

/**
A name the reader guessed from what was heard.
*/
export function voiceGuess(overrides: Partial<VoiceGuess> = {}): VoiceGuess {
  return { field: 'personId', heard: 'wrenn', name: 'Wren', ...overrides };
}

/**
A tile shown only while a number says so: any answer, closed up while off.
*/
export function showWhen(overrides: Partial<ShowWhen> = {}): ShowWhen {
  return { ask: outputAsk(), test: 'any', whileOff: 'closeUp', ...overrides };
}

/**
What the server says of a tile shown by a number: shown.
*/
export function shownState(overrides: Partial<ShownState> = {}): ShownState {
  return { state: 'shown', ...overrides };
}

/**
Who may read a number: the whole family and the wall.
*/
export function outputReaders(overrides: Partial<OutputReaders> = {}): OutputReaders {
  return { personIds: [1, 2, 3, 4], wall: true, ...overrides };
}

/**
One row of a list a parent made: open, and not this reader's to remove.
*/
export function listItem(overrides: Partial<ListItem> = {}): ListItem {
  return {
    id: 1,
    name: 'Paper towels',
    isDone: false,
    canTick: true,
    canRemove: false,
    ...overrides,
  };
}

/**
A list a parent made, as GET /lists names it: plain rows, anyone adds, on the plus and with a page.
*/
export function listSummary(overrides: Partial<ListSummary> = {}): ListSummary {
  return {
    id: 4,
    name: 'Household',
    kind: 'lists.plain',
    fields: [],
    ticks: true,
    canAdd: true,
    left: 0,
    isOnPlus: true,
    hasPage: true,
    canEdit: false,
    ...overrides,
  };
}

/**
One list and its rows, as GET /lists/{id} answers.
*/
/**
A priced list's totals: $120.00 still to buy and $24.50 bought.
*/
export function listTotals(overrides: Partial<ListTotals> = {}): ListTotals {
  return { openCents: 12_000, doneCents: 2450, ...overrides };
}

export function listDetail(overrides: Partial<ListDetail> = {}): ListDetail {
  const items = overrides.items ?? [listItem()];
  return {
    ...listSummary({ left: items.filter((item) => !item.isDone).length }),
    ...overrides,
    items,
  };
}

/**
A birthday on June 12, with no year known.
*/
export function peopleDate(overrides: Partial<PeopleDate> = {}): PeopleDate {
  return { id: 1, kind: 'birthday', month: 6, day: 12, ...overrides };
}

/**
A contact's soonest date: a birthday a week away.
*/
export function peopleNextDate(overrides: Partial<PeopleNextDate> = {}): PeopleNextDate {
  return { dateId: 1, kind: 'birthday', date: '2027-01-09', daysAway: 7, ...overrides };
}

/**
Grandma Rose, with no dates kept yet.
*/
export function peopleContact(overrides: Partial<PeopleContact> = {}): PeopleContact {
  return { id: 1, name: 'Grandma Rose', isParentsOnly: false, dates: [], ...overrides };
}

/**
Keeping in touch: called 5 weeks before the test day, every 4 weeks, so late.
*/
export function peopleTouch(overrides: Partial<PeopleTouch> = {}): PeopleTouch {
  const weeks = Array.from({ length: 26 }, (_, index) => ({
    start: `2026-${index < 13 ? '07' : '12'}-${String((index % 13) + 1).padStart(2, '0')}`,
    isTouched: index % 3 === 0,
  }));
  return {
    everyWeeks: 4,
    lastCalled: '2026-11-28',
    lastSaw: '2026-11-21',
    isLate: true,
    weeks,
    log: [],
    ...overrides,
  };
}
