import { useBoardShortcuts } from '@/hooks/useBoardShortcuts';
import { cleanup, fireEvent, render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

function ShortcutHarness({ onEnd }: { onEnd: () => void }) {
    useBoardShortcuts({ onEnd });
    return (
        <div>
            <input data-testid="composer" />
        </div>
    );
}

describe('keyboard shortcuts', () => {
    afterEach(() => cleanup());

    it('ignores shortcuts when focus is in an input', () => {
        const onEnd = vi.fn();
        render(<ShortcutHarness onEnd={onEnd} />);
        const input = document.querySelector('[data-testid="composer"]') as HTMLInputElement;
        input.focus();
        fireEvent.keyDown(input, { key: 'End' });
        expect(onEnd).not.toHaveBeenCalled();
    });

    it('fires when focus is not in an input', () => {
        const onEnd = vi.fn();
        render(<ShortcutHarness onEnd={onEnd} />);
        fireEvent.keyDown(window, { key: 'End' });
        expect(onEnd).toHaveBeenCalled();
    });
});