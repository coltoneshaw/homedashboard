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
  Device,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  GoalSlice,
  Health,
  IntegrationList,
  ModuleInput,
  ModuleList,
  ModuleSettings,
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
  StartPinSession,
  ThemeRun,
  ThemeShownInput,
  Themes,
  TodoList,
  TodoResult,
} from './wire';

export interface Routes {
  'DELETE /boards/{key}': { path: { key: string }; response: void };
  'GET /boards/{key}': { path: { key: string }; response: Board };
  'PUT /boards/{key}': { path: { key: string }; body: BoardInput; response: Board };
  'GET /devices': { response: DeviceList };
  'POST /devices': { body: DeviceInput; response: DeviceCreated };
  'DELETE /devices/{id}': { path: { id: number }; response: void };
  'PUT /devices/{id}': { path: { id: number }; body: DeviceInput; response: Device };
  'POST /devices/{id}/rotate': { path: { id: number }; response: DeviceCreated };
  'POST /goals/{id}/quick-log': { path: { id: number }; response: GoalSlice };
  'GET /health': { response: Health };
  'GET /integrations': { response: IntegrationList };
  'GET /modules': { response: ModuleList };
  'PUT /modules/{id}': { path: { id: string }; body: ModuleInput; response: ModuleList };
  'GET /modules/{id}/settings': { path: { id: string }; response: ModuleSettings };
  'PUT /modules/{id}/settings': { path: { id: string }; body: ModuleSettings; response: ModuleSettings };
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
  'DELETE /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' }; query?: { date?: string }; response: TodoResult };
  'PUT /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' }; query?: { date?: string }; response: TodoResult };
  'GET /tokens': { response: ApiTokenList };
  'POST /tokens': { body: ApiTokenInput; response: ApiTokenCreated };
  'DELETE /tokens/{id}': { path: { id: number }; response: void };
}
