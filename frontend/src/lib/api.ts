import axios from 'axios';
import type { SearchResponse, AutoCompleteResponse } from '@/types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Intercepteur pour ajouter le request ID
apiClient.interceptors.request.use((config) => {
  config.headers['X-Request-ID'] = crypto.randomUUID();
  return config;
});

export const searchAPI = {
  search: async (query: string, page = 1, size = 10): Promise<SearchResponse> => {
    const { data } = await apiClient.get('/search', {
      params: { q: query, page, size },
    });
    return data;
  },

  autoComplete: async (query: string, limit = 5): Promise<AutoCompleteResponse> => {
    const { data } = await apiClient.get('/suggest', {
      params: { q: query, limit },
    });
    return data;
  },

  getTrending: async () => {
    const { data } = await apiClient.get('/trending');
    return data;
  },
};