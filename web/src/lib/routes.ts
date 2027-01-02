// Generated from the API's OpenAPI document by `make openapi`. Do not edit.
//
// Every operation the server has, by method and path, with the types of what it
// takes and what it answers. `api()` in ./api.ts is typed by it, so a path that
// does not exist, a wrong body or a wrong answer type does not compile. If a
// route here is wrong, fix the Go and regenerate; a test fails when they disagree.

import type {
  AddListItem,
  AddMealRecipeToList,
  AddMealStock,
  ApiTokenCreated,
  ApiTokenInput,
  ApiTokenList,
  Away,
  AwaySet,
  Board,
  BoardInput,
  CalendarEvent,
  CalendarEventDetail,
  CalendarEventInput,
  CalendarEventList,
  CalendarFeed,
  CalendarFeedInput,
  CalendarFeedList,
  ChangeList,
  ChangeListItem,
  ChoreJob,
  ChoreJobInput,
  ChoreJobOrder,
  ChoreJobs,
  ChoreTickInput,
  ChoreTickResult,
  ChoreTicks,
  ChoreTrip,
  ChoreTripInput,
  ChoreTripWeek,
  ChoreTrips,
  ChoresBoard,
  ConnectionStateList,
  CopyMealPlanWeek,
  CountMealStock,
  Device,
  DeviceClaim,
  DeviceClaimCheckInput,
  DeviceClaimInput,
  DeviceClaimPreview,
  DeviceClaimState,
  DeviceCreated,
  DeviceInput,
  DeviceList,
  EnrollDevice,
  FilmDetail,
  FilmList,
  FitnessComing,
  FitnessExercises,
  FitnessHistory,
  FitnessNext,
  FitnessNextAfter,
  FitnessNextAfterInput,
  FitnessPlan,
  FitnessPlanInput,
  FitnessPlates,
  FitnessRegular,
  FitnessRegularEdit,
  FitnessRegularInput,
  FitnessRegulars,
  FitnessSession,
  FitnessSessionInput,
  FitnessSessionLiftInput,
  FitnessSessionLiftMove,
  FitnessSessionSetInput,
  FitnessSessions,
  FitnessStrengthList,
  FitnessWeek,
  FitnessWorkoutDetail,
  FitnessWorkoutEdit,
  FitnessWorkoutImport,
  FitnessWorkoutInput,
  FitnessWorkouts,
  Friday,
  FridayInput,
  GiveMealPrep,
  GoalChange,
  GoalChoiceList,
  GoalContainer,
  GoalContainerChange,
  GoalContainerDetail,
  GoalContainerInput,
  GoalContainerList,
  GoalDetail,
  GoalEntry,
  GoalEntryList,
  GoalEntryLog,
  GoalList,
  GoalNew,
  GoalPlusList,
  GoalSeriesList,
  GoalSkip,
  GoalSkipInput,
  GoalSkipList,
  GoalSourceCheck,
  GoalSourcePick,
  GoalStepSet,
  GoalTypeList,
  Health,
  House,
  HouseGarageInput,
  HouseLinkStatus,
  HouseLinkTokenMade,
  HouseLinkTokenState,
  HouseLockInput,
  HouseOnOff,
  HouseSpeakerInput,
  HouseThermostatInput,
  HouseThingInput,
  HouseThingList,
  HouseVacuumClean,
  HouseVacuumMapInput,
  HouseVacuumRooms,
  HouseVacuumRoomsInput,
  HouseVacuumRun,
  IdleAlbums,
  IdlePhotos,
  IdlePreview,
  IdleSettings,
  Integration,
  IntegrationAuthorize,
  IntegrationAuthorizeInput,
  IntegrationChoiceList,
  IntegrationHeldList,
  IntegrationInput,
  IntegrationList,
  IntegrationSecretInput,
  IntegrationTest,
  LeaveTimes,
  ListDetail,
  ListItem,
  ListSummaries,
  ListSummary,
  ListsCleared,
  LogList,
  MadeBoard,
  MadeBoardInput,
  MadeBoardList,
  MadeBoardRename,
  MakeList,
  MealPlan,
  MealPlanCopy,
  MealPlanDay,
  MealPlanPrep,
  MealRecipe,
  MealRecipeAdded,
  MealRecipeList,
  MealStockItem,
  MealStockList,
  ModuleInput,
  ModuleList,
  ModuleSettings,
  MoneyAccounts,
  MoneyBudget,
  MoneyCategoryKindInput,
  MoneyCategoryKinds,
  MoneyCategoryMoney,
  MoneyCheckin,
  MoneyCheckinNoteInput,
  MoneyComing,
  MoneyKid,
  MoneyReview,
  NewsHeadlines,
  Notice,
  NoticeInput,
  NoticeList,
  OutputList,
  OutputReadList,
  OutputReaders,
  PeopleContact,
  PeopleContactChange,
  PeopleContactInput,
  PeopleContactList,
  PeopleDatesInput,
  PeopleDetailsInput,
  PeopleGiftInput,
  PeopleTouchInput,
  PersonDay,
  PersonDetail,
  PersonDetailList,
  PersonInput,
  PersonList,
  PersonLog,
  PersonLogSeen,
  PersonLogSeenInput,
  PillarList,
  PlusActions,
  Project,
  ProjectChange,
  ProjectChanged,
  ProjectGoal,
  ProjectGuestInput,
  ProjectList,
  ProjectListChange,
  ProjectListNew,
  ProjectMoneyInput,
  ProjectNew,
  ProjectState,
  ProjectTemplate,
  ProjectTemplateChange,
  ProjectTemplateDetail,
  ProjectTemplateLists,
  ProjectTemplateSave,
  ProjectTemplates,
  Projects,
  Push,
  PushFetch,
  PushLine,
  PushPhones,
  PushSubscribe,
  Redemption,
  RedemptionResult,
  Redemptions,
  Reward,
  RewardChoice,
  RewardInput,
  RewardOrder,
  RewardShop,
  Rewards,
  ScreenLock,
  SeerrUser,
  SeerrUserMap,
  SeerrUsers,
  Session,
  SetMealPlanDay,
  SetMealPlanServings,
  SetMealRecipeOurs,
  SetPin,
  Settings,
  SettingsInput,
  SetupCheck,
  SetupCheckInput,
  SetupInput,
  Sounds,
  SoundsInput,
  SpeechSay,
  StarAdjust,
  StarBank,
  StarEntry,
  StarLedger,
  StarRules,
  StartFaceSession,
  StartPinSession,
  StockQuotes,
  Sun,
  Task,
  TaskChange,
  TaskInput,
  TaskList,
  ThemeCopyInput,
  ThemeCustomInput,
  ThemeRun,
  ThemeShownInput,
  Themes,
  TodoList,
  TodoResult,
  TodoTickInput,
  TomorrowPlan,
  Uses,
  Visibility,
  VisibilityInput,
  VoiceConfirm,
  VoiceConfirmed,
  VoiceHear,
  VoiceListened,
  VoiceProposal,
  Weather,
} from './wire';

export interface Routes {
  'GET /away': { response: Away };
  'PUT /away': { body: AwaySet; response: Away };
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
  'GET /calendar/sounds': { response: Sounds };
  'PUT /calendar/sounds': { body: SoundsInput; response: Sounds };
  'GET /chores': { query?: { date?: string }; response: ChoresBoard };
  'GET /chores/jobs': { response: ChoreJobs };
  'POST /chores/jobs': { body: ChoreJobInput; response: ChoreJob };
  'PUT /chores/jobs/order': { body: ChoreJobOrder; response: ChoreJobs };
  'DELETE /chores/jobs/{id}': { path: { id: number }; response: void };
  'PUT /chores/jobs/{id}': { path: { id: number }; body: ChoreJobInput; response: ChoreJob };
  'DELETE /chores/jobs/{id}/done': { path: { id: number }; query?: { date?: string }; response: ChoreTickResult };
  'PUT /chores/jobs/{id}/done': { path: { id: number }; query?: { date?: string }; body: ChoreTickInput; response: ChoreTickResult };
  'GET /chores/ticks': { query?: { from?: string; to?: string }; response: ChoreTicks };
  'DELETE /chores/ticks/{id}': { path: { id: number }; response: ChoreTickResult };
  'GET /chores/trips': { query?: { from?: string }; response: ChoreTrips };
  'POST /chores/trips': { body: ChoreTripInput; response: ChoreTrip };
  'GET /chores/trips/week': { query?: { from?: string }; response: ChoreTripWeek };
  'DELETE /chores/trips/{id}': { path: { id: number }; response: void };
  'PUT /chores/trips/{id}': { path: { id: number }; body: ChoreTripInput; response: ChoreTrip };
  'GET /contacts': { response: PeopleContactList };
  'POST /contacts': { body: PeopleContactInput; response: PeopleContact };
  'DELETE /contacts/{id}': { path: { id: number }; response: void };
  'GET /contacts/{id}': { path: { id: number }; response: PeopleContact };
  'PATCH /contacts/{id}': { path: { id: number }; body: PeopleContactChange; response: PeopleContact };
  'PUT /contacts/{id}/dates': { path: { id: number }; body: PeopleDatesInput; response: PeopleContact };
  'PUT /contacts/{id}/details': { path: { id: number }; body: PeopleDetailsInput; response: PeopleContact };
  'POST /contacts/{id}/gifts': { path: { id: number }; body: PeopleGiftInput; response: PeopleContact };
  'POST /contacts/{id}/touches': { path: { id: number }; body: PeopleTouchInput; response: PeopleContact };
  'DELETE /contacts/{id}/touches/{touchId}': { path: { id: number; touchId: number }; response: PeopleContact };
  'GET /devices': { response: DeviceList };
  'POST /devices': { body: DeviceInput; response: DeviceCreated };
  'POST /devices/claims': { body: DeviceClaimInput; response: Device };
  'POST /devices/claims/check': { body: DeviceClaimCheckInput; response: DeviceClaimPreview };
  'DELETE /devices/{id}': { path: { id: number }; response: void };
  'PUT /devices/{id}': { path: { id: number }; body: DeviceInput; response: Device };
  'POST /devices/{id}/pin-unlock': { path: { id: number }; response: Device };
  'POST /devices/{id}/rotate': { path: { id: number }; response: DeviceCreated };
  'GET /fitness/coming': { query: { personId: number }; response: FitnessComing };
  'GET /fitness/exercises': { query: { personId: number }; response: FitnessExercises };
  'GET /fitness/history': { query: { exercise: string; personId: number }; response: FitnessHistory };
  'GET /fitness/next': { query: { day?: string; kind: 'run' | 'lift'; personId: number; regularId?: number }; response: FitnessNext };
  'POST /fitness/next/after': { body: FitnessNextAfterInput; response: FitnessNextAfter };
  'PUT /fitness/plan/{personId}': { path: { personId: number }; body: FitnessPlanInput; response: FitnessPlan };
  'GET /fitness/plates': { query: { tenths: number }; response: FitnessPlates };
  'GET /fitness/regulars': { query?: { personId?: number }; response: FitnessRegulars };
  'POST /fitness/regulars': { body: FitnessRegularInput; response: FitnessRegular };
  'DELETE /fitness/regulars/{id}': { path: { id: number }; response: void };
  'PUT /fitness/regulars/{id}': { path: { id: number }; body: FitnessRegularEdit; response: FitnessRegular };
  'GET /fitness/sessions': { query?: { personId?: number }; response: FitnessSessions };
  'POST /fitness/sessions': { body: FitnessSessionInput; response: FitnessSession };
  'DELETE /fitness/sessions/{id}': { path: { id: number }; response: void };
  'POST /fitness/sessions/{id}/finish': { path: { id: number }; response: FitnessWorkoutDetail };
  'POST /fitness/sessions/{id}/lifts': { path: { id: number }; body: FitnessSessionLiftInput; response: FitnessSession };
  'POST /fitness/sessions/{id}/lifts/{name}/sets': { path: { id: number; name: string }; response: FitnessSession };
  'DELETE /fitness/sessions/{id}/lifts/{order}': { path: { id: number; order: number }; response: FitnessSession };
  'POST /fitness/sessions/{id}/lifts/{order}/move': { path: { id: number; order: number }; body: FitnessSessionLiftMove; response: FitnessSession };
  'DELETE /fitness/sessions/{id}/sets/{n}': { path: { id: number; n: number }; response: FitnessSession };
  'PATCH /fitness/sessions/{id}/sets/{n}': { path: { id: number; n: number }; body: FitnessSessionSetInput; response: FitnessSession };
  'GET /fitness/strength': { query?: { personId?: number }; response: FitnessStrengthList };
  'GET /fitness/week': { query?: { day?: string }; response: FitnessWeek };
  'GET /fitness/workouts': { query?: { from?: string; personId?: number; to?: string }; response: FitnessWorkouts };
  'POST /fitness/workouts': { body: FitnessWorkoutInput; response: FitnessWorkoutDetail };
  'POST /fitness/workouts/import': { body: FitnessWorkoutImport; response: FitnessWorkoutDetail };
  'DELETE /fitness/workouts/{id}': { path: { id: number }; response: void };
  'GET /fitness/workouts/{id}': { path: { id: number }; response: FitnessWorkoutDetail };
  'PUT /fitness/workouts/{id}': { path: { id: number }; body: FitnessWorkoutEdit; response: FitnessWorkoutDetail };
  'GET /goal-containers': { query?: { state?: 'live' | 'put_away' | 'all' }; response: GoalContainerList };
  'POST /goal-containers': { body: GoalContainerInput; response: GoalContainer };
  'GET /goal-containers/{id}': { path: { id: number }; response: GoalContainerDetail };
  'PUT /goal-containers/{id}': { path: { id: number }; body: GoalContainerChange; response: GoalContainer };
  'GET /goal-containers/{id}/entries': { path: { id: number }; query?: { from?: string; to?: string }; response: GoalEntryList };
  'DELETE /goal-containers/{id}/put-away': { path: { id: number }; response: GoalContainer };
  'PUT /goal-containers/{id}/put-away': { path: { id: number }; response: GoalContainer };
  'GET /goal-entries': { query?: { from?: string; personId?: number; to?: string }; response: GoalEntryList };
  'DELETE /goal-entries/{id}': { path: { id: number }; response: GoalEntry };
  'GET /goal-series': { query: { ids: string; span?: 'period' | 'year' | 'all' }; response: GoalSeriesList };
  'GET /goal-series/{id}': { path: { id: number }; query?: { span?: 'period' | 'year' | 'all' }; response: GoalDetail };
  'GET /goal-skips': { query: { goalId: number }; response: GoalSkipList };
  'POST /goal-skips': { body: GoalSkipInput; response: GoalSkip };
  'DELETE /goal-skips/{id}': { path: { id: number }; response: void };
  'GET /goal-types': { response: GoalTypeList };
  'POST /goal-types/{key}/check': { path: { key: string }; body: GoalSourcePick; response: GoalSourceCheck };
  'GET /goal-types/{key}/fields/{field}/choices': { path: { field: string; key: string }; response: GoalChoiceList };
  'GET /goals': { query?: { containerId?: number; from?: string; module?: string; personId?: number; state?: 'active' | 'done' | 'closed' | 'archived'; to?: string }; response: GoalList };
  'POST /goals': { body: GoalNew; response: GoalDetail };
  'GET /goals/plus': { response: GoalPlusList };
  'DELETE /goals/{id}': { path: { id: number }; response: void };
  'GET /goals/{id}': { path: { id: number }; response: GoalDetail };
  'PATCH /goals/{id}': { path: { id: number }; body: GoalChange; response: GoalDetail };
  'GET /goals/{id}/entries': { path: { id: number }; query?: { from?: string; to?: string; trackId?: number }; response: GoalEntryList };
  'POST /goals/{id}/entries': { path: { id: number }; body: GoalEntryLog; response: GoalEntry };
  'PUT /goals/{id}/steps/{stepId}': { path: { id: number; stepId: number }; body: GoalStepSet; response: GoalDetail };
  'GET /health': { response: Health };
  'GET /house': { response: House };
  'GET /house/cameras/{id}/snapshot': { path: { id: string }; response: Blob };
  'PUT /house/doors/{id}': { path: { id: string }; body: HouseLockInput; response: House };
  'PUT /house/garage': { body: HouseGarageInput; response: House };
  'PUT /house/lights/{id}': { path: { id: string }; body: HouseOnOff; response: House };
  'GET /house/link': { response: void };
  'GET /house/link/status': { response: HouseLinkStatus };
  'DELETE /house/link/token': { response: void };
  'GET /house/link/token': { response: HouseLinkTokenState };
  'POST /house/link/token': { response: HouseLinkTokenMade };
  'PUT /house/rooms/{id}/lights': { path: { id: string }; body: HouseOnOff; response: House };
  'POST /house/scenes/{id}/run': { path: { id: string }; response: House };
  'PUT /house/speakers/{id}': { path: { id: string }; body: HouseSpeakerInput; response: House };
  'PUT /house/switches/{id}': { path: { id: string }; body: HouseOnOff; response: House };
  'PUT /house/thermostat': { body: HouseThermostatInput; response: House };
  'GET /house/things': { response: HouseThingList };
  'PUT /house/things/{id}': { path: { id: string }; body: HouseThingInput; response: House };
  'POST /house/vacuums/{id}/clean': { path: { id: string }; body: HouseVacuumClean; response: House };
  'DELETE /house/vacuums/{id}/map': { path: { id: string }; response: HouseVacuumRooms };
  'GET /house/vacuums/{id}/map': { path: { id: string }; response: Blob };
  'PUT /house/vacuums/{id}/map': { path: { id: string }; body: HouseVacuumMapInput; response: HouseVacuumRooms };
  'GET /house/vacuums/{id}/rooms': { path: { id: string }; response: HouseVacuumRooms };
  'PUT /house/vacuums/{id}/rooms': { path: { id: string }; body: HouseVacuumRoomsInput; response: HouseVacuumRooms };
  'POST /house/vacuums/{id}/run': { path: { id: string }; body: HouseVacuumRun; response: House };
  'GET /idle/photos': { response: IdlePhotos };
  'GET /idle/photos/{id}/image': { path: { id: string }; query?: { size?: 'small' | 'medium' | 'large' }; response: Blob };
  'GET /idle/settings': { response: IdleSettings };
  'PUT /idle/settings': { body: IdleSettings; response: IdleSettings };
  'GET /integrations': { response: IntegrationList };
  'GET /integrations/immich/albums': { response: IdleAlbums };
  'GET /integrations/immich/albums/{id}/preview': { path: { id: string }; response: IdlePreview };
  'GET /integrations/immich/albums/{id}/preview/photos/{photoId}/image': { path: { id: string; photoId: string }; response: Blob };
  'GET /integrations/states': { response: ConnectionStateList };
  'PUT /integrations/{key}': { path: { key: string }; body: IntegrationInput; response: Integration };
  'DELETE /integrations/{key}/accounts/{personId}': { path: { key: string; personId: number }; response: Integration };
  'POST /integrations/{key}/authorize': { path: { key: string }; body: IntegrationAuthorizeInput; response: IntegrationAuthorize };
  'GET /integrations/{key}/authorize/callback': { path: { key: string }; query?: { code?: string; error?: string; state?: string }; response: void };
  'POST /integrations/{key}/check': { path: { key: string }; response: Integration };
  'GET /integrations/{key}/fields/{field}/choices': { path: { field: string; key: string }; response: IntegrationChoiceList };
  'GET /integrations/{key}/holds/{id}': { path: { id: string; key: string }; response: IntegrationHeldList };
  'DELETE /integrations/{key}/secrets/{name}': { path: { key: string; name: string }; response: Integration };
  'PUT /integrations/{key}/secrets/{name}': { path: { key: string; name: string }; body: IntegrationSecretInput; response: Integration };
  'POST /integrations/{key}/sync': { path: { key: string }; response: Integration };
  'POST /integrations/{key}/test': { path: { key: string }; response: IntegrationTest };
  'GET /lists': { response: ListSummaries };
  'POST /lists': { body: MakeList; response: ListSummary };
  'DELETE /lists/{id}': { path: { id: number }; response: void };
  'GET /lists/{id}': { path: { id: number }; response: ListDetail };
  'PATCH /lists/{id}': { path: { id: number }; body: ChangeList; response: ListSummary };
  'DELETE /lists/{id}/done': { path: { id: number }; response: ListsCleared };
  'POST /lists/{id}/items': { path: { id: number }; body: AddListItem; response: ListItem };
  'DELETE /lists/{id}/items/{itemId}': { path: { id: number; itemId: number }; response: void };
  'PATCH /lists/{id}/items/{itemId}': { path: { id: number; itemId: number }; body: ChangeListItem; response: ListItem };
  'DELETE /lists/{id}/items/{itemId}/done': { path: { id: number; itemId: number }; response: void };
  'PUT /lists/{id}/items/{itemId}/done': { path: { id: number; itemId: number }; response: void };
  'GET /log': { query: { before?: number; limit?: number; personId: number }; response: PersonLog };
  'PUT /log/seen': { body: PersonLogSeenInput; response: PersonLogSeen };
  'GET /logs': { query?: { code?: string; kind?: string; level?: string; limit?: number; module?: string; q?: string; source?: 'api' | 'sync' | 'service'; subject?: string }; response: LogList };
  'GET /logs/export': { query?: { code?: string; kind?: string; level?: string; module?: string; q?: string; source?: 'api' | 'sync' | 'service'; subject?: string }; response: Blob };
  'GET /made-boards': { response: MadeBoardList };
  'POST /made-boards': { body: MadeBoardInput; response: MadeBoard };
  'DELETE /made-boards/{key}': { path: { key: string }; response: void };
  'PUT /made-boards/{key}': { path: { key: string }; body: MadeBoardRename; response: MadeBoard };
  'POST /meals/groceries/from-recipe': { body: AddMealRecipeToList; response: MealRecipeAdded };
  'GET /meals/plan': { query: { from: string; to: string }; response: MealPlan };
  'POST /meals/plan/copy': { body: CopyMealPlanWeek; response: MealPlanCopy };
  'DELETE /meals/plan/{date}': { path: { date: string }; response: void };
  'PUT /meals/plan/{date}': { path: { date: string }; body: SetMealPlanDay; response: MealPlanDay };
  'PUT /meals/plan/{date}/servings': { path: { date: string }; body: SetMealPlanServings; response: MealPlanDay };
  'PUT /meals/prep/{id}/person': { path: { id: number }; body: GiveMealPrep; response: MealPlanPrep };
  'GET /meals/recipes': { response: MealRecipeList };
  'GET /meals/recipes/{id}': { path: { id: number }; query?: { servings?: number }; response: MealRecipe };
  'GET /meals/recipes/{id}/image': { path: { id: number }; query?: { size?: 'card' | 'full' }; response: Blob };
  'PUT /meals/recipes/{id}/ours': { path: { id: number }; body: SetMealRecipeOurs; response: MealRecipe };
  'GET /meals/stock': { response: MealStockList };
  'POST /meals/stock': { body: AddMealStock; response: MealStockItem };
  'PUT /meals/stock/{id}/count': { path: { id: number }; body: CountMealStock; response: MealStockItem };
  'GET /modules': { response: ModuleList };
  'PUT /modules/{id}': { path: { id: string }; body: ModuleInput; response: ModuleList };
  'GET /modules/{id}/settings': { path: { id: string }; response: ModuleSettings };
  'PUT /modules/{id}/settings': { path: { id: string }; body: ModuleSettings; response: ModuleSettings };
  'GET /modules/{id}/uses': { path: { id: string }; response: Uses };
  'GET /money/accounts': { response: MoneyAccounts };
  'GET /money/budget': { response: MoneyBudget };
  'GET /money/categories': { response: MoneyCategoryKinds };
  'GET /money/categories/{ref}': { path: { ref: string }; response: MoneyCategoryMoney };
  'PUT /money/categories/{ref}/kind': { path: { ref: string }; body: MoneyCategoryKindInput; response: MoneyCategoryKinds };
  'GET /money/checkin': { query?: { month?: string }; response: MoneyCheckin };
  'POST /money/checkin/{month}/finish': { path: { month: string }; response: void };
  'PUT /money/checkin/{month}/notes/{step}': { path: { month: string; step: 'goals' | 'budget' | 'savings' | 'waiting' }; body: MoneyCheckinNoteInput; response: void };
  'GET /money/coming': { response: MoneyComing };
  'GET /money/kid': { query?: { personId?: number }; response: MoneyKid };
  'GET /money/review': { response: MoneyReview };
  'GET /movies/films': { query?: { limit?: number; q?: string; shelf?: 'new' | 'home' | 'coming' | 'waiting' | 'friday' }; response: FilmList };
  'GET /movies/films/{id}': { path: { id: number }; response: FilmDetail };
  'POST /movies/films/{id}/ask': { path: { id: number }; response: FilmDetail };
  'POST /movies/films/{id}/no': { path: { id: number }; response: FilmDetail };
  'GET /movies/films/{id}/poster': { path: { id: number }; response: Blob };
  'POST /movies/films/{id}/retry': { path: { id: number }; response: FilmDetail };
  'POST /movies/films/{id}/yes': { path: { id: number }; response: FilmDetail };
  'GET /movies/friday': { response: Friday };
  'PUT /movies/friday': { body: FridayInput; response: Friday };
  'GET /movies/seerr-users': { response: SeerrUsers };
  'PUT /movies/seerr-users/{id}': { path: { id: number }; body: SeerrUserMap; response: SeerrUser };
  'GET /news/headlines': { query?: { count?: number; source?: string }; response: NewsHeadlines };
  'DELETE /notices': { query: { subject?: string; type: string }; response: void };
  'GET /notices': { response: NoticeList };
  'POST /notices': { body: NoticeInput; response: Notice };
  'DELETE /notices/{id}': { path: { id: number }; response: void };
  'GET /outputs': { response: OutputList };
  'GET /outputs/read': { query: { ask: string }; response: OutputReadList };
  'GET /outputs/readers': { query: { ask: string }; response: OutputReaders };
  'GET /people': { response: PersonList };
  'POST /people': { body: PersonInput; response: PersonDetail };
  'GET /people/details': { response: PersonDetailList };
  'DELETE /people/{id}': { path: { id: number }; response: void };
  'PUT /people/{id}': { path: { id: number }; body: PersonInput; response: PersonDetail };
  'DELETE /people/{id}/pin': { path: { id: number }; response: void };
  'PUT /people/{id}/pin': { path: { id: number }; body: SetPin; response: void };
  'GET /pillars': { response: PillarList };
  'GET /plus': { response: PlusActions };
  'PUT /plus': { body: PlusActions; response: PlusActions };
  'GET /projects': { response: Projects };
  'POST /projects': { body: ProjectNew; response: Project };
  'GET /projects/templates': { response: ProjectTemplates };
  'DELETE /projects/templates/{id}': { path: { id: number }; response: void };
  'GET /projects/templates/{id}': { path: { id: number }; response: ProjectTemplateDetail };
  'PATCH /projects/templates/{id}': { path: { id: number }; body: ProjectTemplateChange; response: ProjectTemplate };
  'PUT /projects/templates/{id}/lists': { path: { id: number }; body: ProjectTemplateLists; response: ProjectTemplateDetail };
  'PATCH /projects/{id}': { path: { id: number }; body: ProjectChange; response: ProjectChanged };
  'POST /projects/{id}/goals': { path: { id: number }; body: ProjectGoal; response: void };
  'DELETE /projects/{id}/goals/{seriesId}': { path: { id: number; seriesId: number }; response: void };
  'POST /projects/{id}/guests': { path: { id: number }; body: ProjectGuestInput; response: void };
  'DELETE /projects/{id}/guests/{contactId}': { path: { contactId: number; id: number }; response: void };
  'POST /projects/{id}/lists': { path: { id: number }; body: ProjectListNew; response: ProjectList };
  'DELETE /projects/{id}/lists/{listId}': { path: { id: number; listId: number }; response: void };
  'PATCH /projects/{id}/lists/{listId}': { path: { id: number; listId: number }; body: ProjectListChange; response: ProjectList };
  'POST /projects/{id}/lists/{listId}/back': { path: { id: number; listId: number }; response: ProjectList };
  'PUT /projects/{id}/money': { path: { id: number }; body: ProjectMoneyInput; response: void };
  'DELETE /projects/{id}/money/{ref}': { path: { id: number; ref: string }; response: void };
  'PUT /projects/{id}/state': { path: { id: number }; body: ProjectState; response: Project };
  'POST /projects/{id}/template': { path: { id: number }; body: ProjectTemplateSave; response: ProjectTemplate };
  'GET /push': { response: Push };
  'POST /push/deliveries': { body: PushFetch; response: PushLine };
  'DELETE /push/subscription': { response: void };
  'PUT /push/subscription': { body: PushSubscribe; response: Push };
  'GET /push/subscriptions': { response: PushPhones };
  'DELETE /push/subscriptions/{id}': { path: { id: number }; response: void };
  'GET /rewards': { response: RewardShop };
  'POST /rewards': { body: RewardInput; response: Reward };
  'PUT /rewards/order': { body: RewardOrder; response: Rewards };
  'GET /rewards/redemptions': { query?: { limit?: number }; response: Redemptions };
  'DELETE /rewards/redemptions/{id}': { path: { id: number }; response: Redemption };
  'POST /rewards/redemptions/{id}/refund': { path: { id: number }; response: Redemption };
  'POST /rewards/spin': { body: RewardChoice; response: RedemptionResult };
  'DELETE /rewards/{id}': { path: { id: number }; response: void };
  'PUT /rewards/{id}': { path: { id: number }; body: RewardInput; response: Reward };
  'POST /rewards/{id}/buy': { path: { id: number }; body: RewardChoice; response: RedemptionResult };
  'GET /session': { response: Session };
  'GET /session/claim': { response: DeviceClaimState };
  'POST /session/claim': { response: DeviceClaim };
  'POST /session/claim/finish': { response: void };
  'POST /session/device': { body: EnrollDevice; response: void };
  'POST /session/face': { body: StartFaceSession; response: Session };
  'PUT /session/lock': { body: ScreenLock; response: Session };
  'DELETE /session/pin': { response: void };
  'POST /session/pin': { body: StartPinSession; response: Session };
  'POST /session/setup': { body: SetupInput; response: Session };
  'POST /session/setup/check': { body: SetupCheckInput; response: SetupCheck };
  'GET /settings': { response: Settings };
  'PUT /settings': { body: SettingsInput; response: Settings };
  'POST /speech/say': { body: SpeechSay; response: Blob };
  'GET /stars': { response: StarBank };
  'POST /stars/adjust': { body: StarAdjust; response: StarEntry };
  'GET /stars/ledger': { query?: { limit?: number }; response: StarLedger };
  'GET /stars/rules': { response: StarRules };
  'PUT /stars/rules': { body: StarRules; response: StarRules };
  'GET /stocks/quotes': { query?: { symbols?: string }; response: StockQuotes };
  'GET /sun': { response: Sun };
  'GET /tasks': { query?: { personId?: number }; response: TaskList };
  'POST /tasks': { body: TaskInput; response: Task };
  'DELETE /tasks/{id}': { path: { id: number }; response: void };
  'PATCH /tasks/{id}': { path: { id: number }; body: TaskChange; response: Task };
  'GET /themes': { response: Themes };
  'POST /themes': { body: ThemeCopyInput; response: Themes };
  'DELETE /themes/shown': { response: void };
  'PUT /themes/shown': { body: ThemeShownInput; response: Themes };
  'DELETE /themes/{key}': { path: { key: string }; response: void };
  'PUT /themes/{key}': { path: { key: string }; body: ThemeCustomInput; response: Themes };
  'DELETE /themes/{key}/run': { path: { key: string }; response: void };
  'PUT /themes/{key}/run': { path: { key: string }; body: ThemeRun; response: Themes };
  'GET /today/day': { query: { personId: number }; response: PersonDay };
  'GET /today/leave-times': { response: LeaveTimes };
  'GET /today/tomorrow': { response: TomorrowPlan };
  'GET /todos': { query?: { date?: string; personId?: number; source?: 'chore' | 'task' | 'mealPrep' | 'goal' | 'list' }; response: TodoList };
  'DELETE /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' | 'list' }; query?: { date?: string }; response: TodoResult };
  'PUT /todos/{source}/{id}/done': { path: { id: string; source: 'chore' | 'task' | 'mealPrep' | 'goal' | 'list' }; query?: { date?: string }; body: TodoTickInput; response: TodoResult };
  'GET /tokens': { response: ApiTokenList };
  'POST /tokens': { body: ApiTokenInput; response: ApiTokenCreated };
  'DELETE /tokens/{id}': { path: { id: number }; response: void };
  'GET /visibility': { response: Visibility };
  'DELETE /visibility/{thing}': { path: { thing: string }; response: void };
  'PUT /visibility/{thing}': { path: { thing: string }; body: VisibilityInput; response: Visibility };
  'GET /visibility/{thing}/uses': { path: { thing: string }; response: Uses };
  'POST /voice/confirm': { body: VoiceConfirm; response: VoiceConfirmed };
  'POST /voice/hear': { body: VoiceHear; response: VoiceProposal };
  'POST /voice/listen': { response: VoiceListened };
  'GET /weather': { response: Weather };
}

// The routes that answer bytes, not JSON: `apiBlob()` takes these and `api()` takes
// the rest.
export type BytesRoute =
  | 'GET /house/cameras/{id}/snapshot'
  | 'GET /house/vacuums/{id}/map'
  | 'GET /idle/photos/{id}/image'
  | 'GET /integrations/immich/albums/{id}/preview/photos/{photoId}/image'
  | 'GET /logs/export'
  | 'GET /meals/recipes/{id}/image'
  | 'GET /movies/films/{id}/poster'
  | 'POST /speech/say';
export type JsonRoute = Exclude<keyof Routes, BytesRoute>;

// What each write makes stale: the topics its operation declares with kit.Tells
// or kit.Touches. `useChange` reads the queries under them again once the
// change has been made, and every other screen is told the same by the server.
export const routeTopics: { readonly [R in keyof Routes]?: readonly string[] } = {
  'PUT /away': ['session'],
  'DELETE /boards/{key}': ['dashboard'],
  'PUT /boards/{key}': ['dashboard'],
  'POST /calendar/events': ['calendar', 'today'],
  'DELETE /calendar/events/{id}': ['calendar', 'today'],
  'PUT /calendar/events/{id}': ['calendar', 'today'],
  'PUT /calendar/feeds/{id}': ['calendar', 'today'],
  'PUT /calendar/sounds': ['calendar'],
  'POST /chores/jobs': ['chores', 'todos', 'people'],
  'PUT /chores/jobs/order': ['chores', 'todos'],
  'DELETE /chores/jobs/{id}': ['chores', 'todos', 'people'],
  'PUT /chores/jobs/{id}': ['chores', 'todos', 'people'],
  'DELETE /chores/jobs/{id}/done': ['chores', 'todos', 'stars', 'people'],
  'PUT /chores/jobs/{id}/done': ['chores', 'todos', 'stars', 'people'],
  'DELETE /chores/ticks/{id}': ['chores', 'todos', 'stars', 'people'],
  'POST /chores/trips': ['chores', 'todos', 'calendar', 'people'],
  'DELETE /chores/trips/{id}': ['chores', 'todos', 'calendar', 'people'],
  'PUT /chores/trips/{id}': ['chores', 'todos', 'calendar', 'people'],
  'POST /contacts': ['contacts', 'calendar', 'today'],
  'DELETE /contacts/{id}': ['contacts', 'calendar', 'today', 'lists', 'projects'],
  'PATCH /contacts/{id}': ['contacts', 'calendar', 'today'],
  'PUT /contacts/{id}/dates': ['contacts', 'calendar', 'today'],
  'PUT /contacts/{id}/details': ['contacts'],
  'POST /contacts/{id}/gifts': ['contacts', 'lists'],
  'POST /contacts/{id}/touches': ['contacts'],
  'DELETE /contacts/{id}/touches/{touchId}': ['contacts'],
  'POST /devices': ['devices'],
  'POST /devices/claims': ['devices'],
  'DELETE /devices/{id}': ['devices', 'session', 'push'],
  'PUT /devices/{id}': ['devices', 'session', 'push'],
  'POST /devices/{id}/pin-unlock': ['devices'],
  'POST /devices/{id}/rotate': ['devices', 'push'],
  'PUT /fitness/plan/{personId}': ['fitness'],
  'POST /fitness/regulars': ['fitness'],
  'DELETE /fitness/regulars/{id}': ['fitness'],
  'PUT /fitness/regulars/{id}': ['fitness'],
  'POST /fitness/sessions': ['fitness'],
  'DELETE /fitness/sessions/{id}': ['fitness'],
  'POST /fitness/sessions/{id}/finish': ['fitness'],
  'POST /fitness/sessions/{id}/lifts': ['fitness'],
  'POST /fitness/sessions/{id}/lifts/{name}/sets': ['fitness'],
  'DELETE /fitness/sessions/{id}/lifts/{order}': ['fitness'],
  'POST /fitness/sessions/{id}/lifts/{order}/move': ['fitness'],
  'DELETE /fitness/sessions/{id}/sets/{n}': ['fitness'],
  'PATCH /fitness/sessions/{id}/sets/{n}': ['fitness'],
  'POST /fitness/workouts': ['fitness'],
  'POST /fitness/workouts/import': ['fitness'],
  'DELETE /fitness/workouts/{id}': ['fitness'],
  'PUT /fitness/workouts/{id}': ['fitness'],
  'POST /goal-containers': ['goals', 'todos', 'people'],
  'PUT /goal-containers/{id}': ['goals', 'todos', 'people'],
  'DELETE /goal-containers/{id}/put-away': ['goals', 'todos', 'people'],
  'PUT /goal-containers/{id}/put-away': ['goals', 'todos', 'people'],
  'DELETE /goal-entries/{id}': ['goals', 'todos', 'people'],
  'POST /goal-skips': ['goals', 'todos', 'people'],
  'DELETE /goal-skips/{id}': ['goals', 'todos', 'people'],
  'POST /goals': ['goals', 'todos', 'people'],
  'DELETE /goals/{id}': ['goals', 'todos', 'people'],
  'PATCH /goals/{id}': ['goals', 'todos', 'people'],
  'POST /goals/{id}/entries': ['goals', 'todos', 'people'],
  'PUT /goals/{id}/steps/{stepId}': ['goals', 'todos', 'people'],
  'PUT /house/doors/{id}': ['house'],
  'PUT /house/garage': ['house'],
  'PUT /house/lights/{id}': ['house'],
  'DELETE /house/link/token': ['tokens'],
  'POST /house/link/token': ['tokens'],
  'PUT /house/rooms/{id}/lights': ['house'],
  'POST /house/scenes/{id}/run': ['house'],
  'PUT /house/speakers/{id}': ['house'],
  'PUT /house/switches/{id}': ['house'],
  'PUT /house/thermostat': ['house'],
  'PUT /house/things/{id}': ['house'],
  'POST /house/vacuums/{id}/clean': ['house'],
  'DELETE /house/vacuums/{id}/map': ['house'],
  'PUT /house/vacuums/{id}/map': ['house'],
  'PUT /house/vacuums/{id}/rooms': ['house'],
  'POST /house/vacuums/{id}/run': ['house'],
  'PUT /idle/settings': ['idle'],
  'PUT /integrations/{key}': ['integrations'],
  'DELETE /integrations/{key}/accounts/{personId}': ['integrations'],
  'POST /integrations/{key}/check': ['integrations'],
  'DELETE /integrations/{key}/secrets/{name}': ['integrations'],
  'PUT /integrations/{key}/secrets/{name}': ['integrations'],
  'POST /integrations/{key}/sync': ['integrations'],
  'POST /integrations/{key}/test': ['integrations'],
  'POST /lists': ['lists', 'visibility'],
  'DELETE /lists/{id}': ['lists'],
  'PATCH /lists/{id}': ['lists', 'visibility'],
  'DELETE /lists/{id}/done': ['lists'],
  'POST /lists/{id}/items': ['lists'],
  'DELETE /lists/{id}/items/{itemId}': ['lists'],
  'PATCH /lists/{id}/items/{itemId}': ['lists'],
  'DELETE /lists/{id}/items/{itemId}/done': ['lists'],
  'PUT /lists/{id}/items/{itemId}/done': ['lists'],
  'PUT /log/seen': ['log'],
  'POST /made-boards': ['dashboard', 'visibility', 'modules'],
  'DELETE /made-boards/{key}': ['dashboard', 'visibility', 'modules'],
  'PUT /made-boards/{key}': ['dashboard', 'visibility'],
  'POST /meals/groceries/from-recipe': ['meals', 'lists', 'today'],
  'POST /meals/plan/copy': ['meals', 'today', 'todos', 'people'],
  'DELETE /meals/plan/{date}': ['meals', 'today', 'todos', 'people'],
  'PUT /meals/plan/{date}': ['meals', 'today', 'todos', 'people'],
  'PUT /meals/plan/{date}/servings': ['meals', 'today', 'todos', 'people'],
  'PUT /meals/prep/{id}/person': ['meals', 'todos', 'people'],
  'PUT /meals/recipes/{id}/ours': ['meals'],
  'POST /meals/stock': ['meals'],
  'PUT /meals/stock/{id}/count': ['meals'],
  'PUT /modules/{id}': ['modules', 'todos', 'people'],
  'PUT /modules/{id}/settings': ['modules', 'push'],
  'PUT /money/categories/{ref}/kind': ['money'],
  'POST /money/checkin/{month}/finish': ['money'],
  'PUT /money/checkin/{month}/notes/{step}': ['money'],
  'POST /movies/films/{id}/ask': ['movies', 'notices'],
  'POST /movies/films/{id}/no': ['movies', 'notices'],
  'POST /movies/films/{id}/retry': ['movies', 'notices'],
  'POST /movies/films/{id}/yes': ['movies', 'notices'],
  'PUT /movies/friday': ['movies'],
  'PUT /movies/seerr-users/{id}': ['movies'],
  'DELETE /notices': ['notices'],
  'POST /notices': ['notices'],
  'DELETE /notices/{id}': ['notices'],
  'POST /people': ['people'],
  'DELETE /people/{id}': ['people'],
  'PUT /people/{id}': ['people', 'dashboard'],
  'DELETE /people/{id}/pin': ['people'],
  'PUT /people/{id}/pin': ['people'],
  'PUT /plus': ['plus'],
  'POST /projects': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'meals', 'today'],
  'DELETE /projects/templates/{id}': ['projects'],
  'PATCH /projects/templates/{id}': ['projects'],
  'PUT /projects/templates/{id}/lists': ['projects'],
  'PATCH /projects/{id}': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'today'],
  'POST /projects/{id}/goals': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'today'],
  'DELETE /projects/{id}/goals/{seriesId}': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'today'],
  'POST /projects/{id}/guests': ['projects', 'contacts'],
  'DELETE /projects/{id}/guests/{contactId}': ['projects', 'contacts'],
  'POST /projects/{id}/lists': ['projects', 'lists', 'dashboard', 'today'],
  'DELETE /projects/{id}/lists/{listId}': ['projects', 'lists', 'dashboard', 'today'],
  'PATCH /projects/{id}/lists/{listId}': ['projects', 'lists', 'dashboard', 'today'],
  'POST /projects/{id}/lists/{listId}/back': ['projects', 'lists', 'dashboard', 'today'],
  'PUT /projects/{id}/money': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'today'],
  'DELETE /projects/{id}/money/{ref}': ['projects', 'lists', 'dashboard', 'visibility', 'modules', 'calendar', 'today'],
  'PUT /projects/{id}/state': ['projects', 'lists', 'dashboard', 'modules', 'calendar'],
  'POST /projects/{id}/template': ['projects'],
  'DELETE /push/subscription': ['push'],
  'PUT /push/subscription': ['push'],
  'DELETE /push/subscriptions/{id}': ['push'],
  'POST /rewards': ['chores'],
  'PUT /rewards/order': ['chores'],
  'DELETE /rewards/redemptions/{id}': ['chores', 'stars'],
  'POST /rewards/redemptions/{id}/refund': ['chores', 'stars'],
  'POST /rewards/spin': ['chores', 'stars'],
  'DELETE /rewards/{id}': ['chores'],
  'PUT /rewards/{id}': ['chores'],
  'POST /rewards/{id}/buy': ['chores', 'stars'],
  'POST /session/claim/finish': ['devices', 'push'],
  'POST /session/device': ['push'],
  'PUT /session/lock': ['session'],
  'POST /session/setup': ['devices'],
  'PUT /settings': ['settings', 'session', 'basics', 'today', 'calendar', 'chores', 'stars', 'meals', 'goals', 'todos', 'me', 'themes'],
  'POST /stars/adjust': ['stars', 'chores'],
  'PUT /stars/rules': ['stars', 'chores'],
  'POST /tasks': ['me', 'todos', 'people'],
  'DELETE /tasks/{id}': ['me', 'todos', 'people'],
  'PATCH /tasks/{id}': ['me', 'todos', 'people'],
  'POST /themes': ['themes'],
  'DELETE /themes/shown': ['themes'],
  'PUT /themes/shown': ['themes'],
  'DELETE /themes/{key}': ['themes'],
  'PUT /themes/{key}': ['themes'],
  'DELETE /themes/{key}/run': ['themes'],
  'PUT /themes/{key}/run': ['themes'],
  'DELETE /todos/{source}/{id}/done': ['todos', 'stars', 'chores', 'goals', 'people', 'meals', 'lists'],
  'PUT /todos/{source}/{id}/done': ['todos', 'stars', 'chores', 'goals', 'people', 'meals', 'lists'],
  'POST /tokens': ['tokens'],
  'DELETE /tokens/{id}': ['tokens'],
  'DELETE /visibility/{thing}': ['visibility', 'modules', 'todos', 'people', 'dashboard', 'log', 'calendar', 'chores', 'goals', 'contacts', 'projects', 'house', 'movies', 'fitness', 'money', 'me', 'idle'],
  'PUT /visibility/{thing}': ['visibility', 'modules', 'todos', 'people', 'dashboard', 'log', 'calendar', 'chores', 'goals', 'contacts', 'projects', 'house', 'movies', 'fitness', 'money', 'me', 'idle'],
  'POST /voice/confirm': ['meals', 'today', 'me', 'todos', 'people'],
};

// The reads whose answer is the same for every reader of a screen: kit.SameForEveryone.
// What they answered stays on screen when the person signed in changes; every
// other answer is dropped at once.
export const routesSameForEveryone: ReadonlySet<keyof Routes> = new Set<keyof Routes>([
  'GET /health',
  'GET /news/headlines',
  'GET /plus',
  'GET /stocks/quotes',
  'GET /sun',
  'GET /themes',
  'GET /weather',
]);
