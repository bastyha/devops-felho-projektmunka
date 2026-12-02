import { useState } from 'react';
import { login, register } from '../rest/auth';
import { decodeToken } from 'react-jwt';
import { getUser } from '../rest/user';
import UserContext from './user-context';

function UserContextProvider({ children }) {
  const [user, setUser] = useState();

  async function loginUser(email, password) {
    const token = await login(email, password);
    return token;
  }

  async function registerUser(formData) {
    return await register(formData);
  }

  async function logInWithToken(token) {
    const decodedToken = decodeToken(token);
    const fetchedUser = await getUser(decodedToken.id);
    setUser(fetchedUser);
  }

  function logOutUser() {
    setUser();
    sessionStorage.removeItem('token');
  }

  return (
    <UserContext.Provider
      value={{
        user,
        loginUser,
        logOutUser,
        logInWithToken,
        registerUser,
      }}
    >
      {children}
    </UserContext.Provider>
  );
}

export default UserContextProvider;
