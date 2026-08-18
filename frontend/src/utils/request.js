// frontend/src/utils/request.js
import axios from 'axios';
import toast from 'react-hot-toast';

const request = axios.create({
  baseURL: 'http://localhost:8080', 
  timeout: 5000, 
});

request.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

request.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

request.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    const errorMessage = error.response?.data?.error || 'Network Error. Please try again later.';
    
    if (error.response?.status !== 401) {
      toast.error(errorMessage);
    } else {
      toast.error('Session expired. Please log in again.');
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);
export default request;