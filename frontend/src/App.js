import React from 'react';
import CowCounter from './components/CowCounter';
import './App.css';

function App() {
  return (
    <div className="App">
      <header className="App-header">
        <h1>🐄 소 개체수 관리 시스템</h1>
      </header>
      <main className="App-main">
        <CowCounter />
      </main>
    </div>
  );
}

export default App;
