/** Coordinates HTMLAudioElement playback so only one player plays at a time. */
let currentAudio: HTMLAudioElement | null = null;

export const claimAudioPlayback = (element: HTMLAudioElement): void => {
  if (currentAudio && currentAudio !== element && !currentAudio.paused) {
    currentAudio.pause();
  }
  currentAudio = element;
};

export const releaseAudioPlayback = (element: HTMLAudioElement): void => {
  if (currentAudio === element) {
    currentAudio = null;
  }
};
