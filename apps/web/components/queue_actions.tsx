"use client";

import { Button } from "@quevent/ui/components/button";
import { Spinner } from "@quevent/ui/components/spinner";
import {
    LogOut,
    RefreshCw,
    ShoppingCart,
    Ticket,
    XCircle,
} from "lucide-react";

import type { QueuePhase } from "@/hooks/use-queue";

interface QueueActionsProps {
  phase: QueuePhase;
  onJoin: () => void;
  onComplete: () => void;
  onCancel: () => void;
  onReset: () => void;
}

export function QueueActions({
  phase,
  onJoin,
  onComplete,
  onCancel,
  onReset,
}: QueueActionsProps) {
  return (
    <div className="flex flex-col items-center gap-3 w-full max-w-xs">
      {phase === "idle" && (
        <Button size="lg" className="w-full gap-2" onClick={onJoin}>
          <Ticket className="size-4" />
          Join Queue
        </Button>
      )}

      {phase === "joining" && (
        <Button size="lg" className="w-full gap-2" disabled>
          <Spinner className="size-4" />
          Joining...
        </Button>
      )}

      {phase === "waiting" && (
        <div className="flex w-full flex-col gap-2">
          <Button size="lg" className="w-full" disabled variant="secondary">
            <Spinner className="size-4" />
            Waiting for your turn...
          </Button>
          <Button
            size="default"
            variant="ghost"
            className="w-full gap-2 text-muted-foreground"
            onClick={onCancel}
          >
            <LogOut className="size-4" />
            Leave Queue
          </Button>
        </div>
      )}

      {phase === "ready" && (
        <div className="flex w-full flex-col gap-2">
          <Button
            size="lg"
            className="w-full gap-2 bg-emerald-600 text-white hover:bg-emerald-700 dark:bg-emerald-600 dark:hover:bg-emerald-700"
            onClick={onComplete}
          >
            <ShoppingCart className="size-4" />
            Complete Purchase
          </Button>
          <Button
            size="default"
            variant="ghost"
            className="w-full gap-2 text-muted-foreground"
            onClick={onCancel}
          >
            <XCircle className="size-4" />
            Cancel
          </Button>
        </div>
      )}

      {phase === "purchasing" && (
        <Button
          size="lg"
          className="w-full gap-2 bg-emerald-600 text-white dark:bg-emerald-600"
          disabled
        >
          <Spinner className="size-4" />
          Processing Purchase...
        </Button>
      )}

      {phase === "completed" && (
        <Button
          size="lg"
          variant="outline"
          className="w-full gap-2"
          onClick={onReset}
        >
          <RefreshCw className="size-4" />
          Done
        </Button>
      )}

      {phase === "expired" && (
        <div className="flex w-full flex-col gap-2">
          <Button size="lg" className="w-full gap-2" onClick={onJoin}>
            <Ticket className="size-4" />
            Rejoin Queue
          </Button>
          <Button
            size="default"
            variant="ghost"
            className="w-full gap-2 text-muted-foreground"
            onClick={onReset}
          >
            Go Back
          </Button>
        </div>
      )}

      {phase === "cancelled" && (
        <div className="flex w-full flex-col gap-2">
          <Button size="lg" className="w-full gap-2" onClick={onJoin}>
            <Ticket className="size-4" />
            Rejoin Queue
          </Button>
          <Button
            size="default"
            variant="ghost"
            className="w-full gap-2 text-muted-foreground"
            onClick={onReset}
          >
            Go Back
          </Button>
        </div>
      )}

      {phase === "out_of_stock" && (
        <Button
          size="lg"
          variant="secondary"
          className="w-full gap-2"
          disabled
        >
          Sold Out
        </Button>
      )}

      {phase === "error" && (
        <div className="flex w-full flex-col gap-2">
          <Button size="lg" className="w-full gap-2" onClick={onJoin}>
            <RefreshCw className="size-4" />
            Try Again
          </Button>
          <Button
            size="default"
            variant="ghost"
            className="w-full gap-2 text-muted-foreground"
            onClick={onReset}
          >
            Go Back
          </Button>
        </div>
      )}
    </div>
  );
}
