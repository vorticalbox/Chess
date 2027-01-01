import { useShowMeReplay } from '@/hooks/useShowMeReplay';
import type { ReplayFrame } from '@/types/play';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const frame = (uci: string, san: string): ReplayFrame => ({
    uci,
    san,
    from: uci.slice(0, 2),
    to: uci.slice(2, 4),
    fen: `fen-after-${uci}`,
    check_square: '',
});

describe('useShowMeReplay', () => {
    beforeEach(() => {
        vi.useFakeTimers();
    });
    afterEach(() => {
        vi.useRealTimers();
        cleanup();
    });

    it('steps through plan frames then clears', async () => {
        const { result } = renderHook(() => useShowMeReplay());
        act(() => {
            result.current.startShowMe([frame('e2e4', 'e4')], []);
        });
        expect(result.current.showMe.active).toBe(true);
        expect(result.current.showMe.previewState?.fen).toContain('e2e4');
        await act(async () => {
            vi.advanceTimersByTime(600);
        });
        await act(async () => {
            vi.advanceTimersByTime(1200);
        });
        expect(result.current.showMe.active).toBe(false);
        expect(result.current.showMe.previewState).toBeNull();
    });

    it('cancelShowMe stops replay', () => {
        const { result } = renderHook(() => useShowMeReplay());
        act(() => {
            result.current.startShowMe([frame('e2e4', 'e4'), frame('e7e5', 'e5')], []);
        });
        act(() => {
            result.current.cancelShowMe();
        });
        expect(result.current.showMe.active).toBe(false);
        expect(result.current.showMe.previewState).toBeNull();
    });
});

describe('Show me cancel on interaction', () => {
    afterEach(() => cleanup());

    function InteractionHarness() {
        const { showMe, startShowMe, cancelShowMe } = useShowMeReplay();
        return (
            <div>
                <section
                    aria-label="Board zone"
                    onPointerDown={() => {
                        if (showMe.active) {
                            cancelShowMe();
                        }
                    }}
                >
                    <button
                        type="button"
                        data-testid="start-show-me"
                        onClick={() => startShowMe([frame('e2e4', 'e4')], [])}
                    >
                        Start
                    </button>
                </section>
                <div
                    data-testid="controls"
                    onPointerDown={() => {
                        if (showMe.active) {
                            cancelShowMe();
                        }
                    }}
                >
                    <span data-testid="show-me-active">{String(showMe.active)}</span>
                </div>
            </div>
        );
    }

    it('cancels on board zone pointer', () => {
        render(<InteractionHarness />);
        fireEvent.click(screen.getByTestId('start-show-me'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('true');
        fireEvent.pointerDown(screen.getByLabelText('Board zone'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('false');
    });

    it('cancels on control pointer', () => {
        render(<InteractionHarness />);
        fireEvent.click(screen.getByTestId('start-show-me'));
        fireEvent.pointerDown(screen.getByTestId('controls'));
        expect(screen.getByTestId('show-me-active')).toHaveTextContent('false');
    });
});