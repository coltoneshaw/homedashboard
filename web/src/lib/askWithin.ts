import { ApiError } from './api';

/**
A read called off and failed once it has waited `ms`, or when the query
itself is called off (`outer`). A read that has not answered by then fails,
so the shell says so and asks again, rather than staying blank. The next ask
is a request of its own.
*/
export async function askWithin<T>(
  ms: number,
  outer: AbortSignal,
  ask: (signal: AbortSignal) => Promise<T>,
): Promise<T> {
  const controller = new AbortController();
  const stop = () => {
    controller.abort();
  };
  outer.addEventListener('abort', stop);
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_resolve, reject) => {
    timer = setTimeout(() => {
      controller.abort();
      reject(new ApiError(0, 'The server did not answer.'));
    }, ms);
  });
  try {
    return await Promise.race([ask(controller.signal), late]);
  } finally {
    clearTimeout(timer);
    outer.removeEventListener('abort', stop);
  }
}
