import EvalBar from '@/components/play/EvalBar';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

describe('EvalBar', () => {
    it('is hidden until toggled on', () => {
        render(<EvalBar visible={false} boardEval={{ cp: 50, terminal: false }} />);
        expect(screen.queryByTestId('eval-bar')).toBeNull();
    });

    it('renders when visible', () => {
        render(<EvalBar visible boardEval={{ cp: 120, terminal: false }} />);
        expect(screen.getByTestId('eval-bar')).toBeInTheDocument();
    });
});