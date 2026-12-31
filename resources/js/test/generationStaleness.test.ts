import { shouldAcceptStatus } from '@/lib/playApi';
import { describe, expect, it } from 'vitest';

describe('generation staleness', () => {
    it('accepts newer generation', () => {
        expect(shouldAcceptStatus(4, 5)).toBe(true);
    });

    it('accepts same generation', () => {
        expect(shouldAcceptStatus(4, 4)).toBe(true);
    });

    it('rejects older generation', () => {
        expect(shouldAcceptStatus(6, 5)).toBe(false);
    });
});