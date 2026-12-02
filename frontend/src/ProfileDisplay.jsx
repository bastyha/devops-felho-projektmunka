import UserImage from './UserImage';
import EditIcon from '@mui/icons-material/Edit';
import { IconButton } from '@mui/material';
import { useNavigate } from 'react-router';
import { useUserContext } from './context/useUserContext';

function ProfileDisplay({ user }) {
  const { user: currentUser } = useUserContext();
  const navigate = useNavigate();

  if (!user) {
    return <div>No user</div>;
  }
  return (
    <div className="profile-display">
      <UserImage imageContent={user.Image} className="profile-display-img" />
      <div className="user-props">
        {currentUser.Id == user.Id && (
          <button
            className="icon profile-edit"
            onClick={() => {
              navigate('/users/change');
            }}
          >
            <EditIcon />
          </button>
        )}
        <h1 className="centered">Name</h1>
        <div className="centered">{user.Name}</div>
        <h1 className="centered">Email</h1>
        <div className="centered"> {user.Email}</div>
      </div>
    </div>
  );
}

export default ProfileDisplay;
