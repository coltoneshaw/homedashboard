/**
The board engine: what turns a list of modules into dashboards. A module
declares widgets and sheets with `defineWidget`, `defineSheet` and
`defineModule`; a page draws a `Board` inside a `Page`; a widget draws
itself in a `WidgetTile`. Import from here and nowhere deeper.
*/
export { ArrangeButton } from './ArrangeButton';
export { Board } from './Board';
export { PlacedTile } from './PlacedTile';
export { resetBoards, useBoardLayout } from './boardStore';
export { catalogueOf } from './catalogue';
export { fieldSettings } from './fieldSettings';
export { parsePersonSettings } from './personSettings';
export { moduleSettings } from './moduleSettings';
export type { ModuleSettingField } from './moduleSettings';
export { useFrame } from './frame';
export type { BoardSubject } from './frame';
export type { Metric, MetricDay, MetricReading, MetricStanding } from './metric';
export { defineGoalOffer } from './goalOffer';
export { defineGoalTemplate, templateProblems } from './goalTemplate';
export { defineReadyTile, readyTileProblems } from './readyTile';
export type { ReadyAsk, ReadySample, ReadyTile } from './readyTile';
export { defineModule } from './module';
export type { AddAction } from './addAction';
export type { AdminSection, Module } from './module';
export { BoardMenu } from './BoardMenu';
export { GuestsDialog, GuestsList } from './ProjectGuests';
export {
  useBoardTemplates,
  useProjects,
  useProjectState,
  useRemoveTemplate,
  useRenameTemplate,
} from './useBoardTemplates';
export { BoardPage } from './BoardPage';
export { BoardSheet } from './BoardSheet';
export { Page } from './Page';
export { PagesKnown } from './PagesKnown';
export { MoreForParentsLine } from './MoreForParentsLine';
export { ParentGate } from './ParentGate';
export { OffBoard } from './OffBoard';
export { NotFound } from './NotFound';
export { NoticeFaces } from './NoticeFaces';
export { offeredOn } from './offers';
export { createRegistry, useRegistry } from './registry';
export { useAddList } from './useAddList';
export { fullPlusList, movedPlusList, switchedPlusList } from './plusOrder';
export { usePlusList, useSavePlusList } from './usePlusList';
export { RegistryProvider } from './RegistryProvider';
export { ServerlessContext } from './serverless';
export { defineSheet } from './sheet';
export type { SheetProperties } from './sheet';
export { useModuleSwitches, useSwitchModule } from './useModuleSwitches';
export { useCanOpen, useIsModulesKnown } from './useCanOpen';
export { useFamily, usePeopleIds } from './useFamily';
export { useIsPhone } from './useIsPhone';
export { moduleSettingsQuery, useModuleSettings, useSaveModuleSettings } from './useModuleSettings';
export { useAskParent } from './useAskParent';
export { useAskWho } from './useAskWho';
export { resetHere, useHere } from './useHere';
export { resetNumbersHidden } from './useNumbersHidden';
export { followedMetric, useFollowed } from './useFollowed';
export type { FamilyPerson } from './useFamily';
export { useClearNotice, useNoticeList, useRaiseNotice } from './useNotices';
export { SheetHost } from './SheetHost';
export { ComingUpBell } from './notifications/ComingUpBell';
export { useOpenSheet } from './useOpenSheet';
export { useNow } from './useNow';
export { useIdle, useIdleSeconds } from './useIdle';
export { ParentOnly } from './ParentOnly';
export { ParentPlace, ShellRules } from './ParentPlace';
export { resetIdle, setIdle, useIsIdle } from './idle/idleState';
export { AwayScreen } from './away/AwayScreen';
export { useAway, useCanSetAway, useIsAwayWall, useSetAway } from './away/useAway';
export { IdleRoot } from './idle/IdleSeat';
export { resetLeaving } from './leaving';
export {
  readerOf,
  useAdoptSession,
  useEnrollDevice,
  useFinishClaim,
  useSession,
} from './useSession';
export { useMadeBoards } from './useMadeBoards';
export { useShouldShowParentButtons } from './useShouldShowParentButtons';
export { KidGate } from './KidGate';
export { useThemes } from './useThemes';
export { tryTheme } from './triedTheme';
export { defineWidget, noSettings, tileRead } from './widget';
export type {
  Placement,
  SettingsProperties,
  WidgetMakeProperties,
  WidgetProperties,
} from './widget';
export { pickFields, pickKeyOf, pickedOf, settlePicks, wholePick } from './outputs/picks';
export type { PickFields, Picks } from './outputs/picks';
export { WidgetSlot } from './WidgetSlot';
export { WidgetTile } from './WidgetTile';
