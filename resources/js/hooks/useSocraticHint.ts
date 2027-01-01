import type { PlayApiClient } from '@/lib/playApi';
import type { HintResponse } from '@/types/play';
import { useCallback, useEffect, useRef, useState } from 'react';

export type UseSocraticHintOptions = {
    fen: string;
    generation: number;
    model: string;
    api: PlayApiClient;
    onAfterHint?: () => void | Promise<void>;
    onHintResponse?: (response: HintResponse) => void;
    onError?: (message: string) => void;
};

export function useSocraticHint({
    fen,
    generation,
    model,
    api,
    onAfterHint,
    onHintResponse,
    onError,
}: UseSocraticHintOptions) {
    const [hintLevel, setHintLevel] = useState(0);
    const [answerRevealed, setAnswerRevealed] = useState(false);
    const [busy, setBusy] = useState(false);
    const fenRef = useRef(fen);
    const generationRef = useRef(generation);

    useEffect(() => {
        if (fenRef.current !== fen || generationRef.current !== generation) {
            fenRef.current = fen;
            generationRef.current = generation;
            setHintLevel(0);
            setAnswerRevealed(false);
        }
    }, [fen, generation]);

    const resetHintProgress = useCallback(() => {
        setHintLevel(0);
        setAnswerRevealed(false);
    }, []);

    const requestHint = useCallback(async () => {
        if (busy || hintLevel >= 3 || answerRevealed) {
            return;
        }
        const nextLevel = (hintLevel + 1) as 1 | 2 | 3;
        setBusy(true);
        try {
            const response = await api.postHint(generationRef.current, { level: nextLevel, model });
            onHintResponse?.(response);
            setHintLevel(nextLevel);
            await onAfterHint?.();
        } catch (err) {
            onError?.(err instanceof Error ? err.message : 'Hint request failed');
        } finally {
            setBusy(false);
        }
    }, [answerRevealed, api, busy, hintLevel, model, onAfterHint, onHintResponse, onError]);

    const revealAnswer = useCallback(async () => {
        if (busy) {
            return;
        }
        setBusy(true);
        try {
            const response = await api.postHint(generationRef.current, { revealAnswer: true, model });
            onHintResponse?.(response);
            setAnswerRevealed(true);
            await onAfterHint?.();
        } catch (err) {
            onError?.(err instanceof Error ? err.message : 'Could not reveal answer');
        } finally {
            setBusy(false);
        }
    }, [api, busy, model, onAfterHint, onHintResponse, onError]);

    return {
        hintLevel,
        answerRevealed,
        hintBusy: busy,
        hintDisabledBase: hintLevel >= 3 || answerRevealed,
        requestHint,
        revealAnswer,
        resetHintProgress,
    };
}