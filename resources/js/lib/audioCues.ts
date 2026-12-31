type CueKind = 'move' | 'capture' | 'check' | 'castle' | 'promotion' | 'gameOver';

export type AudioCuePlayer = {
    play: (kind: CueKind) => void;
};

const FREQUENCIES: Record<CueKind, number> = {
    move: 440,
    capture: 330,
    check: 520,
    castle: 392,
    promotion: 494,
    gameOver: 262,
};

function createOscillatorCue(ctx: AudioContext, frequency: number, durationMs = 80): void {
    const oscillator = ctx.createOscillator();
    const gain = ctx.createGain();
    oscillator.type = 'sine';
    oscillator.frequency.value = frequency;
    gain.gain.value = 0.04;
    oscillator.connect(gain);
    gain.connect(ctx.destination);
    const now = ctx.currentTime;
    gain.gain.setValueAtTime(0.04, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + durationMs / 1000);
    oscillator.start(now);
    oscillator.stop(now + durationMs / 1000 + 0.02);
}

export function createAudioCuePlayer(): AudioCuePlayer {
    let ctx: AudioContext | null = null;

    const ensureContext = (): AudioContext | null => {
        if (typeof window === 'undefined') {
            return null;
        }
        const AudioCtx =
            window.AudioContext ||
            (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
        if (!AudioCtx) {
            return null;
        }
        if (!ctx) {
            try {
                ctx = new AudioCtx();
            } catch {
                return null;
            }
        }
        return ctx;
    };

    return {
        play(kind: CueKind) {
            const audio = ensureContext();
            if (!audio) {
                return;
            }
            try {
                createOscillatorCue(audio, FREQUENCIES[kind]);
            } catch {
                // Headless / policy-blocked environments degrade silently.
            }
        },
    };
}

/** Shared player for the Play UI; safe to call from tests without Web Audio. */
export const audioCues = createAudioCuePlayer();