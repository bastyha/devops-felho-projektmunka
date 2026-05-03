import axios from 'axios';

function newInstance(url) {
  const instance = axios.create({
    baseURL: `/api${url}`,
  });
  instance.interceptors.request.use(function (config) {
    const token = sessionStorage.getItem('token');
    config.headers.Authorization = token
      ? `Bearer ${sessionStorage.getItem('token')}`
      : '';
    return config;
  });
  return instance;
}

export { newInstance };
