import { Button, TextField } from '@mui/material';
import { NavLink, useNavigate } from 'react-router';
import { useState } from 'react';
import { useUserContext } from '../context/useUserContext';

function Login() {
  const { loginUser } = useUserContext();
  const navigate = useNavigate();
  const [error, setError] = useState();

  async function handleSubmit(e) {
    e.preventDefault();
    setError();
    const loginData = Object.fromEntries(new FormData(e.currentTarget));

    try {
      const token = await loginUser(loginData.email, loginData.password);
      if (token) {
        sessionStorage.setItem('token', token);
        navigate('/');
        return;
      }
    } catch (err) {
      if (err.status != 500) {
        setError('Email or password incorrect');
      } else {
        setError('The server run into an error. Please try again later.');
      }
    }
  }

  return (
    <div className="form-backdrop">
      <form className="form-front" onSubmit={handleSubmit}>
        <TextField variant="outlined" label="Email" name="email" required />
        <TextField
          variant="outlined"
          label="Password"
          name="password"
          required
          type="password"
        />
        {error && <div className="error">{error}</div>}
        <button type="submit">Login</button>
        <NavLink to="/register">Register instead? Click here</NavLink>
      </form>
    </div>
  );
}

export default Login;
