"use client";

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@quevent/ui/components/card";

import { ProductInfo } from "@/components/product_info";
import { QueueActions } from "@/components/queue_actions";
import { QueueBar } from "@/components/queue_bar";
import { QueueState } from "@/components/queue_state";
import { useQueue } from "@/hooks/use-queue";

export default function Page() {
  const {
    phase,
    reservation,
    product,
    stats,
    aheadCount,
    countdown,
    sseConnected,
    error,
    joinQueue,
    completePurchase,
    cancelReservation,
    reset,
  } = useQueue();

  return (
    <div className="flex min-h-svh items-center justify-center bg-linear-to-b from-background to-muted/30 p-4">
      <Card className="w-full max-w-xl">
        <CardHeader className="items-center text-center">
          <CardTitle className="text-2xl tracking-tight">Quevent</CardTitle>
          <p className="text-sm text-muted-foreground">
            Fair queue-based product reservation system
          </p>
        </CardHeader>

        <CardContent className="flex flex-col items-center gap-6">
          <ProductInfo product={product} stats={stats} />

          <div className="w-full border-t" />

          <QueueState
            phase={phase}
            aheadCount={aheadCount}
            countdown={countdown}
            position={reservation?.position ?? 0}
            sseConnected={sseConnected}
          />

          <QueueBar
            phase={phase}
            aheadCount={aheadCount}
            totalWaiting={stats?.total_waiting ?? 0}
            countdown={countdown}
            purchaseWindowSecs={product?.purchase_window_secs ?? 120}
          />

          {error && (
            <p className="max-w-xs text-center text-sm text-destructive">
              {error}
            </p>
          )}

          <QueueActions
            phase={phase}
            onJoin={joinQueue}
            onComplete={completePurchase}
            onCancel={cancelReservation}
            onReset={reset}
          />

          {reservation && (
            <p className="text-xs text-muted-foreground tabular-nums">
              Reservation: {reservation.id.slice(0, 8)}…
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
