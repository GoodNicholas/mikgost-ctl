import ky from 'ky';
import { useAuthStore } from '../stores/authStore';

const API_BASE = import.meta.env.DEV ? 'http://localhost:8443' : '';

const api = ky.create({
  prefixUrl: `${API_BASE}/api/v1`,
  hooks: {
    beforeRequest: [
      (request) => {
        const token = useAuthStore.getState().accessToken;
        if (token) {
          request.headers.set('Authorization', `Bearer ${token}`);
        }
      },
    ],
    afterResponse: [
      async (_request, _options, response) => {
        if (response.status === 401) {
          const store = useAuthStore.getState();
          if (store.refreshToken) {
            try {
              const data = await ky
                .post(`${API_BASE}/api/v1/auth/refresh`, {
                  json: { refresh_token: store.refreshToken },
                })
                .json<{ access_token: string; refresh_token: string }>();
              store.setTokens(data.access_token, data.refresh_token);
            } catch {
              store.logout();
            }
          } else {
            store.logout();
          }
        }
      },
    ],
  },
});

export default api;
