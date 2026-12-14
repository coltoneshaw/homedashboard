type Listener = (event: Event) => void;

/**
Stands in for the browser's EventSource. A test reaches the stream the code
under test opened through `FakeEventSource.latest()` and plays the server:
`emit('change', {...})`, `emit('open')`, `emit('error')`.
*/
export class FakeEventSource {
  static instances: FakeEventSource[] = [];

  static latest(): FakeEventSource {
    const latest = this.instances.at(-1);
    if (latest === undefined) throw new Error('no event stream was opened');
    return latest;
  }

  private readonly listeners = new Map<string, Set<Listener>>();
  readonly url: string;
  closed = false;

  constructor(url: string | URL) {
    this.url = String(url);
    FakeEventSource.instances.push(this);
  }

  addEventListener(type: string, listener: Listener): void {
    const set = this.listeners.get(type) ?? new Set<Listener>();
    set.add(listener);
    this.listeners.set(type, set);
  }

  removeEventListener(type: string, listener: Listener): void {
    this.listeners.get(type)?.delete(listener);
  }

  close(): void {
    this.closed = true;
  }

  /**
  Delivers one event. With data it is a message carrying that data as JSON,
  the way the server sends it; a string is sent as it is.
  */
  emit(type: string, data?: unknown): void {
    const event =
      data === undefined
        ? new Event(type)
        : new MessageEvent(type, { data: typeof data === 'string' ? data : JSON.stringify(data) });
    const listeners = this.listeners.get(type) ?? [];
    for (const listener of listeners) listener(event);
  }
}
