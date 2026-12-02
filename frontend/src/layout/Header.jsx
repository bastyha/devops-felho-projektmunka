import { Button, MenuItem, MenuList, Popover } from '@mui/material';
import { NavLink, useLocation, useNavigate } from 'react-router';
import { useUserContext } from '../context/useUserContext';
import { useState } from 'react';
import AddIcon from '@mui/icons-material/Add';

function Header() {
  const { logOutUser, user } = useUserContext();
  const location = useLocation();
  const navigate = useNavigate();
  const [anchorEl, setAnchorEl] = useState(null);
  const [ownAnchor, setOwnAnchor] = useState(null);

  function handleLogOut() {
    logOutUser();
    navigate('/login');
  }
  function closePopover() {
    setAnchorEl(null);
  }
  const searchRegex = /\/search.*/;

  return (
    <header>
      <div className="navigating">
        <button
          type="button"
          className={
            location.pathname == '/' || location.pathname == `/users/${user.Id}`
              ? 'active-page'
              : ''
          }
          onClick={() => navigate('/')}
        >
          Home
        </button>
        <button onClick={(e) => setOwnAnchor(e.currentTarget)}>
          <div>Own</div>
        </button>
        <button
          type="button"
          className={searchRegex.test(location.pathname) ? 'active-page' : ''}
          onClick={() => navigate('/search/forums')}
        >
          Search
        </button>
        <button
          onClick={(e) => setAnchorEl(e.currentTarget)}
          className="combined"
        >
          <AddIcon viewBox="5 5 14 14" />
          <div>New</div>
        </button>
      </div>
      <div className="buttons">
        <button onClick={handleLogOut}>Logout</button>
      </div>
      <Popover
        open={!!anchorEl}
        onClose={closePopover}
        anchorEl={anchorEl}
        anchorOrigin={{
          vertical: 'bottom',
          horizontal: 'center',
        }}
        transformOrigin={{
          vertical: 'top',
          horizontal: 'center',
        }}
      >
        <MenuList>
          <MenuItem
            onClick={() => {
              navigate('/forums/new');
              closePopover();
            }}
          >
            Forum
          </MenuItem>
          <MenuItem
            onClick={() => {
              navigate('/diaries/new');
              closePopover();
            }}
          >
            Diary
          </MenuItem>
          {user.Admin && (
            <MenuItem onClick={() => navigate('/challenges/new')}>
              Challenge
            </MenuItem>
          )}
        </MenuList>
      </Popover>
      <Popover
        open={!!ownAnchor}
        onClose={() => setOwnAnchor(null)}
        anchorEl={ownAnchor}
        anchorOrigin={{
          vertical: 'bottom',
          horizontal: 'center',
        }}
        transformOrigin={{
          vertical: 'top',
          horizontal: 'center',
        }}
      >
        <MenuList>
          <MenuItem
            onClick={() => {
              navigate(`/users/${user.Id}/diaries`);
              setOwnAnchor(null);
            }}
          >
            Diaries
          </MenuItem>
          <MenuItem
            onClick={() => {
              navigate(`/users/${user.Id}/forums/created`);
              setOwnAnchor(null);
            }}
          >
            Created forums
          </MenuItem>
          <MenuItem
            onClick={() => {
              navigate(`/users/${user.Id}/forums/contributed`);
              setOwnAnchor(null);
            }}
          >
            Contributed forums
          </MenuItem>
          <MenuItem
            onClick={() => {
              navigate(`/users/${user.Id}/challenges`);
              setOwnAnchor(null);
            }}
          >
            Challenges
          </MenuItem>
        </MenuList>
      </Popover>
    </header>
  );
}

export default Header;
