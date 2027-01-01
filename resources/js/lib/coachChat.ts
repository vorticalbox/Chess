import { coachUIActionKind, visualActionsFromStoredJson } from '@/lib/uiActions';
import type {
    ChatMessage,
    CoachChatEntry,
    CoachOpenForkOrigin,
    CoachRailHintEntry,
    CoachRailPlanCoachEntry,
    GameBranch,
    PlanCoachLevel,
    PlanCoachUIAction,
    SocraticHintUIAction,
    UiAction,
} from '@/types/play';

export function parseUIActionsJson(raw: string): Record<string, unknown> | null {
    if (!raw?.trim()) {
        return null;
    }
    try {
        const parsed = JSON.parse(raw) as unknown;
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
            return parsed as Record<string, unknown>;
        }
    } catch {
        return null;
    }
    return null;
}

export function visualActionsForMessage(msg: ChatMessage): UiAction[] {
    return visualActionsFromStoredJson(msg.ui_actions_json);
}

export function forkOriginFromMessage(msg: ChatMessage): CoachOpenForkOrigin {
    return {
        branch_id: msg.branch_id,
        ply_index: msg.ply_index,
        fen: msg.fen,
    };
}

/** False when the coached branch was deleted (main is always available). */
export function isCoachForkOriginAvailable(
    origin: CoachOpenForkOrigin,
    branches: GameBranch[],
): boolean {
    if (origin.branch_id === 'main') {
        return true;
    }
    return branches.some((b) => b.id === origin.branch_id);
}

export function isLegacyVisualCoachMessage(msg: ChatMessage): boolean {
    if (msg.role !== 'coach') {
        return false;
    }
    const kind = coachUIActionKind(msg.ui_actions_json);
    if (kind === 'plan_chat' || kind === 'plan_coach' || kind === 'socratic_hint') {
        return false;
    }
    return kind === 'legacy_visual' || kind === 'coach_visual';
}

function isPlanCoachAction(obj: Record<string, unknown>): obj is PlanCoachUIAction & Record<string, unknown> {
    return (
        obj.kind === 'plan_coach' &&
        (obj.level === 'nudge' || obj.level === 'pointer' || obj.level === 'answer') &&
        typeof obj.plan_id === 'string'
    );
}

function isSocraticHintAction(obj: Record<string, unknown>): obj is SocraticHintUIAction & Record<string, unknown> {
    return obj.kind === 'socratic_hint' && typeof obj.level === 'number' && typeof obj.reveal === 'boolean';
}

export function sortChatMessages(messages: ChatMessage[]): ChatMessage[] {
    return [...messages].sort((a, b) => {
        if (a.id !== b.id) {
            return a.id - b.id;
        }
        return a.created_at.localeCompare(b.created_at);
    });
}

export function planCoachEntriesFromChat(
    messages: ChatMessage[],
    planId?: string | null,
): CoachRailPlanCoachEntry[] {
    const sorted = sortChatMessages(messages);
    const rows: CoachRailPlanCoachEntry[] = [];
    for (const msg of sorted) {
        const ui = parseUIActionsJson(msg.ui_actions_json);
        if (!ui || !isPlanCoachAction(ui)) {
            continue;
        }
        if (planId != null && ui.plan_id !== planId) {
            continue;
        }
        rows.push({
            source: 'chat',
            id: msg.id,
            plan_id: ui.plan_id,
            level: ui.level,
            content: msg.content,
            fallback: msg.fallback,
            fallback_reason: msg.fallback_reason,
            ...forkOriginFromMessage(msg),
            visual_actions: visualActionsForMessage(msg),
            created_at: msg.created_at,
        });
    }
    return rows;
}

export function hintEntriesFromChat(messages: ChatMessage[]): CoachRailHintEntry[] {
    const sorted = sortChatMessages(messages);
    const rows: CoachRailHintEntry[] = [];
    for (const msg of sorted) {
        const ui = parseUIActionsJson(msg.ui_actions_json);
        if (!ui || !isSocraticHintAction(ui)) {
            continue;
        }
        rows.push({
            source: 'chat',
            id: msg.id,
            level: ui.level,
            reveal: ui.reveal,
            content: msg.content,
            fallback: msg.fallback,
            fallback_reason: msg.fallback_reason,
            ...forkOriginFromMessage(msg),
            visual_actions: visualActionsForMessage(msg),
            created_at: msg.created_at,
        });
    }
    return rows;
}

export function coachLevelLabel(level: PlanCoachLevel): string {
    if (level === 'nudge') {
        return 'Nudge';
    }
    if (level === 'pointer') {
        return 'Pointer';
    }
    return 'Answer';
}

export function isDividerMessage(msg: ChatMessage): boolean {
    return msg.role === 'divider';
}

function isPlanChatCoachMessage(msg: ChatMessage): boolean {
    if (msg.role !== 'coach') {
        return false;
    }
    const ui = parseUIActionsJson(msg.ui_actions_json);
    return ui?.kind === 'plan_chat';
}

/** Chat log rows only — excludes plan_coach and socratic_hint coach messages. */
export function planChatEntriesFromChat(messages: ChatMessage[]): CoachChatEntry[] {
    const sorted = sortChatMessages(messages);
    const rows: CoachChatEntry[] = [];
    for (const msg of sorted) {
        if (msg.role === 'user') {
            rows.push({
                kind: 'user',
                id: msg.id,
                content: msg.content,
                fallback: false,
                fallback_reason: '',
                ...forkOriginFromMessage(msg),
            });
        } else if (isDividerMessage(msg)) {
            rows.push({
                kind: 'divider',
                id: msg.id,
                content: msg.content,
                fallback: false,
                fallback_reason: '',
                ...forkOriginFromMessage(msg),
            });
        } else if (isPlanChatCoachMessage(msg) || isLegacyVisualCoachMessage(msg)) {
            rows.push({
                kind: 'coach',
                id: msg.id,
                content: msg.content,
                fallback: msg.fallback,
                fallback_reason: msg.fallback_reason,
                ...forkOriginFromMessage(msg),
                visual_actions: visualActionsForMessage(msg),
            });
        }
    }
    return rows;
}