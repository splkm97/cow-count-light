import axios from 'axios';

// 환경변수에서 백엔드 URL 가져오기
// REACT_APP_BACKEND_URL이 설정되지 않으면 기본값 사용
const API_BASE_URL = process.env.REACT_APP_BACKEND_URL || `http://${window.location.hostname}:8081/api`;

export const getCowCount = async () => {
  const response = await axios.get(`${API_BASE_URL}/count`);
  return response.data.data;
};

export const increaseCowCount = async () => {
  const response = await axios.post(`${API_BASE_URL}/count/increase`);
  return response.data.data;
};

export const decreaseCowCount = async () => {
  const response = await axios.post(`${API_BASE_URL}/count/decrease`);
  return response.data.data;
};

export const increaseCowCountBulk = async () => {
  const response = await axios.post(`${API_BASE_URL}/count/increase-bulk`);
  return response.data.data;
};

export const decreaseCowCountBulk = async () => {
  const response = await axios.post(`${API_BASE_URL}/count/decrease-bulk`);
  return response.data.data;
};
