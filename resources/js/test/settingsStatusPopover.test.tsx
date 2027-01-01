import SettingsStatusPopover from '@/components/play/SettingsStatusPopover';
import { mockPlayStatus } from '@/test/fixtures/playStatus';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

describe('SettingsStatusPopover', () => {
    it('renders server runtime fields only', () => {
        const status = mockPlayStatus({
            stockfish_path: '/opt/stockfish',
            stockfish_found: false,
            coach_db_path: '/data/coach.db',
            llm_api: 'openai',
            model: 'gpt-test',
        });

        render(
            <SettingsStatusPopover
                open
                status={status}
                onClose={() => undefined}
            />,
        );

        expect(screen.getByTestId('settings-stockfish-path')).toHaveTextContent('/opt/stockfish');
        expect(screen.getByTestId('settings-stockfish-found')).toHaveTextContent('No');
        expect(screen.getByTestId('settings-coach-db')).toHaveTextContent('/data/coach.db');
        expect(screen.getByTestId('settings-llm-api')).toHaveTextContent('openai');
        expect(screen.getByTestId('settings-model')).toHaveTextContent('gpt-test');
    });
});