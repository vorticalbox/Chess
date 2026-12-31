import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ChessBoard from '../components/play/ChessBoard';
import type { LegalMovesMap } from '../types/play';

const START_FEN =
    'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';

describe('ChessBoard', () => {
    afterEach(() => cleanup());
    it('orients from Black side when human_color is black', () => {
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="black"
                onMove={vi.fn()}
            />,
        );

        const board = screen.getByTestId('chess-board');
        expect(board).toHaveAttribute('data-orientation', 'black');

        const e1 = document.querySelector('[data-square="e1"]');
        const e8 = document.querySelector('[data-square="e8"]');
        expect(e1).toBeTruthy();
        expect(e8).toBeTruthy();

        const e1Box = Number((e1!.firstElementChild as SVGRectElement).getAttribute('y'));
        const e8Box = Number((e8!.firstElementChild as SVGRectElement).getAttribute('y'));
        expect(e8Box).toBeGreaterThan(e1Box);
    });

    it('renders inner coordinates with inverse-square contrast', () => {
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="white"
                size={400}
                onMove={vi.fn()}
            />,
        );

        const a1 = document.querySelector('[data-square="a1"]');
        expect(a1).toHaveAttribute('data-square-tone', 'cream');
        const fileA = document.querySelector('[data-coord="file"][data-file="a"]');
        const rank1 = document.querySelector('[data-coord="rank"][data-rank="1"]');
        expect(fileA).toHaveAttribute('data-label-tone', 'cream-square');
        expect(fileA).toHaveAttribute('fill', '#8b6344');
        expect(rank1).toHaveAttribute('data-label-tone', 'cream-square');
        expect(rank1).toHaveAttribute('fill', '#8b6344');

        const a2 = document.querySelector('[data-square="a2"]');
        expect(a2).toHaveAttribute('data-square-tone', 'walnut');
        const rank2 = document.querySelector('[data-coord="rank"][data-rank="2"]');
        expect(rank2).toHaveAttribute('data-label-tone', 'walnut-square');
        expect(rank2).toHaveAttribute('fill', '#eddcc4');

        const fileY = Number(fileA?.getAttribute('y'));
        const a1Y = Number((a1!.firstElementChild as SVGRectElement).getAttribute('y'));
        expect(fileY).toBeGreaterThan(a1Y);
        expect(fileY).toBeLessThan(a1Y + 50);
    });

    it('places file labels on the bottom rank when oriented for Black', () => {
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="black"
                size={400}
                onMove={vi.fn()}
            />,
        );

        const fileH = document.querySelector('[data-coord="file"][data-file="h"]');
        const h8 = document.querySelector('[data-square="h8"]');
        const fileY = Number(fileH?.getAttribute('y'));
        const h8Y = Number((h8!.firstElementChild as SVGRectElement).getAttribute('y'));
        expect(fileY).toBeGreaterThan(h8Y);
        expect(fileY).toBeLessThan(h8Y + 50);
    });

    it('calls onMove only for server-listed legal UCIs', () => {
        const onMove = vi.fn();
        const legal_moves: LegalMovesMap = {
            e2: [
                { to: 'e3', uci: 'e2e3' },
                { to: 'e4', uci: 'e2e4' },
            ],
        };

        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={legal_moves}
                human_color="white"
                onMove={onMove}
            />,
        );

        fireEvent.click(document.querySelector('[data-square="e2"]')!);
        fireEvent.click(document.querySelector('[data-square="e4"]')!);
        expect(onMove).toHaveBeenCalledWith('e2e4');

        onMove.mockClear();
        fireEvent.click(document.querySelector('[data-square="e2"]')!);
        fireEvent.click(document.querySelector('[data-square="f4"]')!);
        expect(onMove).not.toHaveBeenCalled();
    });

    it('requests promotion choices when multiple legal UCIs share from/to', () => {
        const onMove = vi.fn();
        const onPromotionRequired = vi.fn();
        const legal_moves: LegalMovesMap = {
            e7: [
                { to: 'e8', uci: 'e7e8q', promotion: 'q' },
                { to: 'e8', uci: 'e7e8n', promotion: 'n' },
            ],
        };
        const fen = '4k3/4P3/8/8/8/8/8/4K3 w - - 0 1';

        render(
            <ChessBoard
                fen={fen}
                legal_moves={legal_moves}
                human_color="white"
                onMove={onMove}
                onPromotionRequired={onPromotionRequired}
            />,
        );

        fireEvent.click(document.querySelector('[data-square="e7"]')!);
        fireEvent.click(document.querySelector('[data-square="e8"]')!);
        expect(onMove).not.toHaveBeenCalled();
        expect(onPromotionRequired).toHaveBeenCalledWith('e7', 'e8', legal_moves.e7);
    });

    it('renders preview label and fen without mutating live props', () => {
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={{}}
                human_color="white"
                previewState={{
                    fen: '8/8/8/8/4P3/8/8/8 b - - 0 1',
                    label: 'Viewing move 1',
                }}
                onMove={vi.fn()}
            />,
        );

        expect(screen.getByText('Viewing move 1')).toBeInTheDocument();
        const e4 = document.querySelector('[data-square="e4"]');
        expect(e4?.querySelector('text')?.textContent).toBe('♙');
    });

    it('highlights check square from props', () => {
        render(
            <ChessBoard
                fen="4k3/6Q1/8/8/8/8/8/4K3 b - - 0 1"
                legal_moves={{}}
                human_color="white"
                check_square="e8"
                onMove={vi.fn()}
            />,
        );

        const e8 = document.querySelector('[data-square="e8"]');
        expect(e8).toHaveAttribute('data-in-check', 'true');
    });

    it('ignores clicks when disabled', () => {
        const onMove = vi.fn();
        const legal_moves: LegalMovesMap = {
            e2: [{ to: 'e4', uci: 'e2e4' }],
        };
        render(
            <ChessBoard
                fen={START_FEN}
                legal_moves={legal_moves}
                human_color="white"
                disabled
                onMove={onMove}
            />,
        );

        fireEvent.click(document.querySelector('[data-square="e2"]')!);
        fireEvent.click(document.querySelector('[data-square="e4"]')!);
        expect(onMove).not.toHaveBeenCalled();
    });
});