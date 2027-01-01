import type { GameBranch, HistoryFrame, PlanBranch } from '@/types/play';

export function normalizeParentBranchId(branch: GameBranch): string {
    return branch.parent_branch_id?.trim() ? branch.parent_branch_id : 'main';
}

/** Playable forks rooted at a global ply on the given parent branch timeline. */
export function forksAtPly(
    branches: GameBranch[],
    parentBranchId: string,
    ply: number,
): GameBranch[] {
    return branches.filter(
        (b) =>
            b.id !== 'main' &&
            normalizeParentBranchId(b) === parentBranchId &&
            b.fork_ply === ply,
    );
}

export function parentBranchIdForFrame(
    history: HistoryFrame[],
    ply: number,
    activeBranchId: string,
    forkPly: number,
): string {
    const frame = history[ply] ?? history.find((f) => f.ply === ply);
    if (frame?.branch_id) {
        return frame.branch_id;
    }
    if (ply <= forkPly) {
        return 'main';
    }
    return activeBranchId;
}

export function plyHasSavedPlan(
    plans: PlanBranch[],
    branchId: string,
    ply: number,
): boolean {
    return plans.some((p) => p.ply_index === ply && p.branch_id === branchId);
}

export function nonMainBranches(branches: GameBranch[]): GameBranch[] {
    return branches.filter((b) => b.id !== 'main');
}