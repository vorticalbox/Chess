/** Display-only FEN piece placement (no legality). */

export type PieceColor = 'white' | 'black';
export type PieceKind = 'pawn' | 'knight' | 'bishop' | 'rook' | 'queen' | 'king';

export type BoardPiece = {
    color: PieceColor;
    kind: PieceKind;
};

const FEN_TO_KIND: Record<string, PieceKind> = {
    p: 'pawn',
    n: 'knight',
    b: 'bishop',
    r: 'rook',
    q: 'queen',
    k: 'king',
};

/** Returns pieces[rank][file] with rank 0 = first rank in FEN (rank 8). */
export function parseFenPlacement(fen: string): (BoardPiece | null)[][] {
    const rows = fen.split(' ')[0]?.split('/') ?? [];
    const board: (BoardPiece | null)[][] = [];
    for (const row of rows) {
        const rankRow: (BoardPiece | null)[] = [];
        for (const char of row) {
            if (char >= '1' && char <= '8') {
                const empty = parseInt(char, 10);
                for (let i = 0; i < empty; i++) {
                    rankRow.push(null);
                }
            } else {
                const kind = FEN_TO_KIND[char.toLowerCase()];
                if (!kind) {
                    continue;
                }
                rankRow.push({
                    color: char === char.toUpperCase() ? 'white' : 'black',
                    kind,
                });
            }
        }
        board.push(rankRow);
    }
    while (board.length < 8) {
        board.push(Array(8).fill(null));
    }
    return board;
}

export function pieceAt(
    board: (BoardPiece | null)[][],
    file: number,
    rank: number,
): BoardPiece | null {
    const fenRank = 7 - rank;
    return board[fenRank]?.[file] ?? null;
}