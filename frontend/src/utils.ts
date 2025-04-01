export const getBackendIP = () => {
    return localStorage.getItem('apiUrl') || 'http://localhost:8080'
  }