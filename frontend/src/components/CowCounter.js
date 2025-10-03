import React, { useState, useEffect } from 'react';
import { getCowCount, increaseCowCount, decreaseCowCount } from '../services/api';
import './CowCounter.css';

function CowCounter() {
  const [count, setCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState('');

  useEffect(() => {
    fetchCount();
  }, []);

  const fetchCount = async () => {
    try {
      setLoading(true);
      const data = await getCowCount();
      setCount(data.count);
    } catch (error) {
      setMessage('개체수를 불러오는데 실패했습니다');
    } finally {
      setLoading(false);
    }
  };

  const handleIncrease = async () => {
    try {
      const data = await increaseCowCount();
      setCount(data.count);
      setMessage('소 개체수가 증가했습니다! 🐄');
      setTimeout(() => setMessage(''), 2000);
    } catch (error) {
      setMessage('증가에 실패했습니다');
    }
  };

  const handleDecrease = async () => {
    try {
      const data = await decreaseCowCount();
      setCount(data.count);
      setMessage('소 개체수가 감소했습니다');
      setTimeout(() => setMessage(''), 2000);
    } catch (error) {
      setMessage('감소에 실패했습니다');
    }
  };

  if (loading) {
    return <div className="loading">로딩 중...</div>;
  }

  return (
    <div className="cow-counter">
      <div className="count-display">
        <h2>현재 소 개체수</h2>
        <div className="count-number">{count}</div>
        <p className="count-label">마리</p>
      </div>

      <div className="button-group">
        <button onClick={handleIncrease} className="btn btn-increase">
          + 증가
        </button>
        <button onClick={handleDecrease} className="btn btn-decrease">
          - 감소
        </button>
      </div>

      {message && (
        <div className="message">{message}</div>
      )}
    </div>
  );
}

export default CowCounter;
