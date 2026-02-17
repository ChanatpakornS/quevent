"use client";

import { Badge } from "@quevent/ui/components/badge";
import { Package, ShoppingBag, Users } from "lucide-react";

import type { Product, QueueStats } from "@/lib/api";

interface ProductInfoProps {
  product: Product | null;
  stats: QueueStats | null;
}

function StockIndicator({ remaining, total }: { remaining: number; total: number }) {
  const percentage = total > 0 ? (remaining / total) * 100 : 0;

  let variant: "success" | "warning" | "destructive" = "success";
  if (percentage <= 0) {
    variant = "destructive";
  } else if (percentage <= 20) {
    variant = "warning";
  }

  return (
    <Badge variant={variant} className="gap-1.5 tabular-nums">
      <Package className="size-3" />
      {remaining} / {total} remaining
    </Badge>
  );
}

export function ProductInfo({ product, stats }: ProductInfoProps) {
  if (!product) {
    return (
      <div className="flex flex-col items-center gap-2 py-4">
        <div className="size-8 animate-pulse rounded-full bg-muted" />
        <div className="h-4 w-32 animate-pulse rounded bg-muted" />
      </div>
    );
  }

  return (
    <div className="flex flex-col items-center gap-4">
      <div className="flex items-center gap-3">
        <div className="flex size-12 items-center justify-center rounded-xl bg-primary/10">
          <ShoppingBag className="size-6 text-primary" />
        </div>
        <div className="flex flex-col">
          <h2 className="text-xl font-bold tracking-tight">{product.name}</h2>
          <p className="text-sm text-muted-foreground">
            Limited edition — {product.max_concurrent_buyers} buyers at a time
          </p>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-center gap-2">
        <StockIndicator
          remaining={product.remaining_stock}
          total={product.total_stock}
        />

        {stats && (
          <>
            <Badge variant="secondary" className="gap-1.5 tabular-nums">
              <Users className="size-3" />
              {stats.total_waiting} waiting
            </Badge>

            {stats.total_ready > 0 && (
              <Badge variant="outline" className="gap-1.5 tabular-nums">
                {stats.total_ready} purchasing
              </Badge>
            )}

            {stats.total_completed > 0 && (
              <Badge variant="success" className="gap-1.5 tabular-nums">
                {stats.total_completed} sold
              </Badge>
            )}
          </>
        )}
      </div>

      {product.remaining_stock > 0 && (
        <div className="w-full max-w-xs">
          <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
            <div
              className="h-full rounded-full bg-primary/60 transition-all duration-700 ease-out"
              style={{
                width: `${Math.max(2, (product.remaining_stock / product.total_stock) * 100)}%`,
              }}
            />
          </div>
        </div>
      )}
    </div>
  );
}
