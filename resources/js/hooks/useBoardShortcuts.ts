import { useEffect } from 'react';

export type BoardShortcutHandlers = {
    onPrev?: () => void;
    onNext?: () => void;
    onHome?: () => void;
    onEnd?: () => void;
    onEscape?: () => void;
};

function isEditableTarget(target: EventTarget | null): boolean {
    if (!(target instanceof HTMLElement)) {
        return false;
    }
    const tag = target.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') {
        return true;
    }
    return target.isContentEditable;
}

export function useBoardShortcuts(handlers: BoardShortcutHandlers, enabled = true): void {
    useEffect(() => {
        if (!enabled) {
            return;
        }

        const onKeyDown = (event: KeyboardEvent) => {
            if (isEditableTarget(event.target)) {
                return;
            }
            switch (event.key) {
                case 'ArrowLeft':
                    handlers.onPrev?.();
                    event.preventDefault();
                    break;
                case 'ArrowRight':
                    handlers.onNext?.();
                    event.preventDefault();
                    break;
                case 'Home':
                    handlers.onHome?.();
                    event.preventDefault();
                    break;
                case 'End':
                    handlers.onEnd?.();
                    event.preventDefault();
                    break;
                case 'Escape':
                    handlers.onEscape?.();
                    break;
                default:
                    break;
            }
        };

        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [enabled, handlers]);
}