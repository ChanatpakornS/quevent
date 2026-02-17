"use client";

import { Progress } from "@quevent/ui/components/progress";

import type { QueuePhase } from "@/hooks/use-queue";

interface QueueBarProps {
  phase: QueuePhase;
  aheadCount: number;
  totalWaiting: number;
  countdown: number;
  purchaseWindowSecs: number;
}

function computeProgress(
  phase: QueuePhase,
  aheadCount: number,
  totalWaiting: number,
  countdown: number,
  purchaseWindowSecs: number,
): number {
  switch (phase) {
    case "idle":
    case "joining":
      return 0;

    case "waiting": {
      // Progress from 0% to ~80% based on how close the user is to the front
      // When aheadCount is 0, they're next → 80%
      const total = Math.max(totalWaiting, aheadCount + 1);
      const positionProgress = total > 0 ? (1 - aheadCount / total) * 80 : 0;
      return Math.min(80, Math.max(2, positionProgress));
    }

    case "ready": {
      // Progress from 80% to 95% as the countdown timer ticks
      if (purchaseWindowSecs <= 0) return 85;
      const elapsed = purchaseWindowSecs - countdown;
      const timerProgress = (elapsed / purchaseWindowSecs) * 15;
      return 80 + Math.min(15, Math.max(0, timerProgress));
    }

    case "purchasing":
      return 95;

    case "completed":
      return 100;

    case "expired":
    case "cancelled":
    case "out_of_stock":
    case "error":
      return 0;

    default:
      return 0;
  }
}

function getProgressColor(phase: QueuePhase): string {
  switch (phase) {
    case "ready":
      return "[&_[data-slot=progress-indicator]]:bg-emerald-500";
    case "purchasing":
      return "[&_[data-slot=progress-indicator]]:bg-emerald-500 [&_[data-slot=progress-indicator]]:animate-pulse";
    case "completed":
      return "[&_[data-slot=progress-indicator]]:bg-emerald-500";
    case "expired":
    case "error":
      return "[&_[data-slot=progress-indicator]]:bg-destructive";
    case "out_of_stock":
      return "[&_[data-slot=progress-indicator]]:bg-amber-500";
    default:
      return "";
  }
}

export function QueueBar({
  phase,
  aheadCount,
  totalWaiting,
  countdown,
  purchaseWindowSecs,
}: QueueBarProps) {
  const progress = computeProgress(
    phase,
    aheadCount,
    totalWaiting,
    countdown,
    purchaseWindowSecs,
  );
  const colorClass = getProgressColor(phase);

  const showBar =
    phase !== "idle" &&
    phase !== "cancelled" &&
    phase !== "out_of_stock" &&
    phase !== "error";

  if (!showBar) {
    return null;
  }

  return (
    <div className="flex w-full max-w-xl flex-col gap-2">
      <Progress
        value={progress}
        className={`h-2 transition-all duration-500 ${colorClass}`}
      />
      <div className="flex justify-between text-xs text-muted-foreground tabular-nums">
        <span>
          {phase === "waiting" && `Position in queue`}
          {phase === "ready" && "Your turn — complete purchase"}
          {phase === "purchasing" && "Processing..."}
          {phase === "completed" && "Done!"}
          {phase === "expired" && "Expired"}
          {phase === "joining" && "Joining..."}
        </span>
        <span>{Math.round(progress)}%</span>
      </div>
    </div>
  );
}
