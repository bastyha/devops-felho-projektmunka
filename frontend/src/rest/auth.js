import { newInstance } from "./rest";

const auth = newInstance("/auth");

async function login(email, password) {
  const response = (await auth.post("/login", { email, password })).data;
  return response;
}

async function register(formData) {
  const response = (await auth.post("/register", formData)).data;
  return response;
}

export { login, register };

