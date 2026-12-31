export type PgnActionsProps = {
    disabled?: boolean;
    onCopy: () => void | Promise<void>;
    onDownload: () => void | Promise<void>;
};

export default function PgnActions({ disabled, onCopy, onDownload }: PgnActionsProps) {
    return (
        <div className="flex gap-2">
            <button
                type="button"
                data-testid="pgn-copy"
                className="rounded-md border border-slate-700 px-2 py-1.5 text-xs text-slate-200 hover:bg-slate-800 disabled:opacity-40"
                disabled={disabled}
                onClick={() => void onCopy()}
            >
                Copy PGN
            </button>
            <button
                type="button"
                data-testid="pgn-download"
                className="rounded-md border border-slate-700 px-2 py-1.5 text-xs text-slate-200 hover:bg-slate-800 disabled:opacity-40"
                disabled={disabled}
                onClick={() => void onDownload()}
            >
                Download
            </button>
        </div>
    );
}