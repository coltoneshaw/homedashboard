import { BoardPage, useNow, usePeopleIds } from '@/shared/board';
import { WallHeader } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import { startingBoard, todayBoard } from './todayBoard';

/**
The Today screen: a board that fills the wall without scrolling. Everything
on it is a widget from another module, so what Today shows is a matter of
arranging, not of code.
*/
export function TodayPage() {
  const now = useNow();
  // Until the people arrive the board has no person cards, never sample ones.
  const personIds = usePeopleIds();
  const defaults = startingBoard(personIds ?? []);
  return (
    <BoardPage
      board={todayBoard.key}
      defaults={defaults}
      header={(arrange, isArranging) => (
        <WallHeader
          time={now.time}
          period={now.period}
          date={now.date}
          shortDate={weekdayShortDay(now.today)}
          pills={[]}
          {...(isArranging ? { actions: arrange } : { aside: arrange })}
        />
      )}
    />
  );
}
