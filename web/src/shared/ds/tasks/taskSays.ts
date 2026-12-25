/**
What Read to me says for a job row: its name, its stars if it has some, and
whether it is done. One short sentence.
*/
export function taskSays(task: {
  title: string;
  stars?: number | undefined;
  isDone: boolean;
}): string {
  const stars = task.stars ? ` ${String(task.stars)} ${task.stars === 1 ? 'star' : 'stars'}.` : '';
  return `${task.title}.${stars} ${task.isDone ? 'Done.' : 'Not done yet.'}`;
}
