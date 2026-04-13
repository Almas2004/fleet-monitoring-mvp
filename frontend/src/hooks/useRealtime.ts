import { useEffect, useRef, useState } from "react";
import { WS_URL } from "../api/client";
import type { EventItem, VehicleStatus, WsMessage } from "../types";

interface Options {
  onGPS: (vehicle: VehicleStatus) => void;
  onEvent: (event: EventItem) => void;
}

export function useRealtime({ onGPS, onEvent }: Options) {
  const [connected, setConnected] = useState(false);
  const retryRef = useRef(0);
  const handlersRef = useRef({ onGPS, onEvent });

  useEffect(() => {
    handlersRef.current = { onGPS, onEvent };
  }, [onEvent, onGPS]);

  useEffect(() => {
    let socket: WebSocket | null = null;
    let timer: number | null = null;
    let closedByApp = false;

    const connect = () => {
      socket = new WebSocket(WS_URL);

      socket.onopen = () => {
        retryRef.current = 0;
        setConnected(true);
      };

      socket.onmessage = (event) => {
        const message = JSON.parse(event.data) as WsMessage;
        if (message.type === "gps_update") {
          handlersRef.current.onGPS(message.payload as VehicleStatus);
        }
        if (
          message.type === "event_created" ||
          message.type === "event_updated"
        ) {
          handlersRef.current.onEvent(message.payload as EventItem);
        }
      };

      socket.onclose = () => {
        setConnected(false);
        if (closedByApp) return;
        const delay = Math.min(1000 * 2 ** retryRef.current, 10000);
        retryRef.current += 1;
        timer = window.setTimeout(connect, delay);
      };

      socket.onerror = () => {
        socket?.close();
      };
    };

    connect();

    return () => {
      closedByApp = true;
      setConnected(false);
      if (timer) window.clearTimeout(timer);
      socket?.close();
    };
  }, []);

  return connected;
}
