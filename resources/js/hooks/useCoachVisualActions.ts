import {
    immediateBoardActions,
    visualActionsFromResponse,
} from '@/lib/uiActions';
import type { DrawArrowsAction, HighlightSquaresAction, UiAction } from '@/types/play';
import { useCallback, useState } from 'react';

export type CoachVisualBoardState = {
    highlights: HighlightSquaresAction[];
    arrows: DrawArrowsAction[];
};

const emptyBoard: CoachVisualBoardState = { highlights: [], arrows: [] };

export function useCoachVisualActions() {
    const [boardMarks, setBoardMarks] = useState<CoachVisualBoardState>(emptyBoard);

    const clearMarks = useCallback(() => {
        setBoardMarks(emptyBoard);
    }, []);

    const applyImmediateFromActions = useCallback((actions: UiAction[] | undefined | null) => {
        const list = visualActionsFromResponse(actions);
        const { highlights, arrows, showLine } = immediateBoardActions(list);
        if (highlights.length === 0 && arrows.length === 0) {
            return showLine;
        }
        setBoardMarks({ highlights, arrows });
        return showLine;
    }, []);

    return {
        boardMarks,
        clearMarks,
        applyImmediateFromActions,
    };
}