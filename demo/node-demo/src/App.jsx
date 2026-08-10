import { useState } from 'react';
import './App.css';

export default function App() {
  const [count, setCount] = useState(0);

  return (
    <div className="container">
      <div className="card">
        <h1>Splsh React App</h1>
        <p className="subtitle">Real Vite + React SPA running natively via Splsh</p>
        <div className="interactive-area">
          <button onClick={() => setCount((c) => c + 1)}>
            Count is {count}
          </button>
        </div>
      </div>
    </div>
  );
}
