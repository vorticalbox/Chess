export default function ForkBanner({ activeLabel }: { activeLabel?: string }) {
    return (
        <div
            data-testid="sandbox-fork-banner"
            className="rounded-md border border-indigo-500/50 bg-indigo-500/15 px-3 py-1.5 text-center text-xs font-semibold uppercase tracking-wide text-indigo-200"
        >
            SANDBOX FORK — NOT MAIN GAME
            {activeLabel ? (
                <span className="ml-2 font-normal normal-case text-indigo-300/90">({activeLabel})</span>
            ) : null}
        </div>
    );
}