import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080/api';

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
