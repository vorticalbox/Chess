import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import Welcome from '../pages/Welcome';

describe('Welcome', () => {
    it('renders the starter heading and Laravel Go version', () => {
        render(<Welcome laravelVersion="0.7.0" />);

        expect(screen.getByRole('heading', { name: "Let's get started" })).toBeInTheDocument();
        expect(screen.getByText('Laravel Go v0.7.0')).toBeInTheDocument();
    });
});
