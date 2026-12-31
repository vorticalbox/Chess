import { describe, expect, it } from 'vitest';
import {
    bottomFileLabels,
    coordinateLabelColor,
    defaultOrientation,
    innerCoordinateLabels,
    isWalnutSquare,
    leftRankLabels,
    squareToVisual,
    visualPointToSquare,
} from '../lib/boardCoords';

describe('boardCoords', () => {
    it('defaults orientation to human color', () => {
        expect(defaultOrientation('white')).toBe('white');
        expect(defaultOrientation('black')).toBe('black');
    });

    it('maps e4 to center under white orientation', () => {
        const pt = squareToVisual('e4', 'white', 80);
        expect(pt).toEqual({ x: 4 * 80, y: 4 * 80 });
    });

    it('flips e4 under black orientation', () => {
        const pt = squareToVisual('e4', 'black', 80);
        expect(pt).toEqual({ x: 3 * 80, y: 3 * 80 });
    });

    it('round-trips pointer coords for white orientation', () => {
        const square = visualPointToSquare(4.5 * 50, 4.5 * 50, 'white', 50, 400);
        expect(square).toBe('e4');
    });

    it('places a8 at the top-left for white orientation', () => {
        expect(squareToVisual('a8', 'white', 64)).toEqual({ x: 0, y: 0 });
    });

    it('places a8 at the bottom-right for black orientation', () => {
        expect(squareToVisual('a8', 'black', 64)).toEqual({ x: 7 * 64, y: 7 * 64 });
    });

    it('labels bottom files and left ranks per orientation', () => {
        expect(bottomFileLabels('white')).toEqual(['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h']);
        expect(bottomFileLabels('black')).toEqual(['h', 'g', 'f', 'e', 'd', 'c', 'b', 'a']);
        expect(leftRankLabels('white')).toEqual(['8', '7', '6', '5', '4', '3', '2', '1']);
        expect(leftRankLabels('black')).toEqual(['1', '2', '3', '4', '5', '6', '7', '8']);
        expect(innerCoordinateLabels('white').fileLabels[0]).toBe('a');
        expect(innerCoordinateLabels('black').rankLabels[0]).toBe('1');
    });

    it('uses inverse contrast for coordinate labels', () => {
        expect(isWalnutSquare(0, 0)).toBe(false);
        expect(coordinateLabelColor('a1')).toBe('#8b6344');
        expect(isWalnutSquare(0, 1)).toBe(true);
        expect(coordinateLabelColor('a2')).toBe('#eddcc4');
    });
});