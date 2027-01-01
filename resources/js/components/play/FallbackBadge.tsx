export type FallbackBadgeProps = {
    fallback?: boolean | number;
    reason?: string;
};

export default function FallbackBadge({ fallback, reason }: FallbackBadgeProps) {
    const show = fallback === true || fallback === 1;
    if (!show) {
        return null;
    }
    return (
        <span
            data-testid="fallback-badge"
            className="inline-flex items-center rounded-md border border-amber-500/40 bg-amber-500/15 px-2 py-0.5 text-xs font-medium text-amber-400"
        >
            Fallback
            {reason ? `: ${reason}` : ''}
        </span>
    );
}