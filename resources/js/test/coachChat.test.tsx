import CoachChat from '@/components/play/CoachChat';
import { usePlanChat } from '@/hooks/usePlanChat';
import { coachUIActionKind } from '@/lib/uiActions';
import { planChatEntriesFromChat, visualActionsForMessage } from '@/lib/coachChat';
import type { PlayApiClient } from '@/lib/playApi';
import { PlayApiError } from '@/lib/playApi';
import type { ChatMessage } from '@/types/play';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import { act, cleanup, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const baseFields = {
    game_id: 'game-1',
    branch_id: 'main',
    ply_index: 1,
    fen: mockPlayStatus().fen,
    created_at: '2026-01-01T12:00:00Z',
};

function chatFixture(): ChatMessage[] {
    return [
        {
            id: 1,
            role: 'user',
            content: 'How is my plan?',
            ui_actions_json: '[]',
            fallback: false,
            fallback_reason: '',
            ...baseFields,
        },
        {
            id: 2,
            role: 'coach',
            content: 'Plan chat reply',
            ui_actions_json: '{"kind":"plan_chat"}',
            fallback: true,
            fallback_reason: 'offline',
            ...baseFields,
        },
        {
            id: 3,
            role: 'divider',
            content: 'Position changed — new chat context',
            ui_actions_json: '[]',
            fallback: false,
            fallback_reason: '',
            ...baseFields,
        },
        {
            id: 4,
            role: 'coach',
            content: 'Nudge: consider defenders',
            ui_actions_json:
                '{"kind":"plan_coach","level":"nudge","plan_id":"plan-abc"}',
            fallback: false,
            fallback_reason: '',
            ...baseFields,
        },
        {
            id: 5,
            role: 'coach',
            content: 'What threatens your king?',
            ui_actions_json: '{"kind":"socratic_hint","level":1,"reveal":false}',
            fallback: false,
            fallback_reason: '',
            ...baseFields,
        },
    ];
}

function apiStub(overrides: Partial<PlayApiClient> = {}): PlayApiClient {
    return {
        getGames: vi.fn(async () => ({ games: [] })),
        getPgn: vi.fn(async () => ''),
        getStatus: vi.fn(async () => mockPlayStatus()),
        getProfile: vi.fn(),
        postMove: vi.fn(),
        postMoveCoach: vi.fn(),
        postNewGame: vi.fn(),
        postModel: vi.fn(),
        postLevel: vi.fn(),
        postUndo: vi.fn(),
        postResign: vi.fn(),
        postDraw: vi.fn(),
        postLoadGame: vi.fn(),
        postPlanLegal: vi.fn(),
        postPlanCheck: vi.fn(),
        postPlanCoach: vi.fn(),
        postHint: vi.fn(),
        postPlanChat: vi.fn(async () => ({
            content: 'ok',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        })),
        postBranchFork: vi.fn(),
        postBranchSwitch: vi.fn(),
        postBranchDelete: vi.fn(),
        ...overrides,
    } as PlayApiClient;
}

describe('planChatEntriesFromChat', () => {
    it('includes user, divider, and plan_chat coach rows only', () => {
        const entries = planChatEntriesFromChat(chatFixture());
        expect(entries.map((e) => ({ kind: e.kind, id: e.id }))).toEqual([
            { kind: 'user', id: 1 },
            { kind: 'coach', id: 2 },
            { kind: 'divider', id: 3 },
        ]);
    });

    it('parses sibling visual_actions on plan_chat rows', () => {
        const msg = {
            ...baseFields,
            id: 12,
            role: 'coach' as const,
            content: 'threat',
            ui_actions_json:
                '{"kind":"plan_chat","visual_actions":[{"type":"highlight_squares","squares":["h3"]}]}',
            fallback: false,
            fallback_reason: '',
        };
        const visuals = visualActionsForMessage(msg);
        expect(visuals).toHaveLength(1);
        expect(visuals[0]?.type).toBe('highlight_squares');
        const entries = planChatEntriesFromChat([msg]);
        expect(entries[0]?.visual_actions).toHaveLength(1);
    });

    it('treats legacy JSON arrays as visual_actions not move-coach cards', () => {
        const legacy = JSON.stringify([
            { type: 'highlight_squares', squares: ['e4'] },
        ]);
        expect(coachUIActionKind(legacy)).toBe('legacy_visual');
        const msg = {
            ...baseFields,
            id: 13,
            role: 'coach' as const,
            content: 'legacy marks',
            ui_actions_json: legacy,
            fallback: false,
            fallback_reason: '',
        };
        const entries = planChatEntriesFromChat([msg]);
        expect(entries).toHaveLength(1);
        expect(entries[0]?.kind).toBe('coach');
        expect(visualActionsForMessage(msg)[0]?.type).toBe('highlight_squares');
    });

    it('reads coach_visual wrapper actions array', () => {
        const raw = JSON.stringify({
            kind: 'coach_visual',
            actions: [{ type: 'draw_arrows', arrows: [{ from: 'e2', to: 'e4' }] }],
        });
        expect(coachUIActionKind(raw)).toBe('coach_visual');
        expect(visualActionsForMessage({ ...baseFields, id: 1, role: 'coach', content: '', ui_actions_json: raw, fallback: false, fallback_reason: '' })).toHaveLength(1);
    });
});

describe('CoachChat', () => {
    afterEach(() => cleanup());

    it('renders user, coach, and divider rows without plan_coach or socratic_hint bubbles', () => {
        render(
            <CoachChat
                chat={chatFixture()}
                busy={false}
                onSend={vi.fn()}
                onAskBestMove={vi.fn()}
            />,
        );

        expect(screen.getByTestId('coach-chat-user')).toHaveTextContent('How is my plan?');
        expect(screen.getByTestId('coach-chat-coach')).toHaveTextContent('Plan chat reply');
        expect(screen.getByTestId('coach-chat-divider')).toHaveTextContent('Position changed');
        expect(screen.getByTestId('fallback-badge')).toHaveTextContent('offline');
        expect(screen.queryByText('Nudge: consider defenders')).toBeNull();
        expect(screen.queryByText('What threatens your king?')).toBeNull();
    });

    it('posts message body on send', async () => {
        const onSend = vi.fn();
        render(<CoachChat chat={[]} busy={false} onSend={onSend} onAskBestMove={vi.fn()} />);

        fireEvent.change(screen.getByTestId('coach-chat-input'), {
            target: { value: 'Why is c6 weak?' },
        });
        fireEvent.click(screen.getByTestId('coach-chat-send'));

        expect(onSend).toHaveBeenCalledWith('Why is c6 weak?');
    });

    it('disables composer while busy', () => {
        render(
            <CoachChat chat={[]} busy composerOnly onSend={vi.fn()} onAskBestMove={vi.fn()} />,
        );

        expect(screen.getByTestId('coach-chat-input')).toBeDisabled();
        expect(screen.getByTestId('coach-chat-send')).toBeDisabled();
        expect(screen.getByTestId('coach-chat-reveal')).toBeDisabled();
    });

    it('reveal helper triggers ask best move', () => {
        const onAskBestMove = vi.fn();
        render(
            <CoachChat
                chat={[]}
                busy={false}
                composerOnly
                onSend={vi.fn()}
                onAskBestMove={onAskBestMove}
            />,
        );

        fireEvent.click(screen.getByTestId('coach-chat-reveal'));
        expect(onAskBestMove).toHaveBeenCalled();
    });
});

describe('usePlanChat', () => {
    afterEach(() => cleanup());

    it('refreshes status after a successful send', async () => {
        const postPlanChat = vi.fn(async () => ({
            content: 'Coach says hi',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        }));
        const onAfterChat = vi.fn(async () => undefined);
        const api = apiStub({ postPlanChat });

        const { result } = renderHook(() =>
            usePlanChat({
                fen: 'fen-a',
                generation: 3,
                model: 'm1',
                api,
                onAfterChat,
            }),
        );

        await act(async () => {
            await result.current.sendMessage('Hello coach');
        });

        expect(postPlanChat).toHaveBeenCalledWith(3, 'fen-a', 'Hello coach', 'm1', false);
        expect(onAfterChat).toHaveBeenCalled();
    });

    it('posts reveal answer on askBestMove', async () => {
        const postPlanChat = vi.fn(async () => ({
            content: 'Play Nd5',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: true,
        }));
        const api = apiStub({ postPlanChat });

        const { result } = renderHook(() =>
            usePlanChat({
                fen: 'f',
                generation: 1,
                model: '',
                api,
            }),
        );

        await act(async () => {
            await result.current.askBestMove();
        });

        expect(postPlanChat).toHaveBeenCalledWith(
            1,
            'f',
            'What should I play instead?',
            '',
            true,
        );
    });

    it('discards stale 400 without calling onError', async () => {
        const postPlanChat = vi.fn(async () => {
            throw new PlayApiError('stale', 400, {});
        });
        const onError = vi.fn();
        const onAfterChat = vi.fn();
        const api = apiStub({ postPlanChat });

        const { result } = renderHook(() =>
            usePlanChat({
                fen: 'f',
                generation: 1,
                model: '',
                api,
                onAfterChat,
                onError,
            }),
        );

        await act(async () => {
            await result.current.sendMessage('Hi');
        });

        expect(onError).not.toHaveBeenCalled();
        expect(onAfterChat).not.toHaveBeenCalled();
    });

    it('shows persisted chat in log after refresh via updated chat prop', async () => {
        const messages = chatFixture();
        const postPlanChat = vi.fn(async () => ({
            content: 'new',
            fallback: false,
            fallback_reason: '',
            attempts: 1,
            allow_answer: false,
        }));
        const getStatus = vi.fn(async () => mockPlayStatus({ chat: messages }));
        const api = apiStub({ postPlanChat, getStatus });

        const refreshedChat: ChatMessage[] = [];
        const onAfterChat = vi.fn(async () => {
            const st = await api.getStatus();
            refreshedChat.push(...st.chat);
        });

        const { result } = renderHook(() =>
            usePlanChat({
                fen: mockPlayStatus().fen,
                generation: 1,
                model: 'm',
                api,
                onAfterChat,
            }),
        );

        const { rerender } = render(
            <CoachChat
                chat={[]}
                busy={false}
                logOnly
                onSend={vi.fn()}
                onAskBestMove={vi.fn()}
            />,
        );

        await act(async () => {
            await result.current.sendMessage('Refresh me');
        });

        await waitFor(() => expect(refreshedChat.length).toBeGreaterThan(0));

        rerender(
            <CoachChat
                chat={refreshedChat}
                busy={false}
                logOnly
                onSend={vi.fn()}
                onAskBestMove={vi.fn()}
            />,
        );

        expect(screen.getByTestId('coach-chat-user')).toHaveTextContent('How is my plan?');
        expect(postPlanChat).toHaveBeenCalled();
        expect(getStatus).toHaveBeenCalled();
    });
});