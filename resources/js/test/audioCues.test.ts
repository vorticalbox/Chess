import { describe, expect, it, vi } from 'vitest';
import { createAudioCuePlayer } from '../lib/audioCues';

describe('audioCues', () => {
    it('no-ops when AudioContext is unavailable', () => {
        const original = globalThis.AudioContext;
        // @ts-expect-error simulate missing Web Audio
        globalThis.AudioContext = undefined;
        const player = createAudioCuePlayer();
        expect(() => player.play('move')).not.toThrow();
        globalThis.AudioContext = original;
    });

    it('creates a short oscillator when AudioContext exists', () => {
        const start = vi.fn();
        const stop = vi.fn();
        const connect = vi.fn();
        const createOscillator = vi.fn(() => ({
            type: 'sine',
            frequency: { value: 0 },
            connect,
            start,
            stop,
        }));
        const gain = {
            gain: { value: 0, setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
            connect: vi.fn(),
        };
        const createGain = vi.fn(() => gain);
        class MockAudioContext {
            currentTime = 0;
            destination = {};
            createOscillator = createOscillator;
            createGain = createGain;
        }
        // @ts-expect-error test stub
        globalThis.AudioContext = MockAudioContext;

        const player = createAudioCuePlayer();
        player.play('capture');
        expect(createOscillator).toHaveBeenCalled();
        expect(start).toHaveBeenCalled();
    });
});