import {
    BOARD_SIZE,
    defaultOrientation,
    innerCoordinateLabels,
    isWalnutSquare,
    LABEL_ON_CREAM,
    LABEL_ON_WALNUT,
    squareToVisual,
    SQUARE_CREAM,
    SQUARE_WALNUT,
    visualPointToSquare,
    type BoardOrientation,
} from '@/lib/boardCoords';
import { parseFenPlacement, pieceAt, type BoardPiece } from '@/lib/fenDisplay';
import { BoardAnnotationLayer } from '@/components/play/BoardAnnotationOverlay';
import type { DrawArrowsAction, HighlightSquaresAction, HumanColor, LegalMoveOption, LegalMovesMap, PreviewState } from '@/types/play';
import {
    useCallback,
    useEffect,
    useId,
    useMemo,
    useRef,
    useState,
    type PointerEvent as ReactPointerEvent,
    type ReactNode,
} from 'react';

const PIECE_UNICODE: Record<BoardPiece['color'], Record<BoardPiece['kind'], string>> = {
    white: {
        king: '♔',
        queen: '♕',
        rook: '♖',
        bishop: '♗',
        knight: '♘',
        pawn: '♙',
    },
    black: {
        king: '♚',
        queen: '♛',
        rook: '♜',
        bishop: '♝',
        knight: '♞',
        pawn: '♟',
    },
};

export type ChessBoardProps = {
    fen: string;
    legal_moves: LegalMovesMap;
    human_color: HumanColor;
    orientation?: BoardOrientation;
    check_square?: string | null;
    last_move?: { from: string; to: string } | null;
    previewState?: PreviewState | null;
    overlay?: ReactNode;
    annotationHighlights?: HighlightSquaresAction[];
    annotationArrows?: DrawArrowsAction[];
    disabled?: boolean;
    size?: number;
    onBoardInteraction?: () => void;
    onMove: (uci: string) => void;
    onPromotionRequired?: (from: string, to: string, options: LegalMoveOption[]) => void;
};

type DragState = {
    from: string;
    piece: BoardPiece;
    x: number;
    y: number;
};

function displayFen(props: Pick<ChessBoardProps, 'fen' | 'previewState'>): string {
    return props.previewState?.fen ?? props.fen;
}

function displayCheckSquare(props: ChessBoardProps): string | null | undefined {
    if (props.previewState) {
        return props.previewState.check_square ?? null;
    }
    return props.check_square ?? null;
}

function displayLastMove(props: ChessBoardProps): { from: string; to: string } | null | undefined {
    if (props.previewState?.last_move) {
        return props.previewState.last_move;
    }
    return props.last_move ?? null;
}

export default function ChessBoard(props: ChessBoardProps) {
    const {
        legal_moves,
        human_color,
        overlay,
        annotationHighlights,
        annotationArrows,
        disabled = false,
        size = 400,
        onBoardInteraction,
        onMove,
        onPromotionRequired,
    } = props;

    const orientation = props.orientation ?? defaultOrientation(human_color);
    const fen = displayFen(props);
    const checkSquare = displayCheckSquare(props);
    const lastMove = displayLastMove(props);

    const squareSize = size / BOARD_SIZE;
    const boardId = useId();
    const svgRef = useRef<SVGSVGElement | null>(null);

    const [selected, setSelected] = useState<string | null>(null);
    const [drag, setDrag] = useState<DragState | null>(null);
    const pointerOrigin = useRef<{
        from: string;
        piece: BoardPiece;
        clientX: number;
        clientY: number;
    } | null>(null);
    const [glideFrom, setGlideFrom] = useState<Record<string, { x: number; y: number }>>({});

    const pieces = useMemo(() => parseFenPlacement(fen), [fen]);
    const coordLabels = useMemo(() => innerCoordinateLabels(orientation), [orientation]);

    const legalTargets = useMemo(() => {
        if (!selected) {
            return [] as LegalMoveOption[];
        }
        return legal_moves[selected] ?? [];
    }, [legal_moves, selected]);

    const targetSquares = useMemo(() => new Set(legalTargets.map((m) => m.to)), [legalTargets]);

    const trySubmitMove = useCallback(
        (from: string, to: string) => {
            const options = (legal_moves[from] ?? []).filter((m) => m.to === to);
            if (options.length === 0) {
                return false;
            }
            if (options.length === 1) {
                onMove(options[0].uci);
                return true;
            }
            onPromotionRequired?.(from, to, options);
            return true;
        },
        [legal_moves, onMove, onPromotionRequired],
    );

    const clientToSquare = useCallback(
        (clientX: number, clientY: number): string | null => {
            const svg = svgRef.current;
            if (!svg) {
                return null;
            }
            const rect = svg.getBoundingClientRect();
            const x = ((clientX - rect.left) / rect.width) * size;
            const y = ((clientY - rect.top) / rect.height) * size;
            return visualPointToSquare(x, y, orientation, squareSize, size);
        },
        [orientation, size, squareSize],
    );

    const handleSquareClick = useCallback(
        (square: string) => {
            if (disabled) {
                return;
            }
            if (selected && selected !== square) {
                if (trySubmitMove(selected, square)) {
                    setSelected(null);
                    return;
                }
            }
            if ((legal_moves[square]?.length ?? 0) > 0) {
                setSelected(square);
                return;
            }
            setSelected(null);
        },
        [disabled, legal_moves, selected, trySubmitMove],
    );

    const handlePointerDown = useCallback(
        (square: string, piece: BoardPiece, event: ReactPointerEvent) => {
            onBoardInteraction?.();
            if (disabled || (legal_moves[square]?.length ?? 0) === 0) {
                return;
            }
            setSelected(square);
            pointerOrigin.current = {
                from: square,
                piece,
                clientX: event.clientX,
                clientY: event.clientY,
            };
            (event.target as Element).setPointerCapture?.(event.pointerId);
        },
        [disabled, legal_moves, onBoardInteraction],
    );

    const handlePointerMove = useCallback(
        (event: ReactPointerEvent) => {
            if (!pointerOrigin.current || !svgRef.current) {
                return;
            }
            const origin = pointerOrigin.current;
            const moved =
                Math.abs(event.clientX - origin.clientX) > 4 ||
                Math.abs(event.clientY - origin.clientY) > 4;
            if (!moved && !drag) {
                return;
            }
            const rect = svgRef.current.getBoundingClientRect();
            const x = ((event.clientX - rect.left) / rect.width) * size;
            const y = ((event.clientY - rect.top) / rect.height) * size;
            if (!drag) {
                setDrag({
                    from: origin.from,
                    piece: origin.piece,
                    x,
                    y,
                });
                return;
            }
            setDrag({ ...drag, x, y });
        },
        [drag, size],
    );

    const handlePointerUp = useCallback(
        (event: ReactPointerEvent) => {
            if (drag) {
                const target = clientToSquare(event.clientX, event.clientY);
                if (target && target !== drag.from) {
                    trySubmitMove(drag.from, target);
                }
                setDrag(null);
                setSelected(null);
            }
            pointerOrigin.current = null;
        },
        [clientToSquare, drag, trySubmitMove],
    );

    useEffect(() => {
        setSelected(null);
        setDrag(null);
    }, [fen, props.previewState?.fen]);

    useEffect(() => {
        if (!lastMove) {
            return undefined;
        }
        const fromPt = squareToVisual(lastMove.from, orientation, squareSize);
        const toPt = squareToVisual(lastMove.to, orientation, squareSize);
        if (!fromPt || !toPt) {
            return undefined;
        }
        setGlideFrom({
            [lastMove.to]: {
                x: fromPt.x - toPt.x,
                y: fromPt.y - toPt.y,
            },
        });
        const timer = window.setTimeout(() => setGlideFrom({}), 180);
        return () => window.clearTimeout(timer);
    }, [fen, lastMove, orientation, squareSize]);

    const squares: ReactNode[] = [];
    for (let visualRank = 0; visualRank < BOARD_SIZE; visualRank++) {
        for (let visualFile = 0; visualFile < BOARD_SIZE; visualFile++) {
            const file = orientation === 'white' ? visualFile : 7 - visualFile;
            const rank = orientation === 'white' ? 7 - visualRank : visualRank;
            const square = `${'abcdefgh'[file]}${rank + 1}`;
            const walnut = isWalnutSquare(file, rank);
            const fill = walnut ? SQUARE_WALNUT : SQUARE_CREAM;
            const x = visualFile * squareSize;
            const y = visualRank * squareSize;
            const isLast =
                lastMove && (lastMove.from === square || lastMove.to === square);
            const isCheck = checkSquare === square;
            const isSelected = selected === square;
            const isLegal = targetSquares.has(square);
            const piece = pieceAt(pieces, file, rank);
            const draggingThis = drag?.from === square;

            squares.push(
                <g
                    key={square}
                    data-square={square}
                    data-square-tone={walnut ? 'walnut' : 'cream'}
                    data-in-check={isCheck ? 'true' : undefined}
                    className="cursor-pointer"
                    onClick={() => handleSquareClick(square)}
                >
                    <rect
                        x={x}
                        y={y}
                        width={squareSize}
                        height={squareSize}
                        fill={fill}
                    />
                    {isLast ? (
                        <rect
                            x={x}
                            y={y}
                            width={squareSize}
                            height={squareSize}
                            fill="rgba(234, 179, 8, 0.36)"
                            pointerEvents="none"
                        />
                    ) : null}
                    {isCheck ? (
                        <rect
                            x={x}
                            y={y}
                            width={squareSize}
                            height={squareSize}
                            fill="rgba(239, 68, 68, 0.45)"
                            pointerEvents="none"
                        />
                    ) : null}
                    {isSelected ? (
                        <rect
                            x={x + 2}
                            y={y + 2}
                            width={squareSize - 4}
                            height={squareSize - 4}
                            fill="none"
                            stroke="rgba(56, 189, 248, 0.85)"
                            strokeWidth={3}
                            pointerEvents="none"
                        />
                    ) : null}
                    {isLegal ? (
                        <circle
                            cx={x + squareSize / 2}
                            cy={y + squareSize / 2}
                            r={piece ? squareSize * 0.38 : squareSize * 0.12}
                            fill={piece ? 'none' : 'rgba(56, 189, 248, 0.55)'}
                            stroke={piece ? 'rgba(56, 189, 248, 0.85)' : 'none'}
                            strokeWidth={3}
                            pointerEvents="none"
                        />
                    ) : null}
                    {piece && !draggingThis ? (
                        <text
                            x={x + squareSize / 2 + (glideFrom[square]?.x ?? 0)}
                            y={y + squareSize * 0.72 + (glideFrom[square]?.y ?? 0)}
                            textAnchor="middle"
                            fontSize={squareSize * 0.78}
                            className="select-none transition-transform duration-150 ease-out"
                            style={{
                                fill: piece.color === 'white' ? '#f8fafc' : '#0f172a',
                                stroke: piece.color === 'white' ? '#334155' : '#e2e8f0',
                                strokeWidth: 0.4,
                                transition:
                                    glideFrom[square] != null
                                        ? 'transform 150ms ease-out'
                                        : undefined,
                                transform:
                                    glideFrom[square] != null
                                        ? `translate(${-glideFrom[square].x}px, ${-glideFrom[square].y}px)`
                                        : undefined,
                            }}
                            onPointerDown={(event) => handlePointerDown(square, piece, event)}
                        >
                            {PIECE_UNICODE[piece.color][piece.kind]}
                        </text>
                    ) : null}
                </g>,
            );
        }
    }

    const labelNodes: ReactNode[] = [];
    coordLabels.fileLabels.forEach((label, visualFile) => {
        const bottomRank = orientation === 'white' ? 0 : 7;
        const fileIndex = orientation === 'white' ? visualFile : 7 - visualFile;
        const walnut = isWalnutSquare(fileIndex, bottomRank);
        const yRank = 7;
        const x = visualFile * squareSize + squareSize * 0.08;
        const y = yRank * squareSize + squareSize * 0.92;
        labelNodes.push(
            <text
                key={`file-${label}`}
                data-coord="file"
                data-file={label}
                data-label-tone={walnut ? 'walnut-square' : 'cream-square'}
                x={x}
                y={y}
                fontSize={squareSize * 0.18}
                fill={walnut ? LABEL_ON_WALNUT : LABEL_ON_CREAM}
                pointerEvents="none"
            >
                {label}
            </text>,
        );
    });

    coordLabels.rankLabels.forEach((label, idx) => {
        const visualRank = idx;
        const leftFile = orientation === 'white' ? 0 : 7;
        const rankIndex = orientation === 'white' ? 7 - visualRank : visualRank;
        const walnut = isWalnutSquare(leftFile, rankIndex);
        const x = 0 + squareSize * 0.1;
        const y = visualRank * squareSize + squareSize * 0.2;
        labelNodes.push(
            <text
                key={`rank-${label}`}
                data-coord="rank"
                data-rank={label}
                data-label-tone={walnut ? 'walnut-square' : 'cream-square'}
                x={x}
                y={y}
                fontSize={squareSize * 0.18}
                fill={walnut ? LABEL_ON_WALNUT : LABEL_ON_CREAM}
                pointerEvents="none"
            >
                {label}
            </text>,
        );
    });

    const hasAnnotations =
        (annotationHighlights?.length ?? 0) > 0 || (annotationArrows?.length ?? 0) > 0;

    return (
        <div
            className="relative inline-block"
            data-testid="chess-board"
            data-orientation={orientation}
            data-human-color={human_color}
            data-has-annotations={hasAnnotations ? 'true' : undefined}
        >
            {props.previewState?.label ? (
                <p className="mb-1 text-xs text-slate-400">{props.previewState.label}</p>
            ) : null}
            <svg
                ref={svgRef}
                width={size}
                height={size}
                viewBox={`0 0 ${size} ${size}`}
                role="img"
                aria-label="Chess board"
                onPointerDown={() => onBoardInteraction?.()}
                onPointerMove={handlePointerMove}
                onPointerUp={handlePointerUp}
                onPointerLeave={handlePointerUp}
            >
                <title>Chess board</title>
                <g id={boardId}>{squares}</g>
                <g data-layer="coordinates">{labelNodes}</g>
                {overlay ? <g data-layer="overlay">{overlay}</g> : null}
                {drag ? (
                    <text
                        x={drag.x}
                        y={drag.y}
                        textAnchor="middle"
                        fontSize={squareSize * 0.78}
                        pointerEvents="none"
                        style={{
                            fill: drag.piece.color === 'white' ? '#f8fafc' : '#0f172a',
                            stroke: drag.piece.color === 'white' ? '#334155' : '#e2e8f0',
                            strokeWidth: 0.4,
                        }}
                    >
                        {PIECE_UNICODE[drag.piece.color][drag.piece.kind]}
                    </text>
                ) : null}
            </svg>
            {hasAnnotations ? (
                <BoardAnnotationLayer
                    boardSize={size}
                    orientation={orientation}
                    highlights={annotationHighlights ?? []}
                    arrows={annotationArrows ?? []}
                />
            ) : null}
        </div>
    );
}

export function findPromotionAmbiguity(
    legal_moves: LegalMovesMap,
    from: string,
    to: string,
): LegalMoveOption[] | null {
    const options = (legal_moves[from] ?? []).filter((m) => m.to === to);
    return options.length > 1 ? options : null;
}