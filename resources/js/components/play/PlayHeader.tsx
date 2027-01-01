import ModelSelector from '@/components/play/ModelSelector';
import SettingsStatusPopover from '@/components/play/SettingsStatusPopover';
import { levelLabel } from '@/lib/playPreview';
import type { LevelOption, PlayStatus } from '@/types/play';
import { useState } from 'react';

export type PlayHeaderProps = {
    status: PlayStatus;
    busy?: boolean;
    evalVisible: boolean;
    audioMuted: boolean;
    onLevelChange: (level: string) => void;
    onModelChange: (model: string) => void;
    onToggleEval: () => void;
    onToggleAudio: () => void;
    onOpenGames: () => void;
};

export default function PlayHeader({
    status,
    busy,
    evalVisible,
    audioMuted,
    onLevelChange,
    onModelChange,
    onToggleEval,
    onToggleAudio,
    onOpenGames,
}: PlayHeaderProps) {
    const [settingsOpen, setSettingsOpen] = useState(false);
    const activeLevel = status.game.level_key;

    return (
        <header className="flex flex-wrap items-center gap-3 border-b border-slate-800 bg-slate-950 px-4 py-3">
            <nav className="flex items-center gap-1 rounded-lg border border-slate-800 p-0.5 text-sm">
                <span
                    className="rounded-md bg-slate-800 px-3 py-1.5 font-medium text-slate-100"
                    aria-current="page"
                >
                    Play
                </span>
                <span
                    className="cursor-not-allowed px-3 py-1.5 text-slate-500"
                    title="Available in a later phase"
                    aria-disabled
                >
                    Learn
                </span>
            </nav>

            <LevelSelect
                levels={status.levels}
                value={activeLevel}
                disabled={busy}
                onChange={onLevelChange}
            />

            <ModelSelector
                model={status.model}
                models={status.models}
                disabled={busy}
                onChange={onModelChange}
            />

            <div className="ml-auto flex flex-wrap items-center gap-2">
                <HeaderToggle testId="toggle-games" label="Games" onClick={onOpenGames} disabled={busy} />
                <HeaderToggle
                    testId="toggle-eval"
                    label={evalVisible ? 'Eval on' : 'Eval off'}
                    onClick={onToggleEval}
                    active={evalVisible}
                />
                <HeaderToggle
                    testId="toggle-audio"
                    label={audioMuted ? 'Muted' : 'Audio'}
                    onClick={onToggleAudio}
                    active={!audioMuted}
                />
                <div className="relative">
                    <HeaderToggle
                        testId="toggle-settings"
                        label="⚙"
                        onClick={() => setSettingsOpen((v) => !v)}
                        ariaExpanded={settingsOpen}
                    />
                    <SettingsStatusPopover
                        open={settingsOpen}
                        status={status}
                        onClose={() => setSettingsOpen(false)}
                    />
                </div>
            </div>
        </header>
    );
}

function LevelSelect({
    levels,
    value,
    disabled,
    onChange,
}: {
    levels: LevelOption[];
    value: string;
    disabled?: boolean;
    onChange: (level: string) => void;
}) {
    return (
        <label className="inline-flex items-center gap-2 text-xs text-slate-400">
            <span className="hidden sm:inline">Level</span>
            <select
                data-testid="level-selector"
                className="rounded-md border border-slate-700 bg-slate-900 px-2 py-1.5 text-sm text-slate-100"
                value={value}
                disabled={disabled}
                onChange={(e) => onChange(e.target.value)}
            >
                {levels.map((lvl) => (
                    <option key={lvl.key} value={lvl.key}>
                        {levelLabel(lvl.key, lvl.label)}
                    </option>
                ))}
            </select>
        </label>
    );
}

function HeaderToggle({
    testId,
    label,
    onClick,
    disabled,
    active,
    ariaExpanded,
}: {
    testId: string;
    label: string;
    onClick: () => void;
    disabled?: boolean;
    active?: boolean;
    ariaExpanded?: boolean;
}) {
    return (
        <button
            type="button"
            data-testid={testId}
            className={`rounded-md border px-2.5 py-1.5 text-xs ${
                active
                    ? 'border-sky-500/50 bg-sky-500/10 text-sky-200'
                    : 'border-slate-700 text-slate-300 hover:bg-slate-800'
            }`}
            onClick={onClick}
            disabled={disabled}
            aria-expanded={ariaExpanded}
        >
            {label}
        </button>
    );
}