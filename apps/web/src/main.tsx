import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { StatusPage } from './StatusPage';
import './style.css';

const root = document.getElementById('root');
if (!root) throw new Error('Missing RadishForge root element');

createRoot(root).render(
  <StrictMode>
    <StatusPage />
  </StrictMode>,
);
