import { normalizeUiActions, visualActionsFromStoredJson } from '@/lib/uiActions';
import { describe, expect, it } from 'vitest';

describe('normalizeUiActions show_line frames', () => {
    it('keeps lowercase replay frames', () => {
        const actions = normalizeUiActions([
            {
                type: 'show_line',
                moves: ['e4'],
                frames: [
                    {
                        uci: 'e2e4',
                        san: 'e4',
                        from: 'e2',
                        to: 'e4',
                        fen: 'fen-after-e4',
                        check_square: '',
                    },
                ],
            },
        ]);
        expect(actions).toHaveLength(1);
        expect(actions[0]).toMatchObject({
            type: 'show_line',
            frames: [{ uci: 'e2e4', san: 'e4', fen: 'fen-after-e4' }],
        });
    });

    it('rewrites PascalCase persisted frames so the board can animate them', () => {
        const actions = visualActionsFromStoredJson(
            JSON.stringify({
                kind: 'plan_chat',
                visual_actions: [
                    {
                        type: 'show_line',
                        moves: ['e5'],
                        frames: [
                            {
                                UCI: 'e7e5',
                                SAN: 'e5',
                                From: 'e7',
                                To: 'e5',
                                FEN: 'fen-after-e5',
                                CheckSquare: '',
                            },
                        ],
                    },
                ],
            }),
        );
        expect(actions).toHaveLength(1);
        expect(actions[0]).toMatchObject({
            type: 'show_line',
            frames: [
                {
                    uci: 'e7e5',
                    san: 'e5',
                    from: 'e7',
                    to: 'e5',
                    fen: 'fen-after-e5',
                    check_square: '',
                },
            ],
        });
    });
});
