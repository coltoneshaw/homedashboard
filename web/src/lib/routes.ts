// Generated from the API's OpenAPI document by `make openapi`. Do not edit.
//
// Every operation the server has, by method and path, with the types of what it
// takes and what it answers. `api()` in ./api.ts is typed by it, so a path that
// does not exist, a wrong body or a wrong answer type does not compile. If a
// route here is wrong, fix the Go and regenerate; a test fails when they disagree.

import type {
  ApiTokenCreated,
  ApiTokenInput,
  ApiTokenList,
  Board,
  BoardInput,
  CalendarEvent,
  CalendarEventDetail,
  CalendarEventInput,
  CalendarEventList,
  CalendarFeed,
  CalendarFeedInput,
  CalendarFeedList,
  Device,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  GoalAway,
  GoalAwayInput,
  GoalAwayList,
  GoalContainer,
  GoalContainerDetail,
  GoalContainerInput,
  GoalContainerList,
  GoalContainerPutAwayInput,
  GoalDetail,
  GoalEntry,
  GoalEntryEditList,
  GoalEntryInput,
  GoalEntryList,
  GoalInput,
  GoalList,
  GoalLookback,
  GoalOutcomeInput,
  GoalPaceOffer,
  GoalPutAwayList,
  GoalRepeatInput,
  GoalReset,
  GoalResetInput,
  GoalSkip,
  GoalSkipInput,
  GoalSkipList,
  GoalTypeList,
  Health,
  Integration,
  IntegrationAuthorize,
  IntegrationAuthorizeInput,
  IntegrationChoiceList,
  IntegrationHeldList,
  IntegrationInput,
  IntegrationList,
  LogList,
  ModuleInput,
  ModuleList,
  ModuleSettings,
  MoneyBudget,
  Notice,
  NoticeInput,
  NoticeList,
  PersonDetail,
  PersonDetailList,
  PersonInput,
  PersonList,
  PillarList,
  ScreenLock,
  Session,
  SetPin,
  Settings,
  SettingsInput,
  StarBank,
  StartFaceSession,
  StartPinSession,
  ThemeRun,
  ThemeShownInput,
  Themes,
  TodoList,
  TodoResult,
  Visibility,
  VisibilityInput,
} from './wire';

export interface Routes {
  'DELETE /boards/{key}': { path: { key: string }; response: void };
  'GET /boards/{key}': { path: { key: string }; response: Board };
  'PUT /boards/{key}': { path: { key: string }; body: BoardInput; response: Board };
  'GET /calendar/events': { query?: { from?: string; to?: string }; response: CalendarEventList };
  'POST /calendar/events': { body: CalendarEventInput; response: CalendarEvent };
  'DELETE /calendar/events/{id}': { path: { id: number }; query?: { series?: boolean }; response: void };
  'GET /calendar/events/{id}': { path: { id: number }; response: CalendarEventDetail };
  'PUT /calendar/events/{id}': { path: { id: number }; query?: { series?: boolean }; body: CalendarEventInput; response: CalendarEvent };
  'GET /calendar/feeds': { response: CalendarFeedList };
  'PUT /calendar/feeds/{id}': { path: { id: number }; body: CalendarFeedInput; response: CalendarFeed };
  'GET /devices': { response: DeviceList };
  'POST /devices': { body: DeviceInput; response: DeviceCreated };
  'DELETE /devices/{id}': { path: { id: number }; response: void };
  'PUT /devices/{id}': { path: { id: number }; body: DeviceInput; response: Device };
  'POST /devices/{id}/rotate': { path: { id: number }; response: DeviceCreated };
  'GET /goal-away': { response: GoalAwayList };
  'POST /goal-away': { body: GoalAwayInput; response: GoalAway };
  'DELETE /goal-away/{id}': { path: { id: number }; response: void };
  'GET /goal-containers': { query?: { state?: 'live' | 'put_away' | 'all' }; response: GoalContainerList };
  'POST /goal-containers': { body: GoalContainerInput; response: GoalContainer };
  'DELETE /goal-containers/{id}': { path: { id: number }; response: void };
  'GET /goal-containers/{id}': { path: { id: number }; response: GoalContainerDetail };
  'PUT /goal-containers/{id}': { path: { id: number }; body: GoalContainerInput; response: GoalContainer };
  'GET /goal-containers/{id}/entries': { path: { id: number }; query?: { from?: string; to?: string }; response: GoalEntryList };
  'DELETE /goal-containers/{id}/put-away': { path: { id: number }; response: GoalContainer };
  'PUT /goal-containers/{id}/put-away': { path: { id: number }; body: GoalContainerPutAwayInput; response: GoalContainer };
  'GET /goal-entries': { query?: { from?: string; personId?: number; to?: string }; response: GoalEntryList };
  'DELETE /goal-entries/{id}': { path: { id: number }; query?: { personId?: number }; response: void };
  'PUT /goal-entries/{id}': { path: { id: number }; body: GoalEntryInput; response: GoalEntry };
  'GET /goal-entries/{id}/edits': { path: { id: number }; response: GoalEntryEditList };
  'GET /goal-lookback': { query?: { containerId?: number; from?: string; to?: string }; response: GoalLookback };
  'GET /goal-pace': { query: { dueOn?: string; frame: 'by_date' | 'year' | 'repeating' | 'open'; period?: 'day' | 'week' | 'month' | 'year'; startOn?: string; targetMilli?: number; typeKey: string }; response: GoalPaceOffer };
  'GET /goal-put-away': { response: GoalPutAwayList };
  'GET /goal-resets/{monday}': { path: { monday: string }; response: GoalReset };
  'PUT /goal-resets/{monday}': { path: { monday: string }; body: GoalResetInput; response: GoalReset };
  'GET /goal-series/{id}': { path: { id: number }; query?: { span?: 'period' | 'year' | 'all' }; response: GoalDetail };
  'GET /goal-skips': { query: { goalId: number }; response: GoalSkipList };
  'POST /goal-skips': { body: GoalSkipInput; response: GoalSkip };
  'DELETE /goal-skips/{id}': { path: { id: number }; response: void };
  'GET /goal-types': { response: GoalTypeList };
  'GET /goals': { query?: { containerId?: number; from?: string; personId?: number; state?: 'active' | 'done' | 'closed' | 'archived'; to?: string }; response: GoalList };
  'POST /goals': { body: GoalInput; response: GoalDetail };
  'DELETE /goals/{id}': { path: { id: number }; response: void };
  'GET /goals/{id}': { path: { id: number }; response: GoalDetail };
  'PUT /goals/{id}': { path: { id: number }; body: GoalInput; response: GoalDetail };
  'DELETE /goals/{id}/archive': { path: { id: number }; response: GoalDetail };
  'PUT /goals/{id}/archive': { path: { id: number }; response: GoalDetail };
  'GET /goals/{id}/entries': { path: { id: number }; query?: { from?: string; to?: string; trackId?: number }; response: GoalEntryList };
  'POST /goals/{id}/entries': { path: { id: number }; body: GoalEntryInput; response: GoalEntry };
  'DELETE /goals/{id}/outcome': { path: { id: number }; query?: { containerId?: number; isSeenByMoreAccepted?: boolean }; response: GoalDetail };
  'PUT /goals/{id}/outcome': { path: { id: number }; body: GoalOutcomeInput; response: GoalDetail };
  'POST /goals/{id}/repeat': { path: { id: number }; body: GoalRepeatInput; response: GoalDetail };
  'POST /goals/{id}/replacement': { path: { id: number }; body: GoalInput; response: GoalDetail };
  'GET /health': { response: Health };
  'GET /integrations': { response: IntegrationList };
  'PUT /integrations/{key}': { path: { key: string }; body: IntegrationInput; response: Integration };
  'DELETE /integrations/{key}/accounts/{personId}': { path: { key: string; personId: number }; response: Integration };
  'POST /integrations/{key}/authorize': { path: { key: string }; body: IntegrationAuthorizeInput; response: IntegrationAuthorize };
  'GET /integrations/{key}/authorize/callback': { path: { key: string }; query?: { code?: string; error?: string; state?: string }; response: void };
  'POST /integrations/{key}/check': { path: { key: string }; response: Integration };
  'GET /integrations/{key}/fields/{field}/choices': { path: { field: string; key: string }; response: IntegrationChoiceList };
  'GET /integrations/{key}/holds/{id}': { path: { id: string; key: string }; response: IntegrationHeldList };
  'POST /integrations/{key}/sync': { path: { key: string }; response: Integration };
  'GET /logs': { query?: { code?: string; kind?: string; level?: string; limit?: number; module?: string; q?: string; source?: 'api' | 'sync' | 'service'; subject?: string }; response: LogList };
  'GET /modules': { response: ModuleList };
  'PUT /modules/{id}': { path: { id: string }; body: ModuleInput; response: ModuleList };
  'GET /modules/{id}/settings': { path: { id: string }; response: ModuleSettings };
  'PUT /modules/{id}/settings': { path: { id: string }; body: ModuleSettings; response: ModuleSettings };
  'GET /money/budget': { response: MoneyBudget };
  'DELETE /notices': { query: { subject?: string; type: string }; response: void };
  'GET /notices': { response: NoticeList };
  'POST /notices': { body: NoticeInput; response: Notice };
  'DELETE /notices/{id}': { path: { id: number }; response: void };
  'GET /people': { response: PersonList };
  'POST /people': { body: PersonInput; response: PersonDetail };
  'GET /people/details': { response: PersonDetailList };
  'DELETE /people/{id}': { path: { id: number }; response: void };
  'PUT /people/{id}': { path: { id: number }; body: PersonInput; response: PersonDetail };
  'DELETE /people/{id}/pin': { path: { id: number }; response: void };
  'PUT /people/{id}/pin': { path: { id: number }; body: SetPin; response: void };
  'GET /pillars': { response: PillarList };
  'GET /session': { response: Session };
  'POST /session/device': { body: EnrollDevice; response: void };
  'POST /session/face': { body: StartFaceSession; response: Session };
  'PUT /session/lock': { body: ScreenLock; response: Session };
  'DELETE /session/pin': { response: void };
  'POST /session/pin': { body: StartPinSession; response: Session };
  'GET /settings': { response: Settings };
  'PUT /settings': { body: SettingsInput; response: Settings };
  'GET /stars': { response: StarBank };
  'GET /themes': { response: Themes };
  'DELETE /themes/shown': { response: void };
  'PUT /themes/shown': { body: ThemeShownInput; response: Themes };
  'DELETE /themes/{key}/run': { path: { key: string }; response: void };
  'PUT /themes/{key}/run': { path: { key: string }; body: ThemeRun; response: Themes };
  'GET /todos': { query?: { date?: string; personId?: number; source?: 'chore' | 'task' | 'mealPrep' | 'goal' }; response: TodoList };
  'DELETE /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' }; query?: { date?: string; personId?: number }; response: TodoResult };
  'PUT /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' }; query?: { date?: string; personId?: number }; response: TodoResult };
  'GET /tokens': { response: ApiTokenList };
  'POST /tokens': { body: ApiTokenInput; response: ApiTokenCreated };
  'DELETE /tokens/{id}': { path: { id: number }; response: void };
  'GET /visibility': { response: Visibility };
  'DELETE /visibility/{thing}': { path: { thing: string }; response: void };
  'PUT /visibility/{thing}': { path: { thing: string }; body: VisibilityInput; response: Visibility };
}

// What each write makes stale: the topics its operation declares with kit.Tells
// or kit.Touches. `useChange` reads the queries under them again once the
// change has been made, and every other screen is told the same by the server.
export const routeTopics: { readonly [R in keyof Routes]?: readonly string[] } = {
  'DELETE /boards/{key}': ['dashboard'],
  'PUT /boards/{key}': ['dashboard'],
  'POST /calendar/events': ['calendar'],
  'DELETE /calendar/events/{id}': ['calendar'],
  'PUT /calendar/events/{id}': ['calendar'],
  'PUT /calendar/feeds/{id}': ['calendar'],
  'POST /devices': ['devices'],
  'DELETE /devices/{id}': ['devices', 'session'],
  'PUT /devices/{id}': ['devices', 'session'],
  'POST /devices/{id}/rotate': ['devices'],
  'POST /goal-away': ['goals', 'todos'],
  'DELETE /goal-away/{id}': ['goals', 'todos'],
  'POST /goal-containers': ['goals', 'todos', 'calendar'],
  'DELETE /goal-containers/{id}': ['goals'],
  'PUT /goal-containers/{id}': ['goals'],
  'DELETE /goal-containers/{id}/put-away': ['goals'],
  'PUT /goal-containers/{id}/put-away': ['goals', 'todos', 'calendar'],
  'DELETE /goal-entries/{id}': ['goals', 'todos'],
  'PUT /goal-entries/{id}': ['goals', 'todos'],
  'PUT /goal-resets/{monday}': ['goals'],
  'POST /goal-skips': ['goals', 'todos'],
  'DELETE /goal-skips/{id}': ['goals', 'todos'],
  'POST /goals': ['goals', 'todos', 'calendar'],
  'DELETE /goals/{id}': ['goals', 'todos', 'calendar'],
  'PUT /goals/{id}': ['goals', 'todos', 'calendar'],
  'DELETE /goals/{id}/archive': ['goals', 'todos', 'calendar'],
  'PUT /goals/{id}/archive': ['goals', 'todos', 'calendar'],
  'POST /goals/{id}/entries': ['goals', 'todos'],
  'DELETE /goals/{id}/outcome': ['goals', 'todos', 'calendar'],
  'PUT /goals/{id}/outcome': ['goals', 'todos', 'calendar'],
  'POST /goals/{id}/repeat': ['goals', 'todos', 'calendar'],
  'POST /goals/{id}/replacement': ['goals', 'todos', 'calendar'],
  'PUT /integrations/{key}': ['integrations'],
  'DELETE /integrations/{key}/accounts/{personId}': ['integrations'],
  'POST /integrations/{key}/check': ['integrations'],
  'POST /integrations/{key}/sync': ['integrations'],
  'PUT /modules/{id}': ['modules'],
  'PUT /modules/{id}/settings': ['modules'],
  'DELETE /notices': ['notices'],
  'POST /notices': ['notices'],
  'DELETE /notices/{id}': ['notices'],
  'POST /people': ['people'],
  'DELETE /people/{id}': ['people'],
  'PUT /people/{id}': ['people'],
  'DELETE /people/{id}/pin': ['people'],
  'PUT /people/{id}/pin': ['people'],
  'PUT /session/lock': ['session'],
  'PUT /settings': ['settings', 'session'],
  'DELETE /themes/shown': ['themes'],
  'PUT /themes/shown': ['themes'],
  'DELETE /themes/{key}/run': ['themes'],
  'PUT /themes/{key}/run': ['themes'],
  'DELETE /todos/{source}/{id}/done': ['todos', 'stars'],
  'PUT /todos/{source}/{id}/done': ['todos', 'stars'],
  'POST /tokens': ['tokens'],
  'DELETE /tokens/{id}': ['tokens'],
  'DELETE /visibility/{thing}': ['visibility', 'modules'],
  'PUT /visibility/{thing}': ['visibility', 'modules'],
};
