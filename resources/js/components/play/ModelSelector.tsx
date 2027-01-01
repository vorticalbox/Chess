export type ModelSelectorProps = {
    model: string;
    models: string[];
    disabled?: boolean;
    onChange: (model: string) => void;
};

export default function ModelSelector({ model, models, disabled, onChange }: ModelSelectorProps) {
    const modelList = models ?? [];
    return (
        <label className="inline-flex items-center gap-2 text-xs text-slate-400">
            <span className="hidden sm:inline">Model</span>
            <select
                data-testid="model-selector"
                className="max-w-[12rem] rounded-md border border-slate-700 bg-slate-900 px-2 py-1.5 text-sm text-slate-100"
                value={model}
                disabled={disabled}
                onChange={(e) => onChange(e.target.value)}
            >
                {(modelList.length ? modelList : [model]).map((m) => (
                    <option key={m} value={m}>
                        {m}
                    </option>
                ))}
            </select>
        </label>
    );
}