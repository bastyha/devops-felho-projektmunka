import { useEffect } from 'react';

let restart = true;

function startWebsocket(id, onmessage) {
  let ws = new WebSocket(`/ws/ws/${id}`);
  ws.onmessage = (event) => {
    onmessage(event);
  };
  ws.onclose = (event) => {
    console.log('Closed ws');
    console.log(event);
    if (restart) {
      ws = null;
      setTimeout(() => startWebsocket(id, onmessage), 5000);
    }
  };
  return ws;
}

function useWebsocket(id, onmessage) {
  useEffect(() => {
    if (!id) {
      return;
    }
    let ws = startWebsocket(id, onmessage);
    return () => {
      ws.close();
      ws = null;
      restart = false;
    };
  }, [id]);
}

export default useWebsocket;
