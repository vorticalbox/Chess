import type { HistoryFrame, HumanColor, MaterialSnapshot, PreviewState } from '@/types/play';

export function historyFrameToPreview(frame: HistoryFrame, label: string): PreviewState {
    const last_move =
        frame.from && frame.to ? { from: frame.from, to: frame.to } : frame.ply > 0 ? null : null;
    return {
        fen: frame.fen,
        last_move,
        check_square: null,
        label,
    };
}

export function materialForView(
    liveMaterial: MaterialSnapshot,
    history: HistoryFrame[],
    previewPly: number | null,
): MaterialSnapshot {
    if (previewPly === null) {
        return liveMaterial;
    }
    const frame = history[previewPly];
    return frame?.material ?? liveMaterial;
}

export function opponentCaptured(material: MaterialSnapshot, humanColor: HumanColor): string[] {
    return humanColor === 'white' ? material.black_captured : material.white_captured;
}

export function playerCaptured(material: MaterialSnapshot, humanColor: HumanColor): string[] {
    return humanColor === 'white' ? material.white_captured : material.black_captured;
}

export function humanMaterialDelta(material: MaterialSnapshot, humanColor: HumanColor): number {
    return humanColor === 'white' ? material.material_delta : -material.material_delta;
}

export function levelLabel(key: string, label?: string): string {
    if (label) {
        return label;
    }
    return key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}

export function isFallbackTruthy(fallback: boolean | number | undefined): boolean {
    return fallback === true || fallback === 1;
}