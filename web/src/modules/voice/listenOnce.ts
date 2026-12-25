import { MAX_SECONDS, endOfSpeech, level } from './wav';

const TICK_MS = 50;

/**
One sentence being recorded.
*/
export interface Listening {
  /**
  The recording (nothing when it was cancelled), when the speaker stops, `stop` is called or the 15 s cap is reached.
  */
  recording: Promise<Blob | undefined>;
  /**
  Ends the recording now, and lets go of the microphone.
  */
  stop: () => void;
  /**
  Lets go of the microphone and drops what was heard.
  */
  cancel: () => void;
}

/**
Opens the microphone and records one sentence in memory: it ends when the speaker stops (a quiet
second after speech), when `stop` is called, or at 15 s. The recording is a `Blob` in memory only,
never written to storage. `onLevel` gets the loudness (0 to 1) about every 50 ms, for the mark.
*/
export async function listenOnce(onLevel?: (loudness: number) => void): Promise<Listening> {
  const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
  const context = new AudioContext();
  const analyser = context.createAnalyser();
  analyser.fftSize = 1024;
  context.createMediaStreamSource(stream).connect(analyser);
  const recorder = new MediaRecorder(stream);
  const chunks: Blob[] = [];
  const data = new Uint8Array(analyser.fftSize);
  const hasEnded = endOfSpeech();
  let elapsed = 0;
  let isDropped = false;

  const release = () => {
    clearInterval(timer);
    for (const track of stream.getTracks()) track.stop();
    void context.close();
  };

  const recording = new Promise<Blob | undefined>((resolve, reject) => {
    recorder.addEventListener('dataavailable', (event) => {
      chunks.push(event.data);
    });
    recorder.addEventListener('error', () => {
      release();
      reject(new Error('voice: the recording failed'));
    });
    recorder.addEventListener('stop', () => {
      release();
      if (isDropped) {
        chunks.length = 0;
        resolve(undefined);
        return;
      }
      resolve(new Blob(chunks, { type: recorder.mimeType }));
      chunks.length = 0;
    });
  });

  const end = () => {
    if (recorder.state !== 'inactive') recorder.stop();
  };
  const timer = setInterval(() => {
    elapsed += TICK_MS;
    analyser.getByteTimeDomainData(data);
    const loudness = level(data);
    onLevel?.(loudness);
    if (hasEnded(loudness, elapsed) || elapsed >= MAX_SECONDS * 1000) end();
  }, TICK_MS);

  recorder.start();
  return {
    recording,
    stop: end,
    cancel: () => {
      isDropped = true;
      if (recorder.state === 'inactive') release();
      else end();
    },
  };
}
