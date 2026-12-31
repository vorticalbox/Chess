import type { PlayStatus } from '@/types/play';
import { useEffect, useRef } from 'react';

export type SettingsStatusPopoverProps = {
    open: boolean;
    status: Pick<
        PlayStatus,
        'stockfish_path' | 'stockfish_found' | 'coach_db_path' | 'llm_api' | 'model'
    >;
    onClose: () => void;
};

function StatusRow({ label, value, testId }: { label: string; value: string; testId: string }) {
    return (
        <div className="mb-2 text-xs">
            <div className="text-slate-500">{label}</div>
            <div data-testid={testId} className="break-all font-mono text-slate-200">
                {value}
            </div>
        </div>
    );
}

export default function SettingsStatusPopover({ open, status, onClose }: SettingsStatusPopoverProps) {
    const panelRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) {
            return;
        }
        const onDoc = (e: MouseEvent) => {
            if (panelRef.current && !panelRef.current.contains(e.target as Node)) {
                onClose();
            }
        };
        document.addEventListener('mousedown', onDoc);
        return () => document.removeEventListener('mousedown', onDoc);
    }, [open, onClose]);

    if (!open) {
        return null;
    }

    return (
        <div className="relative" data-testid="settings-popover">
            <div
                ref={panelRef}
                className="absolute right-0 z-40 mt-2 w-80 rounded-lg border border-slate-800 bg-slate-900 p-3 shadow-xl"
            >
                <h3 className="mb-2 text-sm font-medium text-slate-100">Local status</h3>
                <StatusRow
                    label="Stockfish path"
                    value={status.stockfish_path || '—'}
                    testId="settings-stockfish-path"
                />
                <StatusRow
                    label="Stockfish found"
                    value={status.stockfish_found ? 'Yes' : 'No'}
                    testId="settings-stockfish-found"
                />
                <StatusRow label="Coach DB" value={status.coach_db_path || '—'} testId="settings-coach-db" />
                <StatusRow label="LLM API" value={status.llm_api || '—'} testId="settings-llm-api" />
                <StatusRow label="Model" value={status.model || '—'} testId="settings-model" />
            </div>
        </div>
    );
}