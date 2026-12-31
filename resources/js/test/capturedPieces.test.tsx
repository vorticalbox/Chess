import CapturedPieces from '@/components/play/CapturedPieces';
import { emptyMaterial } from '@/test/fixtures/playStatus';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

describe('CapturedPieces', () => {
    it('renders server material lists for live view', () => {
        const material = {
            ...emptyMaterial,
            white_captured: ['p'],
            material_delta: 1,
        };
        render(<CapturedPieces material={material} humanColor="white" side="player" />);
        expect(screen.getByTestId('captured-player')).toHaveTextContent('♟');
        expect(screen.getByTestId('material-delta')).toHaveTextContent('+1');
    });

    it('uses preview frame material when provided via prop', () => {
        const previewMaterial = {
            ...emptyMaterial,
            white_captured: ['N'],
            material_delta: -3,
        };
        render(<CapturedPieces material={previewMaterial} humanColor="black" side="opponent" />);
        expect(screen.getByTestId('captured-opponent')).toHaveTextContent('♘');
    });
});