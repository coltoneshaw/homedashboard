import { describe, expect, it, vi } from 'vitest';
import {
  apiToken,
  apiTokenCreated,
  apiTokenInput,
  apiTokenList,
  device,
  deviceCreated,
  deviceInput,
  deviceList,
  pinLockedDevice,
  enrollDevice,
  goalUnit,
  goalPace,
  goalRunning,
  goalStreak,
  goalMark,
  goalYear,
  goalYearMark,
  goalLostStreak,
  goalCatchUp,
  goalRecord,
  goalAsk,
  goalCell,
  goalPoint,
  goalAmounts,
  goalTrackCan,
  goalTrack,
  goalCan,
  goalContainerReference,
  goal,
  goalStep,
  goalPerson,
  goalNeighbor,
  goalDetail,
  goalList,
  goalSeriesList,
  goalType,
  goalTypeList,
  goalHealthCounts,
  goalRollupPart,
  goalRollup,
  goalContainer,
  goalContainerInput,
  goalContainerList,
  goalContainerChange,
  goalContainerDetail,
  goalEntry,
  goalEntryList,
  goalEntryLog,
  health,
  idlePhoto,
  idlePhotos,
  idleSettings,
  integration,
  integrationAccount,
  integrationAuthorize,
  integrationAuthorizeInput,
  integrationChoice,
  integrationNeeds,
  integrationOAuth,
  integrationTest,
  integrationChoiceList,
  logEntry,
  logActor,
  logCall,
  logChange,
  logList,
  integrationField,
  integrationHeld,
  integrationSecret,
  integrationSecretInput,
  integrationHeldList,
  integrationInput,
  connectionState,
  connectionStateList,
  integrationList,
  liveChange,
  liveHello,
  livePing,
  person,
  personDetail,
  personDetailList,
  personInput,
  personList,
  pillar,
  pillarList,
  session,
  setPin,
  settings,
  settingsInput,
  starBank,
  starLight,
  screenLock,
  startFaceSession,
  setupCheck,
  setupCheckInput,
  setupInput,
  startPinSession,
  todo,
  personTodoList,
  todoList,
  todoNotice,
  todoResult,
} from './wireFixtures';

/**
Every builder, by the name of the wire type it builds. The count is checked
against wire.ts below, so a Foundation type added without a builder fails here
rather than waiting for the first test that needs it.
*/
const builders = {
  ApiToken: apiToken,
  ApiTokenCreated: apiTokenCreated,
  ApiTokenInput: apiTokenInput,
  ApiTokenList: apiTokenList,
  Device: device,
  DeviceCreated: deviceCreated,
  DeviceInput: deviceInput,
  DeviceList: deviceList,
  EnrollDevice: enrollDevice,
  GoalUnit: goalUnit,
  GoalPace: goalPace,
  GoalRunning: goalRunning,
  GoalStreak: goalStreak,
  GoalMark: goalMark,
  GoalYear: goalYear,
  GoalYearMark: goalYearMark,
  GoalLostStreak: goalLostStreak,
  GoalCatchUp: goalCatchUp,
  GoalRecord: goalRecord,
  GoalAsk: goalAsk,
  GoalCell: goalCell,
  GoalPoint: goalPoint,
  GoalAmounts: goalAmounts,
  GoalTrackCan: goalTrackCan,
  GoalTrack: goalTrack,
  GoalCan: goalCan,
  GoalContainerRef: goalContainerReference,
  Goal: goal,
  GoalStep: goalStep,
  GoalPerson: goalPerson,
  GoalNeighbor: goalNeighbor,
  GoalDetail: goalDetail,
  GoalList: goalList,
  GoalSeriesList: goalSeriesList,
  GoalType: goalType,
  GoalTypeList: goalTypeList,
  GoalHealthCounts: goalHealthCounts,
  GoalRollupPart: goalRollupPart,
  GoalRollup: goalRollup,
  GoalContainer: goalContainer,
  GoalContainerInput: goalContainerInput,
  GoalContainerList: goalContainerList,
  GoalContainerChange: goalContainerChange,
  GoalContainerDetail: goalContainerDetail,
  GoalEntry: goalEntry,
  GoalEntryList: goalEntryList,
  GoalEntryLog: goalEntryLog,
  Health: health,
  Integration: integration,
  IntegrationAccount: integrationAccount,
  IntegrationAuthorize: integrationAuthorize,
  IntegrationAuthorizeInput: integrationAuthorizeInput,
  IntegrationChoice: integrationChoice,
  IntegrationNeeds: integrationNeeds,
  IntegrationOAuth: integrationOAuth,
  IntegrationTest: integrationTest,
  IntegrationChoiceList: integrationChoiceList,
  LogEntry: logEntry,
  LogActor: logActor,
  LogCall: logCall,
  LogChange: logChange,
  LogList: logList,
  IntegrationField: integrationField,
  IntegrationHeld: integrationHeld,
  IntegrationSecret: integrationSecret,
  IntegrationSecretInput: integrationSecretInput,
  IntegrationHeldList: integrationHeldList,
  IntegrationInput: integrationInput,
  ConnectionState: connectionState,
  ConnectionStateList: connectionStateList,
  IntegrationList: integrationList,
  LiveChange: liveChange,
  LiveHello: liveHello,
  LivePing: livePing,
  Person: person,
  PersonDetail: personDetail,
  PersonDetailList: personDetailList,
  PersonInput: personInput,
  PersonList: personList,
  Pillar: pillar,
  PillarList: pillarList,
  Session: session,
  SetPin: setPin,
  Settings: settings,
  SettingsInput: settingsInput,
  StarBank: starBank,
  StarLight: starLight,
  ScreenLock: screenLock,
  StartFaceSession: startFaceSession,
  SetupCheck: setupCheck,
  SetupCheckInput: setupCheckInput,
  SetupInput: setupInput,
  StartPinSession: startPinSession,
  Todo: todo,
  PersonTodoList: personTodoList,
  TodoList: todoList,
  TodoNotice: todoNotice,
  TodoResult: todoResult,
} satisfies Record<string, () => object>;

const HEX = /^#[0-9a-f]{6}$/;
const DATE = /^\d{4}-\d{2}-\d{2}$/;
const TIME_OF_DAY = /^([01]\d|2[0-3]):[0-5]\d$/;
const PIN = /^\d{4,8}$/;

function isTimestamp(value: string | undefined): boolean {
  return value !== undefined && !Number.isNaN(Date.parse(value)) && value.endsWith('Z');
}

/**
What the server sends is JSON, and it never sends null: an absent optional
field is left out. So a fixture holds only strings, numbers, booleans, lists
and plain objects, all the way down.
*/
function expectJsonSafe(value: unknown, path: string): void {
  if (Array.isArray(value)) {
    for (const [index, item] of value.entries()) expectJsonSafe(item, `${path}[${index}]`);
    return;
  }
  if (typeof value === 'object' && value !== null) {
    expect(Object.getPrototypeOf(value), path).toBe(Object.prototype);
    for (const [key, item] of Object.entries(value)) expectJsonSafe(item, `${path}.${key}`);
    return;
  }
  expect(['string', 'number', 'boolean'], path).toContain(typeof value);
}

function byName(a: string, b: string): number {
  return a.localeCompare(b);
}

// These tests build plain data and touch no screen. The shared afterEach in setup.ts resets the
// board's and the sounds' stores by importing them, which loads the whole screen graph (seconds,
// more on a busy box) inside the first test's hook and timed it out. Stand-ins make that reset free.
vi.mock('@/shared/board', () => ({
  resetBoards: vi.fn(),
  resetHere: vi.fn(),
  resetIdle: vi.fn(),
  resetLeaving: vi.fn(),
  resetNumbersHidden: vi.fn(),
}));
vi.mock('@/shared/sounds', () => ({ resetTimers: vi.fn() }));
// moduleList names every widget the app's modules bring; the app is not loaded here either.
vi.mock('@/app/modules', () => ({ modules: [] }));

describe('wire fixtures', () => {
  it.each(Object.entries(builders))('%s builds a fresh, JSON-safe value each call', (_, build) => {
    const first = build();
    const second = build();
    expect(first).toEqual(second);
    expect(first).not.toBe(second);
    expectJsonSafe(first, '$');
    for (const [key, value] of Object.entries(first)) {
      // Lists are never shared between calls, so a test may push to one.
      if (Array.isArray(value)) {
        expect(value, key).not.toBe((second as Record<string, unknown>)[key]);
      }
    }
  });

  it('has a builder for every Foundation wire type', async () => {
    const source = await import('@/lib/wire.ts?raw');
    const text = source.default;
    const foundationFiles = new Set([
      'wire.go',
      'system.go',
      'session.go',
      'people.go',
      'devices.go',
      'shared.go',
      'log.go',
      'goals.go',
      'goals_containers.go',
      'goals_entries.go',
    ]);
    const declared: string[] = [];
    let isFoundation = false;
    for (const line of text.split('\n')) {
      const file = /^\/\/ source: (\S+)$/.exec(line);
      if (file?.[1] !== undefined) isFoundation = foundationFiles.has(file[1]);
      const type = /^export interface (\w+)/.exec(line);
      if (isFoundation && type?.[1] !== undefined) declared.push(type[1]);
    }
    expect(declared.toSorted(byName)).toEqual(Object.keys(builders).toSorted(byName));
  });

  it('lets a test override just the field it cares about', () => {
    expect(person({ name: 'Jo', leftCount: 0 })).toMatchObject({
      id: 1,
      name: 'Jo',
      leftCount: 0,
      role: 'parent',
    });
    expect(todo({ done: true }).title).toBe('Feed the dogs');
    expect(session({ kind: 'pin', personId: 2, role: 'parent', canAdmin: true })).toMatchObject({
      authenticated: true,
      deviceKind: 'wall',
      personId: 2,
      canAdmin: true,
    });
    expect(todoList({ items: [] }).items).toEqual([]);
  });

  it('gives values the server would accept and send', () => {
    // System.
    expect(health().status).toBe('ok');
    expect(liveHello().version).toBe(health().version);
    expect(liveChange().topics).toContain('todos');
    expect(isTimestamp(livePing().at)).toBe(true);
    expect(integration().state).toBe('connected');
    expect(integration().fields.every((field) => field.value !== '')).toBe(true);
    expect(integrationList().integrations.map((item) => item.state)).toContain('planned');
    expect(integrationField().key).toBe('url');
    expect(integrationInput().settings).toEqual({ url: integrationField().value });

    // Session and settings.
    const wall = session();
    expect(wall.kind).toBe('device');
    expect(wall.personId).toBeUndefined();
    expect(isTimestamp(wall.serverTime)).toBe(true);
    expect(enrollDevice().token.length).toBeGreaterThanOrEqual(20);
    expect(startPinSession().pin).toMatch(PIN);
    expect(setPin().pin).toMatch(PIN);
    expect(settings().dinnerTime).toMatch(TIME_OF_DAY);
    expect(settingsInput()).toEqual(settings());
    expect(wall.idleSeconds).toBe(settings().idleSeconds);
    expect(wall.timezone).toBe(settings().timezone);

    // People.
    const family = personList().people;
    expect(family.map((p) => p.name)).toEqual(['Alex', 'Jo', 'Fi', 'Wren']);
    expect(family.map((p) => p.sortOrder)).toEqual([1, 2, 3, 4]);
    expect(family.filter((p) => p.hasPin).map((p) => p.role)).toEqual(['parent', 'parent']);
    for (const p of family) expect(p.color).toMatch(HEX);
    expect(family[0]).toEqual(person());
    const details = personDetailList().people;
    expect(details[0]).toEqual(personDetail());
    expect(personDetail().birthday).toMatch(DATE);
    expect(details[1]?.ssoSubject).toBeUndefined();
    expect(personInput().color).toMatch(HEX);
    expect(pillarList().pillars.map((p) => p.key)).toEqual(['financial', 'physical', 'relational']);
    expect(pillarList().pillars[0]).toEqual(pillar());

    // Devices and tokens.
    const devices = deviceList().devices;
    expect(devices[0]).toEqual(device());
    expect(devices[0]?.name).toBe(wall.deviceName);
    expect(devices[1]?.lastSeenAt).toBeUndefined();
    expect(isTimestamp(device().createdAt)).toBe(true);
    expect(deviceInput().name).not.toBe('');
    const made = deviceCreated();
    expect(made.enrollUrl).toContain(enrollDevice().token);
    expect(made.enrollUrl.startsWith(wall.publicUrl)).toBe(true);
    expect(apiTokenList().tokens[0]).toEqual(apiToken());
    expect(apiTokenInput().scope).toBe(apiToken().scope);
    expect(apiTokenCreated().secret.length).toBeGreaterThanOrEqual(20);
    expect(apiTokenCreated().token.lastUsedAt).toBeUndefined();
  });

  it('builds the idle photo set the server sends: nine wide, six tall, nine square', () => {
    const { photos, state } = idlePhotos();
    expect(state).toBe('placeholder');
    const count = (shape: string) => photos.filter((p) => p.shape === shape).length;
    expect([count('wide'), count('tall'), count('square')]).toEqual([9, 6, 9]);
    expect(new Set(photos.map((p) => p.id)).size).toBe(photos.length);
    expect(idlePhoto({ shape: 'tall', id: 'a' }).url).toBe('/api/v1/idle/photos/a/image');
    expect(idleSettings({ shuffle: false })).toMatchObject({ album: 'Dashboard', shuffle: false });
  });

  it('keeps the todo and star numbers consistent with each other', () => {
    const ids = new Set(personList().people.map((p) => p.id));
    const list = todoList();
    expect(list.date).toMatch(DATE);
    expect(list.items[0]).toEqual(todo());
    for (const item of list.items) {
      expect(ids.has(item.personId)).toBe(true);
      for (const helper of item.helperIds) expect(ids.has(helper)).toBe(true);
      // Only chores have a cadence and earn stars.
      expect(item.cadence === undefined).toBe(item.source !== 'chore');
      expect(item.stars > 0).toBe(item.source === 'chore');
    }

    const bank = starBank();
    expect(bank.lights).toHaveLength(Math.min(bank.balance, 20));
    expect(bank.starsToSpin).toBe(bank.spinCost - bank.balance);
    expect(bank.lights.at(-1)).toEqual(starLight({ personId: 4 }));
    expect(bank.lights[0]?.personId).toBeUndefined();

    const result = todoResult();
    expect(result.todo.done).toBe(true);
    expect(result.starsAdded).toBe(result.todo.stars);
    expect(result.starBalance).toBe(bank.balance + result.starsAdded);
  });

  it('builds a screen locked from PINs, a day after the sample now', () => {
    const locked = pinLockedDevice();
    expect(locked.pinLockedUntil).toBe('2026-12-15T16:05:00Z');
    expect(deviceList().devices.map((d) => d.id)).not.toContain(locked.id);
    expect(device().pinLockedUntil).toBeUndefined();
  });
});
