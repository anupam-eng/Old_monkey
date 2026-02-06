// src/utils/request.js
import axios from "axios";
import { generateRandomString } from "./index";

// APIURL
const BASE_URL = import.meta.env.VITE_IS_DOCKER ? "" : "http://localhost:8080";


// Axios
const instance = axios.create({
  baseURL: BASE_URL, // APIURL
  timeout: 30000, // 
  headers: {
    "Content-Type": "application/json",
    "X-Request-ID": `${generateRandomString(12)}`,
  },
});


instance.interceptors.request.use(
  (config) => {
    // JWT token
    const token = localStorage.getItem('old-monk_token');
    if (token) {
      config.headers["Authorization"] = `Bearer ${token}`;
    }

    // （）
    const selectedTenantId = localStorage.getItem('old-monk_selected_tenant_id');
    const defaultTenantId = localStorage.getItem('old-monk_tenant');
    if (selectedTenantId) {
      try {
        const defaultTenant = defaultTenantId ? JSON.parse(defaultTenantId) : null;
        const defaultId = defaultTenant?.id ? String(defaultTenant.id) : null;
        // IDID，
        if (selectedTenantId !== defaultId) {
          config.headers["X-Tenant-ID"] = selectedTenantId;
        }
      } catch (e) {
        console.error('Failed to parse tenant info', e);
      }
    }

    config.headers["X-Request-ID"] = `${generateRandomString(12)}`;
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Token，token
let isRefreshing = false;
let failedQueue: Array<{ resolve: Function; reject: Function }> = [];
let hasRedirectedOn401 = false;

// 
const processQueue = (error: any, token: string | null = null) => {
  failedQueue.forEach(({ resolve, reject }) => {
    if (error) {
      reject(error);
    } else {
      resolve(token);
    }
  });

  failedQueue = [];
};

instance.interceptors.response.use(
  (response) => {
    // 
    const { status, data } = response;
    if (status === 200 || status === 201) {
      return data;
    } else {
      return Promise.reject(data);
    }
  },
  async (error: any) => {
    const originalRequest = error.config;

    if (!error.response) {
      return Promise.reject({ message: "Network error. Please check your connection." });
    }

    // 401，toast，
    if (error.response.status === 401 && originalRequest?.url?.includes('/auth/login')) {
      const { status, data } = error.response;
      return Promise.reject({ status, message: (typeof data === 'object' ? data?.message : data) || 'Invalid username or password' });
    }

    // 401token，token
    if (error.response.status === 401 && !originalRequest._retry && !originalRequest.url?.includes('/auth/refresh')) {
      if (isRefreshing) {
        // token，
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        }).then(token => {
          originalRequest.headers['Authorization'] = 'Bearer ' + token;
          return instance(originalRequest);
        }).catch(err => {
          return Promise.reject(err);
        });
      }

      originalRequest._retry = true;
      isRefreshing = true;

      const refreshToken = localStorage.getItem('old-monk_refresh_token');

      if (refreshToken) {
        try {
          // refresh token API
          const { refreshToken: refreshTokenAPI } = await import('../api/auth/index');
          const response = await refreshTokenAPI(refreshToken);

          if (response.success && response.data) {
            const { token, refreshToken: newRefreshToken } = response.data;

            // localStoragetoken
            localStorage.setItem('old-monk_token', token);
            localStorage.setItem('old-monk_refresh_token', newRefreshToken);

            // 
            originalRequest.headers['Authorization'] = 'Bearer ' + token;

            // 
            processQueue(null, token);

            return instance(originalRequest);
          } else {
            throw new Error(response.message || 'Failed to refresh token');
          }
        } catch (refreshError) {
          // Refresh failed, clear all tokens and redirect to login
          localStorage.removeItem('old-monk_token');
          localStorage.removeItem('old-monk_refresh_token');
          localStorage.removeItem('old-monk_user');
          localStorage.removeItem('old-monk_tenant');

          processQueue(refreshError, null);

          // Redirect to login
          if (!hasRedirectedOn401 && typeof window !== 'undefined') {
            hasRedirectedOn401 = true;
            window.location.href = '/login';
          }

          return Promise.reject(refreshError);
        } finally {
          isRefreshing = false;
        }
      } else {
        // No refresh token, redirect to login directly
        localStorage.removeItem('old-monk_token');
        localStorage.removeItem('old-monk_user');
        localStorage.removeItem('old-monk_tenant');

        if (!hasRedirectedOn401 && typeof window !== 'undefined') {
          hasRedirectedOn401 = true;
          window.location.href = '/login';
        }

        return Promise.reject({ message: 'Please log in again' });
      }
    }

    // Handle Nginx 413 Request Entity Too Large
    if (error.response.status === 413) {
      return Promise.reject({
        status: 413,
        message: 'File size exceeds limit, please upload a smaller file',
        success: false
      });
    }

    const { status, data } = error.response;
    // HTTP，401
    // : { success: false, error: { code, message, details } }
    //  error.message  message， error?.message 
    const errorMessage = typeof data === 'object' && data?.error?.message
      ? data.error.message
      : (typeof data === 'object' ? data?.message : data);
    return Promise.reject({
      status,
      message: errorMessage,
      ...(typeof data === 'object' ? data : {})
    });
  }
);

export function get<T = any>(url: string) {
  return instance.get<any, T>(url);
}

export async function getDown(url: string): Promise<Blob> {
  const res = await instance.get<Blob>(url, {
    responseType: "blob",
  });
  return res as unknown as Blob;
}

export function postUpload<T = any>(url: string, data = {}, onUploadProgress?: (progressEvent: any) => void) {
  return instance.post<any, T>(url, data, {
    headers: {
      "Content-Type": "multipart/form-data",
      "X-Request-ID": `${generateRandomString(12)}`,
    },
    onUploadProgress,
  });
}

export function postChat<T = any>(url: string, data = {}) {
  return instance.post<any, T>(url, data, {
    headers: {
      "Content-Type": "text/event-stream;charset=utf-8",
      "X-Request-ID": `${generateRandomString(12)}`,
    },
  });
}

export function post<T = any>(url: string, data = {}, config?: any) {
  return instance.post<any, T>(url, data, config);
}

export function put<T = any>(url: string, data = {}) {
  return instance.put<any, T>(url, data);
}

export function del<T = any>(url: string, data?: any) {
  return instance.delete<any, T>(url, { data });
}
