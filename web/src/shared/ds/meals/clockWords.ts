/**
"17:30" as "5:30 PM".
*/
export function clockWords(time: string): string {
  const [hours = 0, minutes = 0] = time.split(':').map(Number);
  const hour = hours % 12 === 0 ? 12 : hours % 12;
  return `${hour}:${String(minutes).padStart(2, '0')} ${hours < 12 ? 'AM' : 'PM'}`;
}

/**
A prep step in words: "Start" at 09:00 is "Start by 9:00 AM"; with no time it is only its note.
*/
export function prepWords(step: { note: string; atTime?: string }): string {
  return step.atTime ? `${step.note} by ${clockWords(step.atTime)}` : step.note;
}
