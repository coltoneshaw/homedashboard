import { describe, expect, it } from 'vitest';
import {
  apiToken,
  apiTokenCreated,
  apiTokenInput,
  apiTokenList,
  device,
  deviceCreated,
  deviceInput,
  deviceList,
  enrollDevice,
  goalUnit,
  goalPace,
  goalRunning,
  goalStreak,
  goalMark,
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
  goalNeighbour,
  goalDetail,
  goalList,
  goalType,
  goalTypeList,
  goalTypeField,
  goalSourceState,
  goalChoice,
  goalChoiceList,
  goalSourceInput,
  goalSourceCheckInput,
  goalSourceCheck,
  goalHealthCounts,
  goalRollupPart,
  goalRollup,
  goalContainer,
  goalContainerList,
  goalContainerDetail,
  goalEntry,
  goalEntryList,
  goalSeenBy,
  goalPersonInput,
  goalTargetInput,
  goalStepInput,
  goalInput,
  goalEntryInput,
  goalOutcomeInput,
  goalContainerInput,
  goalPutAwayChoice,
  goalContainerPutAwayInput,
  goalSkipInput,
  goalAwayInput,
  goalSkip,
  goalSkipList,
  goalAway,
  goalAwayList,
  goalRevision,
  goalEntryEdit,
  goalEntryEditList,
  goalPaceChoice,
  goalPaceOffer,
  goalLookback,
  goalLookbackLine,
  goalLookbackRange,
  goalLookbackTrack,
  goalPutAwayGroup,
  goalPutAwayList,
  goalPutAwayRow,
  goalRepeatInput,
  goalRepeatTarget,
  goalReset,
  goalResetCheckin,
  goalResetInput,
  goalResetRow,
  goalResetTrack,
  health,
  integration,
  integrationAccount,
  integrationAuthorize,
  integrationAuthorizeInput,
  integrationChoice,
  integrationChoiceList,
  logEntry,
  logActor,
  logCall,
  logChange,
  logList,
  integrationField,
  integrationHeld,
  integrationHeldList,
  integrationInput,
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
  startPinSession,
  todo,
  todoList,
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
  GoalNeighbour: goalNeighbour,
  GoalDetail: goalDetail,
  GoalList: goalList,
  GoalType: goalType,
  GoalTypeList: goalTypeList,
  GoalTypeField: goalTypeField,
  GoalSourceState: goalSourceState,
  GoalChoice: goalChoice,
  GoalChoiceList: goalChoiceList,
  GoalSourceInput: goalSourceInput,
  GoalSourceCheckInput: goalSourceCheckInput,
  GoalSourceCheck: goalSourceCheck,
  GoalHealthCounts: goalHealthCounts,
  GoalRollupPart: goalRollupPart,
  GoalRollup: goalRollup,
  GoalContainer: goalContainer,
  GoalContainerList: goalContainerList,
  GoalContainerDetail: goalContainerDetail,
  GoalEntry: goalEntry,
  GoalEntryList: goalEntryList,
  GoalSeenBy: goalSeenBy,
  GoalPersonInput: goalPersonInput,
  GoalTargetInput: goalTargetInput,
  GoalStepInput: goalStepInput,
  GoalInput: goalInput,
  GoalEntryInput: goalEntryInput,
  GoalOutcomeInput: goalOutcomeInput,
  GoalContainerInput: goalContainerInput,
  GoalPutAwayChoice: goalPutAwayChoice,
  GoalContainerPutAwayInput: goalContainerPutAwayInput,
  GoalSkipInput: goalSkipInput,
  GoalAwayInput: goalAwayInput,
  GoalSkip: goalSkip,
  GoalSkipList: goalSkipList,
  GoalAway: goalAway,
  GoalAwayList: goalAwayList,
  GoalRevision: goalRevision,
  GoalEntryEdit: goalEntryEdit,
  GoalEntryEditList: goalEntryEditList,
  GoalPaceChoice: goalPaceChoice,
  GoalPaceOffer: goalPaceOffer,
  GoalLookback: goalLookback,
  GoalLookbackLine: goalLookbackLine,
  GoalLookbackRange: goalLookbackRange,
  GoalLookbackTrack: goalLookbackTrack,
  GoalPutAwayGroup: goalPutAwayGroup,
  GoalPutAwayList: goalPutAwayList,
  GoalPutAwayRow: goalPutAwayRow,
  GoalRepeatInput: goalRepeatInput,
  GoalRepeatTarget: goalRepeatTarget,
  GoalReset: goalReset,
  GoalResetCheckin: goalResetCheckin,
  GoalResetInput: goalResetInput,
  GoalResetRow: goalResetRow,
  GoalResetTrack: goalResetTrack,
  Health: health,
  Integration: integration,
  IntegrationAccount: integrationAccount,
  IntegrationAuthorize: integrationAuthorize,
  IntegrationAuthorizeInput: integrationAuthorizeInput,
  IntegrationChoice: integrationChoice,
  IntegrationChoiceList: integrationChoiceList,
  LogEntry: logEntry,
  LogActor: logActor,
  LogCall: logCall,
  LogChange: logChange,
  LogList: logList,
  IntegrationField: integrationField,
  IntegrationHeld: integrationHeld,
  IntegrationHeldList: integrationHeldList,
  IntegrationInput: integrationInput,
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
  StartPinSession: startPinSession,
  Todo: todo,
  TodoList: todoList,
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
      'goals_write.go',
      'goals_reset.go',
      'goals_lookback.go',
      'goals_putaway.go',
      'goals_sources.go',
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
    expect(person({ name: 'Haley', leftCount: 0 })).toMatchObject({
      id: 1,
      name: 'Haley',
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
    expect(family.map((p) => p.name)).toEqual(['Colton', 'Haley', 'Philip', 'Winston']);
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
    expect(made.enrollUrl).toContain(made.token);
    expect(made.enrollUrl.startsWith(wall.publicUrl)).toBe(true);
    expect(apiTokenList().tokens[0]).toEqual(apiToken());
    expect(apiTokenInput().scope).toBe(apiToken().scope);
    expect(apiTokenCreated().secret.length).toBeGreaterThanOrEqual(20);
    expect(apiTokenCreated().token.lastUsedAt).toBeUndefined();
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
});
