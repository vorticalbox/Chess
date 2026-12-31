import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import PromotionPicker from '../components/play/PromotionPicker';

describe('PromotionPicker', () => {
    afterEach(() => cleanup());
    const options = [
        { to: 'e8', uci: 'e7e8q', promotion: 'q' },
        { to: 'e8', uci: 'e7e8r', promotion: 'r' },
        { to: 'e8', uci: 'e7e8b', promotion: 'b' },
        { to: 'e8', uci: 'e7e8n', promotion: 'n' },
    ];

    it('renders Queen, Rook, Bishop, Knight choices', () => {
        render(
            <PromotionPicker open from="e7" to="e8" options={options} onSelect={vi.fn()} />,
        );

        expect(screen.getByRole('button', { name: 'Queen' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Rook' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Bishop' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Knight' })).toBeInTheDocument();
    });

    it('returns the chosen UCI', () => {
        const onSelect = vi.fn();
        render(
            <PromotionPicker open from="e7" to="e8" options={options} onSelect={onSelect} />,
        );

        fireEvent.click(screen.getByRole('button', { name: 'Queen' }));
        expect(onSelect).toHaveBeenCalledWith('e7e8q');
    });

    it('renders nothing when closed', () => {
        const { container } = render(
            <PromotionPicker open={false} from="e7" to="e8" options={options} onSelect={vi.fn()} />,
        );
        expect(container).toBeEmptyDOMElement();
    });
});