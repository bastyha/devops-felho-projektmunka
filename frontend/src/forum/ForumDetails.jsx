import { useState } from 'react';
import { useUserContext } from '../context/useUserContext';
import { categories } from '../constants';
import { changeForum, deleteForum } from '../rest/forum';
import { Button, IconButton, NativeSelect, TextField } from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import Post from '../post/Post';
import DeleteIcon from '@mui/icons-material/Delete';
import { NavLink, useNavigate } from 'react-router';
import UserImage from '../UserImage';

function ForumDetails({ forumDetails, owner, solution, users }) {
  const { user } = useUserContext();
  const navigate = useNavigate();
  const [editing, setEditing] = useState(false);

  function handleChangeForum(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('Name', formData.get('Name').trim());
    if (formData.get('Name').length <= 0) {
      return;
    }
    changeForum(forumDetails.Id, formData);
    setEditing(false);
  }

  if (!editing) {
    return (
      <div className="forum-details">
        <div className="forum-main">
          <h1>{forumDetails.Name}</h1>
          <div>{categories[forumDetails.Category]}</div>
        </div>
        <div className="forum-owner">
          <div className="owner-details">
            <NavLink to={`/users/${owner.Id}`}>
              <UserImage className="owner-image" imageContent={owner.Image} />
              <div>{owner.Name}</div>
            </NavLink>
          </div>
          {owner.Id === user.Id && (
            <div className="owner-actions">
              <button className="icon" onClick={() => setEditing(true)}>
                <EditIcon />
              </button>
              <button
                className="icon"
                onClick={() => {
                  (async () => {
                    await deleteForum(forumDetails.Id);
                    navigate('/');
                  })();
                }}
              >
                <DeleteIcon />
              </button>
            </div>
          )}
        </div>
        {solution && (
          <div className="solution">
            <div className="solution-text">Solution:</div>
            <Post
              post={solution}
              ownerId={owner.Id}
              user={users[solution.UserId]}
            />
          </div>
        )}
      </div>
    );
  }
  return (
    <form onSubmit={handleChangeForum} className="forum-changer forum-details">
      <div className="forum-changer-inputs">
        <TextField
          name="Name"
          label="Title of the forum"
          variant="outlined"
          required
          defaultValue={forumDetails.Name}
        />
        <select
          name="Category"
          defaultValue={forumDetails.Category}
          onChange={() => {}}
        >
          {Object.entries(categories).map((k) => {
            return (
              <option key={k[0]} value={k[0]}>
                {k[1]}
              </option>
            );
          })}
        </select>
      </div>
      <div className="forum-changer-buttons">
        <button onClick={() => setEditing(false)}>Cancel</button>
        <button type="submit">Change</button>
      </div>
    </form>
  );
}

export default ForumDetails;
