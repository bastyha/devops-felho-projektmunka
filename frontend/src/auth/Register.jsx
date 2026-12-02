import { Button, IconButton, TextField } from '@mui/material';
import { NavLink, useNavigate } from 'react-router';
import { useState } from 'react';
import { useUserContext } from '../context/useUserContext';
import FileInput from '../FileInput';
import { changeUser } from '../rest/user';
import UserImage from '../UserImage';
import CloseIcon from '@mui/icons-material/Close';

function Register() {
  const { registerUser, user } = useUserContext();
  const navigate = useNavigate();
  const [errors, setErrors] = useState({});
  const [keepImage, setKeepImage] = useState(true);

  function handleRegister(_errors, wasError, formData) {
    if (formData.get('Password').length < 8) {
      _errors['Password'] = 'Password too short';
      wasError = true;
    }
    if (formData.get('Password') !== formData.get('PasswordAgain')) {
      _errors['PasswordAgain'] = "Passwords don't match!";
      wasError = true;
    }
    if (wasError) {
      setErrors(_errors);
      return;
    }
    return (async () => {
      try {
        const token = await registerUser(formData);
        sessionStorage.setItem('token', token);
        navigate('/');
      } catch (err) {
        if (err.status === 403) {
          setErrors({ CurrentPassword: 'Incorrect password' });
        } else if (err.status != 500) {
          setErrors({ backend: 'This email address is already registered' });
        } else {
          setErrors({
            backend: 'The server run into an error. Please try again later',
          });
        }
      }
    })();
  }

  function handleChange(_errors, wasError, formData) {
    if (formData.get('Password') !== formData.get('PasswordAgain')) {
      _errors['PasswordAgain'] = "Passwords don't match!";
      wasError = true;
    }
    if (formData.get('Password') && formData.get('Password').length < 8) {
      _errors['Password'] = 'Password too short';
      wasError = true;
    }
    if (!formData.get('CurrentPassword')) {
      _errors['CurrentPassword'] = 'Current Password is required!';
      wasError = true;
    }
    formData.set('KeepImage', keepImage);
    if (wasError) {
      setErrors(_errors);
      return;
    }
    return (async () => {
      return await changeUser(formData);
    })();
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setErrors({});
    const formData = new FormData(e.currentTarget);

    const _errors = {};
    let wasError = false;

    formData.set('Name', formData.get('Name').trim());

    if (formData.get('Name').length > 200) {
      _errors['Name'] = 'Name too long';
      wasError = true;
    }
    if (formData.get('Name').length <= 0) {
      _errors['Name'] = 'Name too short';
      wasError = true;
    }

    try {
      let token = null;
      if (!user) {
        token = await handleRegister(_errors, wasError, formData);
      } else {
        token = await handleChange(_errors, wasError, formData);
      }

      if (token) {
        sessionStorage.setItem('token', token);
        return navigate('/');
      }
    } catch (err) {
      if (err.status === 403) {
        setErrors({ CurrentPassword: 'Incorrect password' });
      } else if (err.status != 500) {
        setErrors({ backend: 'This email address is already registered' });
      } else {
        setErrors({
          backend: 'The server run into an error. Please try again later',
        });
      }
    }
  }

  function unpackField(field) {
    return {
      name: field,
      error: !!errors[field],
      helperText: errors[field] ? errors[field] : '',
    };
  }

  return (
    <div className="form-backdrop">
      <form className="form-front" onSubmit={handleSubmit}>
        {user && keepImage && user.Image && (
          <div className="register-image-container">
            <button className="icon" onClick={() => setKeepImage(false)}>
              <CloseIcon />
            </button>
            <UserImage imageContent={user.Image} className="register-image" />
          </div>
        )}
        <TextField
          variant="outlined"
          type="email"
          label="Email"
          required
          {...unpackField('Email')}
          defaultValue={user?.Email}
        />
        <TextField
          variant="outlined"
          label="Name"
          required
          {...unpackField('Name')}
          defaultValue={user?.Name}
        />
        <FileInput name="Image" label={user && 'Upload image or change it'} />
        {!!user && (
          <TextField
            variant="outlined"
            label="Current password"
            type="password"
            {...unpackField('CurrentPassword')}
            required
          />
        )}
        <TextField
          variant="outlined"
          label={user ? 'Password (leave empty to keep current)' : 'Password'}
          type="password"
          name="password"
          {...unpackField('Password')}
          required={!user}
        />
        <TextField
          variant="outlined"
          label={
            user
              ? 'Password again (leave empty to keep current)'
              : 'Password again'
          }
          {...unpackField('PasswordAgain')}
          type="password"
          required={!user}
        />
        {errors['backend'] && <div className="error">{errors['backend']}</div>}
        {user ? (
          <>
            <button type="submit">Change</button>
            <button onClick={() => navigate('/')}>Cancel</button>
          </>
        ) : (
          <>
            <button type="submit">Register</button>
            <NavLink to="/login">Login instead? Click here</NavLink>
          </>
        )}
      </form>
    </div>
  );
}

export default Register;
