import axios from 'axios';
import type { AxiosRequestConfig } from 'axios';
import { message } from 'antd';

const instance = axios.create({
  baseURL: '/',
  timeout: 15000,
});

instance.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

instance.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const errorMessage = error.response?.data?.error || 'Network Error';
    
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      if (window.location.pathname !== '/login') {
        // Session expired, redirect to login
        window.location.href = '/login';
      } else {
        // Login failed (wrong credentials), show error message
        message.error(errorMessage);
      }
    } else if (error.response?.status === 429) {
      // Rate limited
      message.error(errorMessage);
    } else {
      message.error(errorMessage);
    }
    return Promise.reject(error);
  }
);

const request = {
  get: <T = unknown>(url: string, config?: AxiosRequestConfig) => instance.get<T, T>(url, config),
  post: <T = unknown>(url: string, data?: unknown, config?: AxiosRequestConfig) => instance.post<T, T>(url, data, config),
  put: <T = unknown>(url: string, data?: unknown, config?: AxiosRequestConfig) => instance.put<T, T>(url, data, config),
  delete: <T = unknown>(url: string, config?: AxiosRequestConfig) => instance.delete<T, T>(url, config),
};

export default request;
