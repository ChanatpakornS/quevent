"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import {
  api,
  ApiRequestError,
  type Product,
  type QueueEvent,
  type QueueStats,
  type Reservation,
  type ReservationStatus,
} from "@/lib/api";
import { getSessionId } from "@/lib/session";

export type QueuePhase =
  | "idle"
  | "joining"
  | "waiting"
  | "ready"
  | "purchasing"
  | "completed"
  | "expired"
  | "cancelled"
  | "out_of_stock"
  | "error";

interface UseQueueState {
  phase: QueuePhase;
  reservation: Reservation | null;
  product: Product | null;
  stats: QueueStats | null;
  aheadCount: number;
  countdown: number;
  error: string | null;
  sessionId: string;
  sseConnected: boolean;
}

interface UseQueueActions {
  joinQueue: () => Promise<void>;
  completePurchase: () => Promise<void>;
  cancelReservation: () => Promise<void>;
  reset: () => void;
}

export type UseQueueReturn = UseQueueState & UseQueueActions;

const PRODUCT_ID = "default";

function statusToPhase(status: ReservationStatus): QueuePhase {
  switch (status) {
    case "waiting":
      return "waiting";
    case "ready":
    case "purchasing":
      return "ready";
    case "completed":
      return "completed";
    case "expired":
      return "expired";
    case "cancelled":
      return "cancelled";
    default:
      return "idle";
  }
}

export function useQueue(): UseQueueReturn {
  const [state, setState] = useState<UseQueueState>(() => ({
    phase: "idle",
    reservation: null,
    product: null,
    stats: null,
    aheadCount: 0,
    countdown: 0,
    error: null,
    sessionId: "",
    sseConnected: false,
  }));

  const eventSourceRef = useRef<EventSource | null>(null);
  const countdownIntervalRef = useRef<ReturnType<typeof setInterval> | null>(
    null,
  );
  const sessionIdRef = useRef<string>("");
  const reservationIdRef = useRef<string | null>(null);

  // Initialize session ID on mount (client-side only)
  useEffect(() => {
    const sid = getSessionId();
    sessionIdRef.current = sid;
    setState((prev) => ({ ...prev, sessionId: sid }));
  }, []);

  // Countdown timer logic
  const startCountdown = useCallback((expiresAt: string) => {
    if (countdownIntervalRef.current) {
      clearInterval(countdownIntervalRef.current);
    }

    const updateCountdown = () => {
      const now = Date.now();
      const expiry = new Date(expiresAt).getTime();
      const remaining = Math.max(0, Math.floor((expiry - now) / 1000));

      setState((prev) => {
        if (
          remaining <= 0 &&
          (prev.phase === "ready" || prev.phase === "purchasing")
        ) {
          return { ...prev, countdown: 0, phase: "expired" };
        }
        return { ...prev, countdown: remaining };
      });

      if (remaining <= 0 && countdownIntervalRef.current) {
        clearInterval(countdownIntervalRef.current);
        countdownIntervalRef.current = null;
      }
    };

    updateCountdown();
    countdownIntervalRef.current = setInterval(updateCountdown, 1000);
  }, []);

  const stopCountdown = useCallback(() => {
    if (countdownIntervalRef.current) {
      clearInterval(countdownIntervalRef.current);
      countdownIntervalRef.current = null;
    }
  }, []);

  // Fetch initial data
  useEffect(() => {
    const fetchInitial = async () => {
      try {
        const product = await api.getProduct(PRODUCT_ID);
        const stats = await api.getQueueStats(PRODUCT_ID);
        setState((prev) => ({ ...prev, product, stats }));
      } catch {
        // Product/stats fetch failed, will retry on SSE connect
      }

      // Check if user already has an active reservation
      const sid = sessionIdRef.current;
      if (!sid) return;

      try {
        const existing = await api.getReservationBySession(sid, PRODUCT_ID);
        if (
          existing &&
          !["completed", "expired", "cancelled"].includes(existing.status)
        ) {
          reservationIdRef.current = existing.id;

          const phase = statusToPhase(existing.status);
          let aheadCount = 0;

          try {
            const pos = await api.getPosition(existing.id);
            aheadCount = pos.ahead_count;
          } catch {
            // Position fetch failed
          }

          setState((prev) => ({
            ...prev,
            reservation: existing,
            phase,
            aheadCount,
          }));

          if (
            (existing.status === "ready" || existing.status === "purchasing") &&
            existing.expires_at
          ) {
            startCountdown(existing.expires_at);
          }
        }
      } catch {
        // No existing reservation, stay idle
      }
    };

    // Small delay to ensure session ID is set
    const timer = setTimeout(fetchInitial, 100);
    return () => clearTimeout(timer);
  }, [startCountdown]);

  // SSE connection
  useEffect(() => {
    const connectSSE = () => {
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }

      const es = new EventSource("/api/v1/queue/events");
      eventSourceRef.current = es;

      es.addEventListener("connected", () => {
        setState((prev) => ({ ...prev, sseConnected: true }));
      });

      es.addEventListener("keepalive", () => {
        // Keep-alive received, connection is healthy
      });

      const handleEvent = (event: MessageEvent) => {
        try {
          const data = JSON.parse(event.data) as QueueEvent;
          processEvent(data);
        } catch {
          // Malformed event data
        }
      };

      // Listen for all reservation event types
      es.addEventListener("queue.joined", handleEvent);
      es.addEventListener("queue.position_updated", handleEvent);
      es.addEventListener("reservation.ready", handleEvent);
      es.addEventListener("reservation.expired", handleEvent);
      es.addEventListener("reservation.completed", handleEvent);
      es.addEventListener("reservation.cancelled", handleEvent);
      es.addEventListener("product.updated", handleEvent);
      es.addEventListener("queue.stats_updated", handleEvent);

      // Also listen for legacy message events
      es.addEventListener("message.published", handleEvent);
      es.addEventListener("message.processing", handleEvent);
      es.addEventListener("message.completed", handleEvent);

      es.onerror = () => {
        setState((prev) => ({ ...prev, sseConnected: false }));
        es.close();
        // Reconnect after a short delay
        setTimeout(connectSSE, 3000);
      };
    };

    connectSSE();

    return () => {
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const processEvent = useCallback(
    (event: QueueEvent) => {
      setState((prev) => {
        const next = { ...prev };

        // Update product if present
        if (event.product) {
          next.product = event.product;
        }

        // Update stats if present
        if (event.queue_stats) {
          next.stats = event.queue_stats;
        }

        // Process reservation-specific events for this session
        const reservation = event.reservation;
        const currentResId = reservationIdRef.current;

        if (reservation && currentResId && reservation.id === currentResId) {
          next.reservation = reservation;

          switch (event.type) {
            case "queue.joined":
              next.phase = "waiting";
              next.aheadCount = reservation.position - 1;
              break;

            case "queue.position_updated":
              next.aheadCount = reservation.position - 1;
              if (reservation.status === "waiting") {
                next.phase = "waiting";
              }
              break;

            case "reservation.ready":
              next.phase = "ready";
              next.aheadCount = 0;
              if (reservation.expires_at) {
                startCountdown(reservation.expires_at);
              }
              break;

            case "reservation.expired":
              next.phase = "expired";
              next.aheadCount = 0;
              stopCountdown();
              break;

            case "reservation.completed":
              next.phase = "completed";
              next.aheadCount = 0;
              stopCountdown();
              break;

            case "reservation.cancelled":
              next.phase = "cancelled";
              next.aheadCount = 0;
              stopCountdown();
              break;
          }
        }

        // Check if product is out of stock and user is idle
        if (
          next.product &&
          next.product.remaining_stock <= 0 &&
          next.phase === "idle"
        ) {
          next.phase = "out_of_stock";
        }

        return next;
      });
    },
    [startCountdown, stopCountdown],
  );

  // Actions
  const joinQueue = useCallback(async () => {
    const sid = sessionIdRef.current;
    if (!sid) return;

    setState((prev) => ({ ...prev, phase: "joining", error: null }));

    try {
      const reservation = await api.joinQueue(sid, PRODUCT_ID);
      reservationIdRef.current = reservation.id;

      setState((prev) => ({
        ...prev,
        reservation,
        phase: statusToPhase(reservation.status),
        aheadCount: reservation.position - 1,
        error: null,
      }));

      // If immediately ready (e.g., no queue), start countdown
      if (
        (reservation.status === "ready" ||
          reservation.status === "purchasing") &&
        reservation.expires_at
      ) {
        startCountdown(reservation.expires_at);
      }
    } catch (err) {
      const message =
        err instanceof ApiRequestError
          ? err.message
          : "Failed to join queue. Please try again.";

      const isOutOfStock =
        err instanceof ApiRequestError && err.code === "PRODUCT_OUT_OF_STOCK";

      setState((prev) => ({
        ...prev,
        phase: isOutOfStock ? "out_of_stock" : "error",
        error: message,
      }));
    }
  }, [startCountdown]);

  const completePurchase = useCallback(async () => {
    const sid = sessionIdRef.current;
    const resId = reservationIdRef.current;
    if (!sid || !resId) return;

    setState((prev) => ({ ...prev, phase: "purchasing", error: null }));

    try {
      const reservation = await api.completePurchase(resId, sid);

      stopCountdown();
      setState((prev) => ({
        ...prev,
        reservation,
        phase: "completed",
        countdown: 0,
        error: null,
      }));
    } catch (err) {
      const message =
        err instanceof ApiRequestError
          ? err.message
          : "Failed to complete purchase. Please try again.";

      const isExpired =
        err instanceof ApiRequestError && err.code === "RESERVATION_EXPIRED";

      setState((prev) => ({
        ...prev,
        phase: isExpired ? "expired" : "ready",
        error: isExpired ? null : message,
      }));

      if (isExpired) {
        stopCountdown();
      }
    }
  }, [stopCountdown]);

  const cancelReservation = useCallback(async () => {
    const sid = sessionIdRef.current;
    const resId = reservationIdRef.current;
    if (!sid || !resId) return;

    try {
      const reservation = await api.cancelReservation(resId, sid);

      stopCountdown();
      reservationIdRef.current = null;

      setState((prev) => ({
        ...prev,
        reservation,
        phase: "cancelled",
        countdown: 0,
        aheadCount: 0,
        error: null,
      }));
    } catch (err) {
      const message =
        err instanceof ApiRequestError
          ? err.message
          : "Failed to cancel reservation.";

      setState((prev) => ({
        ...prev,
        error: message,
      }));
    }
  }, [stopCountdown]);

  const reset = useCallback(() => {
    stopCountdown();
    reservationIdRef.current = null;

    setState((prev) => ({
      ...prev,
      phase:
        prev.product && prev.product.remaining_stock <= 0
          ? "out_of_stock"
          : "idle",
      reservation: null,
      aheadCount: 0,
      countdown: 0,
      error: null,
    }));
  }, [stopCountdown]);

  // Cleanup on unmount
  useEffect(() => {
    return () => {
      stopCountdown();
    };
  }, [stopCountdown]);

  return {
    ...state,
    joinQueue,
    completePurchase,
    cancelReservation,
    reset,
  };
}
