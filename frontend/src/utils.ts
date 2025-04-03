export const getBackendIP = () => {
  return localStorage.getItem("apiUrl") || "localhost:8080";
};

export const getUsername = () => {
  return sessionStorage.getItem("username") || null;
};
