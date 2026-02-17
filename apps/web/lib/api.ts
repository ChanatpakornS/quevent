const API_BASE = "/api/v1";

export interface Product {
  id: string;
  name: string;
  total_stock: number;
  remaining_stock: number;
  max_concurrent_buyers: number;
  purchase_window_secs: number;
}

export interface Reservation {
  id: string;
  session_id: string;
  product_id: string;
  position: number;
  status: ReservationStatus;
  joined_at: string;
  ready_at?: string;
  expires_at?: string;
  updated_at: string;
}

export type ReservationStatus =
  | "waiting"
  | "ready"
  | "purchasing"
  | "completed"
  | "expired"
  | "cancelled";

export interface QueueStats {
  total_waiting: number;
  total_ready: number;
  total_completed: number;
  total_expired: number;
  remaining_stock: number;
}

export interface PositionInfo {
  reservation_id: string;
  position: number;
  status: ReservationStatus;
  ahead_count: number;
  expires_at?: string;
  product: Product;
}

export interface QueueEvent {
  type: string;
  message?: unknown;
  reservation?: Reservation;
  product?: Product;
  queue_stats?: QueueStats;
}

export interface ApiError {
  code: string;
  message: string;
}

class ApiClient {
  private async request<T>(
    path: string,
    options?: RequestInit
  ): Promise<T> {
    const res = await fetch(`${API_BASE}${path}`, {
      headers: {
        "Content-Type": "application/json",
      },
      ...options,
    });

    const data = await res.json();

    if (!res.ok) {
      const error = data as ApiError;
      throw new ApiRequestError(
        error.message || "An unexpected error occurred",
        error.code || "UNKNOWN_ERROR",
        res.status
      );
    }

    return data as T;
  }

  async getProduct(productId: string = "default"): Promise<Product> {
    return this.request<Product>(`/product/${productId}`);
  }

  async joinQueue(
    sessionId: string,
    productId: string = "default"
  ): Promise<Reservation> {
    return this.request<Reservation>("/queue/join", {
      method: "POST",
      body: JSON.stringify({
        session_id: sessionId,
        product_id: productId,
      }),
    });
  }

  async getPosition(reservationId: string): Promise<PositionInfo> {
    return this.request<PositionInfo>(`/queue/position/${reservationId}`);
  }

  async completePurchase(
    reservationId: string,
    sessionId: string
  ): Promise<Reservation> {
    return this.request<Reservation>(`/queue/complete/${reservationId}`, {
      method: "POST",
      body: JSON.stringify({
        reservation_id: reservationId,
        session_id: sessionId,
      }),
    });
  }

  async cancelReservation(
    reservationId: string,
    sessionId: string
  ): Promise<Reservation> {
    return this.request<Reservation>(`/queue/cancel/${reservationId}`, {
      method: "POST",
      body: JSON.stringify({
        session_id: sessionId,
      }),
    });
  }

  async getQueueStats(
    productId: string = "default"
  ): Promise<QueueStats> {
    return this.request<QueueStats>(
      `/queue/stats?product_id=${productId}`
    );
  }

  async getReservationBySession(
    sessionId: string,
    productId: string = "default"
  ): Promise<Reservation> {
    return this.request<Reservation>(
      `/queue/reservation?session_id=${encodeURIComponent(sessionId)}&product_id=${encodeURIComponent(productId)}`
    );
  }
}

export class ApiRequestError extends Error {
  constructor(
    message: string,
    public readonly code: string,
    public readonly status: number
  ) {
    super(message);
    this.name = "ApiRequestError";
  }
}

export const api = new ApiClient();
