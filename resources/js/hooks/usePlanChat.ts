import type { PlayApiClient } from '@/lib/playApi';
import { PlayApiError } from '@/lib/playApi';
import type { PlanChatResponse } from '@/types/play';
import { useCallback, useEffect, useRef, useState } from 'react';

export type UsePlanChatOptions = {
    fen: string;
    generation: number;
    model: string;
    api: PlayApiClient;
    onAfterChat?: () => void | Promise<void>;
    onChatResponse?: (response: PlanChatResponse) => void;
    onError?: (message: string) => void;
};

export function usePlanChat({
    fen,
    generation,
    model,
    api,
    onAfterChat,
    onChatResponse,
    onError,
}: UsePlanChatOptions) {
    const [busy, setBusy] = useState(false);
    const fenRef = useRef(fen);
    const generationRef = useRef(generation);

    useEffect(() => {
        fenRef.current = fen;
        generationRef.current = generation;
    }, [fen, generation]);

    const sendMessage = useCallback(
        async (message: string, revealAnswer = false) => {
            const trimmed = message.trim();
            if (!trimmed || busy) {
                return;
            }
            setBusy(true);
            try {
                const response = await api.postPlanChat(
                    generationRef.current,
                    fenRef.current,
                    trimmed,
                    model,
                    revealAnswer,
                );
                onChatResponse?.(response);
                await onAfterChat?.();
            } catch (err) {
                if (err instanceof PlayApiError && err.status === 400) {
                    return;
                }
                onError?.(err instanceof Error ? err.message : 'Plan chat failed');
            } finally {
                setBusy(false);
            }
        },
        [api, busy, model, onAfterChat, onChatResponse, onError],
    );

    const askBestMove = useCallback(async () => {
        await sendMessage('What should I play instead?', true);
    }, [sendMessage]);

    return {
        chatBusy: busy,
        sendMessage,
        askBestMove,
    };
}