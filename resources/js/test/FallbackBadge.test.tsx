import FallbackBadge from '@/components/play/FallbackBadge';
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

describe('FallbackBadge', () => {
    afterEach(() => cleanup());
    it('shows fallback_reason when fallback is true', () => {
        render(<FallbackBadge fallback reason="offline LLM" />);
        expect(screen.getByTestId('fallback-badge')).toHaveTextContent('offline LLM');
    });

    it('treats numeric 1 as fallback', () => {
        render(<FallbackBadge fallback={1} reason="timeout" />);
        expect(screen.getByTestId('fallback-badge')).toBeInTheDocument();
    });

    it('stays hidden when not fallback', () => {
        render(<FallbackBadge fallback={false} reason="ignored" />);
        expect(screen.queryByTestId('fallback-badge')).toBeNull();
    });
});