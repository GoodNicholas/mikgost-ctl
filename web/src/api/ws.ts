import { useAuthStore } from '../stores/authStore';
import api from './client';

type MessageHandler = (data: any) => void;

class WebSocketClient {
  private ws: WebSocket | null = null;
  private handlers: Map<string, MessageHandler[]> = new Map();
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private reconnectDelay = 1000;
  private maxReconnectDelay = 30000;
  private channels: string[] = ['metrics'];
  private wsFailCount = 0;
  private pollingInterval: ReturnType<typeof setInterval> | null = null;

  connect() {
    const token = useAuthStore.getState().accessToken;
    if (!token) return;

    // If WebSocket has failed multiple times, switch to REST polling
    if (this.wsFailCount >= 3) {
      this.startPolling();
      return;
    }

    const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsBase = import.meta.env.DEV ? 'ws://localhost:8443' : `${wsProto}//${window.location.host}`;
    this.ws = new WebSocket(`${wsBase}/ws/metrics?token=${token}`);

    const connectTimeout = setTimeout(() => {
      // If WebSocket hasn't opened in 5 seconds, it's probably blocked (Safari)
      if (this.ws?.readyState !== WebSocket.OPEN) {
        this.ws?.close();
        this.wsFailCount++;
        if (this.wsFailCount >= 3) {
          this.startPolling();
        }
      }
    }, 5000);

    this.ws.onopen = () => {
      clearTimeout(connectTimeout);
      this.reconnectDelay = 1000;
      this.wsFailCount = 0;
  
      this.ws?.send(JSON.stringify({ type: 'subscribe', channels: this.channels }));
    };

    this.ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        const handlers = this.handlers.get(msg.channel) || [];
        handlers.forEach((h) => h(msg.data));
      } catch { /* ignore parse errors */ }
    };

    this.ws.onclose = () => {
      clearTimeout(connectTimeout);
      this.wsFailCount++;
      if (this.wsFailCount >= 3) {
        this.startPolling();
      } else {
        this.scheduleReconnect();
      }
    };

    this.ws.onerror = () => {
      clearTimeout(connectTimeout);
      this.ws?.close();
    };
  }

  private startPolling() {
    if (this.pollingInterval) return;


    const poll = async () => {
      try {
        const data = await api.get('metrics').json<any>();
        const handlers = this.handlers.get('metrics') || [];
        handlers.forEach((h) => h(data));
      } catch { /* ignore polling errors */ }
    };

    // Poll immediately, then every 2 seconds
    poll();
    this.pollingInterval = setInterval(poll, 2000);
  }

  private stopPolling() {
    if (this.pollingInterval) {
      clearInterval(this.pollingInterval);
      this.pollingInterval = null;
    }

  }

  private scheduleReconnect() {
    if (this.reconnectTimer) return;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxReconnectDelay);
      this.connect();
    }, this.reconnectDelay);
  }

  subscribe(channel: string, handler: MessageHandler) {
    if (!this.handlers.has(channel)) {
      this.handlers.set(channel, []);
    }
    this.handlers.get(channel)!.push(handler);

    if (!this.channels.includes(channel)) {
      this.channels.push(channel);
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'subscribe', channels: this.channels }));
      }
    }
  }

  unsubscribe(channel: string, handler: MessageHandler) {
    const handlers = this.handlers.get(channel);
    if (handlers) {
      const idx = handlers.indexOf(handler);
      if (idx !== -1) handlers.splice(idx, 1);
    }
  }

  disconnect() {
    this.stopPolling();
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.ws?.close();
    this.ws = null;
  }
}

export const wsClient = new WebSocketClient();

// useWS — React hook: subscribe to a WebSocket channel while component is mounted.
// handler is called with the `data` field of each incoming message.
import { useEffect } from 'react';

export function useWS(channel: string, handler: MessageHandler) {
  useEffect(() => {
    wsClient.subscribe(channel, handler);
    return () => wsClient.unsubscribe(channel, handler);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [channel]);
}
