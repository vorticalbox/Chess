import type { HumanColor } from '@/types/play';

export const BOARD_SIZE = 8;
export const SQUARE_WALNUT = '#8b6344';
export const SQUARE_CREAM = '#eddcc4';
export const LABEL_ON_WALNUT = '#eddcc4';
export const LABEL_ON_CREAM = '#8b6344';

export type BoardOrientation = HumanColor;

const FILES = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'] as const;
const RANKS = ['1', '2', '3', '4', '5', '6', '7', '8'] as const;

export type Square = `${typeof FILES[number]}${typeof RANKS[number]}`;

export function defaultOrientation(humanColor: HumanColor): BoardOrientation {
    return humanColor;
}

export function parseSquare(square: string): { file: number; rank: number } | null {
    if (square.length !== 2) {
        return null;
    }
    const file = FILES.indexOf(square[0] as (typeof FILES)[number]);
    const rank = parseInt(square[1], 10) - 1;
    if (file < 0 || rank < 0 || rank > 7) {
        return null;
    }
    return { file, rank };
}

export function squareToAlgebraic(file: number, rank: number): string {
    return `${FILES[file]}${RANKS[rank]}`;
}

/** Map logical file/rank indices to visual indices for the given orientation. */
export function visualIndices(
    file: number,
    rank: number,
    orientation: BoardOrientation,
): { visualFile: number; visualRank: number } {
    if (orientation === 'white') {
        return { visualFile: file, visualRank: 7 - rank };
    }
    return { visualFile: 7 - file, visualRank: rank };
}

export function squareToVisual(
    square: string,
    orientation: BoardOrientation,
    squareSize: number,
): { x: number; y: number } | null {
    const parsed = parseSquare(square);
    if (!parsed) {
        return null;
    }
    const { visualFile, visualRank } = visualIndices(parsed.file, parsed.rank, orientation);
    return {
        x: visualFile * squareSize,
        y: visualRank * squareSize,
    };
}

export function visualPointToSquare(
    x: number,
    y: number,
    orientation: BoardOrientation,
    squareSize: number,
    boardPixels: number,
): string | null {
    if (x < 0 || y < 0 || x >= boardPixels || y >= boardPixels) {
        return null;
    }
    const visualFile = Math.floor(x / squareSize);
    const visualRank = Math.floor(y / squareSize);
    if (visualFile < 0 || visualFile > 7 || visualRank < 0 || visualRank > 7) {
        return null;
    }
    const file = orientation === 'white' ? visualFile : 7 - visualFile;
    const rank = orientation === 'white' ? 7 - visualRank : visualRank;
    return squareToAlgebraic(file, rank);
}

export function isWalnutSquare(file: number, rank: number): boolean {
    return (file + rank) % 2 === 1;
}

export function squareFillColor(square: string): string {
    const parsed = parseSquare(square);
    if (!parsed) {
        return SQUARE_CREAM;
    }
    return isWalnutSquare(parsed.file, parsed.rank) ? SQUARE_WALNUT : SQUARE_CREAM;
}

export function coordinateLabelColor(square: string): string {
    return squareFillColor(square) === SQUARE_WALNUT ? LABEL_ON_WALNUT : LABEL_ON_CREAM;
}

/** File labels along the bottom visual rank (a–h from the player's perspective). */
export function bottomFileLabels(orientation: BoardOrientation): string[] {
    if (orientation === 'white') {
        return [...FILES];
    }
    return [...FILES].reverse();
}

/** Rank labels along the left visual file (1–8 from the player's perspective). */
export function leftRankLabels(orientation: BoardOrientation): string[] {
    if (orientation === 'white') {
        return [...RANKS].reverse();
    }
    return [...RANKS];
}

export function innerCoordinateLabels(
    orientation: BoardOrientation,
): { fileLabels: string[]; rankLabels: string[] } {
    return {
        fileLabels: bottomFileLabels(orientation),
        rankLabels: leftRankLabels(orientation),
    };
}