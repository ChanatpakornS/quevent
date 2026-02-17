"use client";

import { Badge } from "@quevent/ui/components/badge";
import { Spinner } from "@quevent/ui/components/spinner";
import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  ShoppingBag,
  XCircle,
} from "lucide-react";

import type { QueuePhase } from "@/hooks/use-queue";

interface QueueStateProps {
  phase: QueuePhase;
  aheadCount: number;
  countdown: number;
  position: number;
  sseConnected: boolean;
}

function formatCountdown(seconds: number): string {
  const mins = Math.floor(seconds / 60);
  const secs = seconds % 60;
  return `${mins}:${secs.toString().padStart(2, "0")}`;
}

function ConnectionIndicator({ connected }: { connected: boolean }) {
  return (
    <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
      <span
        className={`inline-block size-2 rounded-full ${
          connected
            ? "bg-emerald-500 shadow-[0_0_6px_rgba(16,185,129,0.6)]"
            : "bg-red-500 shadow-[0_0_6px_rgba(239,68,68,0.6)]"
        }`}
      />
      {connected ? "Live" : "Reconnecting..."}
    </div>
  );
}

export function QueueState({
  phase,
  aheadCount,
  countdown,
  position,
  sseConnected,
}: QueueStateProps) {
  return (
    <div className="flex flex-col items-center gap-3">
      <ConnectionIndicator connected={sseConnected} />

      {phase === "idle" && (
        <div className="flex flex-col items-center gap-2 text-center">
          <ShoppingBag className="size-10 text-muted-foreground" />
          <p className="text-lg text-muted-foreground">
            Join the queue to reserve your spot
          </p>
        </div>
      )}

      {phase === "joining" && (
        <div className="flex items-center gap-3">
          <Spinner className="size-8" />
          <p className="text-lg text-muted-foreground">Joining the queue...</p>
        </div>
      )}

      {phase === "waiting" && (
        <div className="flex flex-col items-center gap-3">
          <div className="flex items-center gap-3">
            <Spinner className="size-8 text-primary" />
            <div className="flex flex-col">
              <p className="text-lg">
                <span className="text-2xl font-bold tabular-nums">
                  {aheadCount}
                </span>{" "}
                {aheadCount === 1 ? "person" : "people"} ahead of you
              </p>
              <p className="text-sm text-muted-foreground">
                Your position:{" "}
                <span className="font-semibold">#{position}</span>
              </p>
            </div>
          </div>
          <Badge variant="secondary" className="gap-1.5">
            <Clock className="size-3" />
            Please wait — we&apos;ll notify you when it&apos;s your turn
          </Badge>
        </div>
      )}

      {phase === "ready" && (
        <div className="flex flex-col items-center gap-3">
          <div className="flex items-center gap-3">
            <div className="relative flex items-center justify-center">
              <span className="absolute size-10 animate-ping rounded-full bg-emerald-500/20" />
              <CheckCircle2 className="relative size-10 text-emerald-500" />
            </div>
            <div className="flex flex-col">
              <p className="text-xl font-bold text-emerald-600 dark:text-emerald-400">
                It&apos;s your turn!
              </p>
              <p className="text-sm text-muted-foreground">
                Complete your purchase before time runs out
              </p>
            </div>
          </div>
          <Badge
            variant={countdown <= 30 ? "destructive" : "warning"}
            className="gap-1.5 text-sm px-3 py-1 tabular-nums"
          >
            <Clock className="size-3.5" />
            {formatCountdown(countdown)} remaining
          </Badge>
        </div>
      )}

      {phase === "purchasing" && (
        <div className="flex items-center gap-3">
          <Spinner className="size-8 text-emerald-500" />
          <p className="text-lg font-semibold text-emerald-600 dark:text-emerald-400">
            Processing your purchase...
          </p>
        </div>
      )}

      {phase === "completed" && (
        <div className="flex flex-col items-center gap-2">
          <CheckCircle2 className="size-12 text-emerald-500" />
          <p className="text-xl font-bold text-emerald-600 dark:text-emerald-400">
            Purchase complete!
          </p>
          <p className="text-sm text-muted-foreground">
            Your reservation has been confirmed.
          </p>
        </div>
      )}

      {phase === "expired" && (
        <div className="flex flex-col items-center gap-2">
          <XCircle className="size-12 text-destructive" />
          <p className="text-xl font-bold text-destructive">Time expired</p>
          <p className="text-sm text-muted-foreground">
            Your reservation window has closed. You can rejoin the queue.
          </p>
        </div>
      )}

      {phase === "cancelled" && (
        <div className="flex flex-col items-center gap-2">
          <XCircle className="size-12 text-muted-foreground" />
          <p className="text-xl font-bold">Reservation cancelled</p>
          <p className="text-sm text-muted-foreground">
            Your spot has been released. You can rejoin the queue anytime.
          </p>
        </div>
      )}

      {phase === "out_of_stock" && (
        <div className="flex flex-col items-center gap-2">
          <AlertTriangle className="size-12 text-amber-500" />
          <p className="text-xl font-bold text-amber-600 dark:text-amber-400">
            Sold out
          </p>
          <p className="text-sm text-muted-foreground">
            This product is no longer available.
          </p>
        </div>
      )}

      {phase === "error" && (
        <div className="flex flex-col items-center gap-2">
          <AlertTriangle className="size-12 text-destructive" />
          <p className="text-xl font-bold text-destructive">
            Something went wrong
          </p>
          <p className="text-sm text-muted-foreground">
            Please try again or refresh the page.
          </p>
        </div>
      )}
    </div>
  );
}
