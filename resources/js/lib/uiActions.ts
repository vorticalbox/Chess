import type {
    DrawArrowsAction,
    HighlightSquaresAction,
    OpenForkAction,
    ShowLineAction,
    UiAction,
} from '@/types/play';

export const ANNOTATION_VIEW_SIZE = 800;

export function isUiAction(value: unknown): value is UiAction {
    if (!value || typeof value !== 'object') {
        return false;
    }
    const type = (value as { type?: string }).type;
    return (
        type === 'highlight_squares' ||
        type === 'draw_arrows' ||
        type === 'show_line' ||
        type === 'open_fork'
    );
}

export function normalizeUiActions(raw: unknown): UiAction[] {
    if (!Array.isArray(raw)) {
        return [];
    }
    return raw.filter(isUiAction);
}

/** Mirrors server `coachUIActionKind` for rail routing hints in tests. */
export function coachUIActionKind(raw: string): string {
    const trimmed = raw.trim();
    if (!trimmed || trimmed === '[]') {
        return '';
    }
    if (trimmed.startsWith('[')) {
        return 'legacy_visual';
    }
    try {
        const parsed = JSON.parse(trimmed) as { kind?: string };
        if (parsed.kind === 'coach_visual') {
            return 'coach_visual';
        }
        return parsed.kind ?? '';
    } catch {
        return '';
    }
}

export function visualActionsFromStoredJson(raw: string): UiAction[] {
    const trimmed = raw?.trim() ?? '';
    if (!trimmed) {
        return [];
    }
    try {
        const parsed = JSON.parse(trimmed) as unknown;
        if (Array.isArray(parsed)) {
            return normalizeUiActions(parsed);
        }
        if (parsed && typeof parsed === 'object') {
            const obj = parsed as Record<string, unknown>;
            if (Array.isArray(obj.visual_actions)) {
                return normalizeUiActions(obj.visual_actions);
            }
            if (obj.kind === 'coach_visual' && Array.isArray(obj.actions)) {
                return normalizeUiActions(obj.actions);
            }
        }
    } catch {
        return [];
    }
    return [];
}

export function visualActionsFromResponse(actions?: UiAction[] | null): UiAction[] {
    return normalizeUiActions(actions ?? []);
}

export function immediateBoardActions(actions: UiAction[]): {
    highlights: HighlightSquaresAction[];
    arrows: DrawArrowsAction[];
    showLine: ShowLineAction | null;
} {
    const highlights: HighlightSquaresAction[] = [];
    const arrows: DrawArrowsAction[] = [];
    let showLine: ShowLineAction | null = null;
    for (const action of actions) {
        if (action.type === 'highlight_squares') {
            highlights.push(action);
        } else if (action.type === 'draw_arrows') {
            arrows.push(action);
        } else if (action.type === 'show_line' && !showLine) {
            showLine = action;
        }
    }
    return { highlights, arrows, showLine };
}

export function openForkActions(actions: UiAction[]): OpenForkAction[] {
    return actions.filter((a): a is OpenForkAction => a.type === 'open_fork');
}

export function showLineActions(actions: UiAction[]): ShowLineAction[] {
    return actions.filter((a): a is ShowLineAction => a.type === 'show_line');
}

export function roleHighlightColor(role?: string): string {
    switch (role) {
        case 'threat':
            return 'rgba(239, 68, 68, 0.42)';
        case 'vulnerable':
            return 'rgba(251, 191, 36, 0.42)';
        case 'focus':
            return 'rgba(56, 189, 248, 0.42)';
        default:
            return 'rgba(56, 189, 248, 0.38)';
    }
}

export function roleArrowColor(role?: string): string {
    switch (role) {
        case 'threat':
            return 'rgba(239, 68, 68, 0.92)';
        case 'idea':
            return 'rgba(34, 197, 94, 0.9)';
        default:
            return 'rgba(56, 189, 248, 0.9)';
    }
}