/**
The design system: the one place wall screens get their look from. Import
from here and nowhere deeper (`import { TickRow } from '@/shared/ds'`); the
folders behind this file are free to move. Every part listed here is shown,
with when to use it, on the /design page.
*/

// Theme: one provider, one set of tokens, the seasonal presets.
export { ThemedMantine } from './theme/ThemedMantine';
export { everyday, presetOf, presets } from './theme/presets';
export type { WallPreset } from './theme/presets';
export {
  adminAsideWide,
  countsRowWide,
  fitToScreen,
  personColours,
  searchListTall,
  soundBasis,
  soundBorder,
  soundSize,
} from './theme/tokens';

// Bases: what every screen is built from. A screen says what a thing is
// for, and the look follows.
export { Badge } from './base/Badge';
export { Button } from './base/Button';
export { Callout } from './base/Callout';
export { FailCallout } from './base/FailCallout';
export { Facts } from './base/Facts';
export { DataTable } from './base/DataTable';
export { ConfirmDialog, Dialog } from './base/Dialog';
export { presetOfLook, presetOfTheme } from './theme/customPreset';
export { framedParameter } from './theme/framedParameter';
export { Expander } from './base/Expander';
export { lookColors, shadesOf } from './theme/lookColors';
export { illegible } from './theme/legible';
export { Filters } from './base/Filters';
export type { FilterField } from './base/Filters';
export { SidePanel } from './base/SidePanel';
export { Form } from './base/Form';
export type { FormField } from './base/Form';
export { isSameRepeat } from './base/repeat';
export { Icon } from './base/Icon';
export type { IconPicture } from './base/Icon';
export { IconButton } from './base/IconButton';
export { ReadWords } from './base/Reading';
export { ReadingContext } from './base/readingContext';
export type { Reading } from './base/readingContext';
export { NumberField } from './base/NumberField';
export { PressRow } from './base/PressRow';
export { TextLink } from './base/TextLink';
export { Panel } from './base/Panel';
export { Text } from './base/Text';
export { Title } from './base/Title';
export { Figure } from './base/Figure';
export { NumbersHiddenContext, useIsNumbersHidden } from './base/numbersHidden';

// Lists: the rows of a list tile, and how many fit.
export { ListRow } from './lists/ListRow';
export { RowList } from './lists/RowList';
export { FitCard, FitList, FitPoster } from './lists/FitList';
export { rowsForSize } from './lists/rowsForSize';
export { countOf } from '@/lib/words';
export { CategoryBars } from './lists/CategoryBars';

// Navigation: choosing a view and stepping through time in a page header.
export { PeriodLabel } from './nav/PeriodLabel';
export { PeriodNav } from './nav/PeriodNav';
export { ViewSwitcher } from './nav/ViewSwitcher';

// Layout: the frame of a screen.
export { pick } from './internal/pick';
export { Sheet } from './layout/Sheet';
export { PopOut } from './layout/PopOut';
export { ScrollPanel } from './layout/ScrollPanel';
export { holdArranging } from './layout/arranging';
export { flushMeasures } from './layout/measureQueue';
export type { DayStripTone } from './layout/DayStrip';
export { Tile } from './layout/Tile';
export { CountDot } from './layout/CountDot';
export { TileClaimContext, TileFrameContext } from './layout/tileFrame';
export type { TileClaim, TileFrame } from './layout/tileFrame';
export { everySize, tileSpan } from './layout/tileSize';
export type { TileSize } from './layout/tileSize';
export { FlowBar } from './layout/FlowBar';
export { PageDots } from './layout/PageDots';
export { TileGrid } from './layout/TileGrid';
export {
  claimRows,
  FIT_QUERY,
  packPlaces,
  pagedRows,
  pagesOf,
  planBoard,
  rowsFor,
  rowsShown,
} from './layout/boardFit';
export type { Offer, Plan, Room, Shape } from './layout/boardFit';
export { FittedSizeContext } from './layout/fittedSize';
export { Dock } from './layout/Dock';
export type { DockItem } from './layout/Dock';
export { Notice } from './layout/Notice';
export { PageBar } from './layout/PageBar';
export { SchemeToggle } from './layout/SchemeToggle';
export { ScrollList } from './layout/ScrollList';
export { WallHeader } from './layout/WallHeader';
export type { DockAdd } from './layout/DockAdd';
export { WallScreen } from './layout/WallScreen';

// People.
export { FacePicker } from './people/FacePicker';
export { WhoDialog } from './people/WhoDialog';
export { PersonAvatar } from './people/PersonAvatar';
export { FaceRow } from './people/FaceRow';
export { PersonCard } from './people/PersonCard';
export { MoreForParents } from './people/MoreForParents';
export { PinPad } from './people/PinPad';

// Tasks.
export { TaskListBlock } from './tasks/TaskListBlock';
export { taskSays } from './tasks/taskSays';
export { TickRow } from './tasks/TickRow';
export { ActionRow } from './tasks/ActionRow';

// Calendar.
export { ComingUp } from './calendar/ComingUp';
export { DaySchedule } from './calendar/DaySchedule';
export { datePictures, dateKindOf, type DateKind } from './calendar/datePictures';
export { EventLine, type DayLine } from './calendar/EventLine';
export { DayPopOut } from './calendar/DayPopOut';
export { MonthGrid } from './calendar/MonthGrid';
export { RollingGrid } from './calendar/RollingGrid';
export { DaySquares } from './calendar/DaySquares';
export { StepNav } from './calendar/StepNav';
export { WeekAgenda } from './calendar/WeekAgenda';
export { WeekAhead } from './calendar/WeekAhead';
export { WeekStrip } from './calendar/WeekStrip';

// Progress: one drawing per kind of goal.
export { Barbell } from './progress/Barbell';
export { DotLine } from './progress/DotLine';
export { BigNumber } from './progress/BigNumber';
export { writeNumber } from './progress/writeNumber';
export type { NumberUnit } from './progress/writeNumber';
export { flowColour, limitFill, limitMark, seriesColour } from './progress/chartColours';
export { Countdown } from './progress/Countdown';
export { Filling } from './progress/Filling';
export { CountStrip } from './progress/CountStrip';
export { Ladder } from './progress/Ladder';
export { MarkRow } from './progress/MarkRow';
export { PaceBar } from './progress/PaceBar';
export { ValueBars } from './progress/ValueBars';
export { Ring } from './progress/Ring';
export { GlanceLines, GlanceNumber, GlanceRing } from './progress/Glance';
export { Segments } from './progress/Segments';
export { StepList } from './progress/StepList';
export { Steps } from './progress/Steps';
export { StarRow } from './progress/StarRow';

// Meals.
export { DinnerBlock } from './meals/DinnerBlock';
export { StockList } from './meals/StockList';
export { GroceryList } from './meals/GroceryList';
export { ThingList } from './lists/ThingList';
export type { ThingItem, ThingListWords } from './lists/ThingList';
export { DinnerPicker } from './meals/DinnerPicker';
export { MealCard } from './meals/MealCard';
export { MealSheet } from './meals/MealSheet';
export { MealWeek } from './meals/MealWeek';
export { DayCards } from './meals/DayCards';
export { MoreLine } from './layout/MoreLine';
export { useDropsWhenCut } from './layout/useDropsWhenCut';
export { useFitting } from './layout/useFitting';

// Rewards: what stars are for.
export { RewardTile } from './rewards/RewardTile';
export { SpinWheel } from './rewards/SpinWheel';
export { StarBank } from './rewards/StarBank';

// Sample data for the design page and tests. Real data comes from the API.
export { samplePeople } from './fixtures/peopleFixtures';
export { Trend } from './progress/Trend';
export type { TrendPoint } from './progress/Trend';
