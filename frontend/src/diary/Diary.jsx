import { useEffect, useRef, useState } from 'react';
import { NavLink, useNavigate, useParams } from 'react-router';
import PostList from '../post/PostList';
import {
  changeDiary,
  createDiaryPost,
  deleteDiary,
  getDiary,
  getDiaryPosts,
} from '../rest/diary';

import PostInput from '../post/PostInput';
import { useUserContext } from '../context/useUserContext';
import { Button, IconButton, NativeSelect, TextField } from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import UserImage from '../UserImage';
import useWebsocket from '../useWebsocket';
import CenteredProgess from '../CenteredProgess';

function Diary() {
  const { user: currentUser } = useUserContext();
  const { diaryId } = useParams();
  const [posts, setPosts] = useState();
  const [editing, setEditing] = useState(false);
  const [diaryDetails, setDiaryDetails] = useState();
  const [user, setUser] = useState();

  const navigate = useNavigate();

  async function setDiaryPosts() {
    if (!diaryId) {
      return;
    }
    try {
      const _posts = await getDiaryPosts(diaryId);
      setPosts(_posts);
    } catch {
      console.error('Failed to fetch posts');
    }
  }

  async function getDiaryDetails() {
    try {
      const { DiaryDetails, User } = await getDiary(diaryId);
      setDiaryDetails(DiaryDetails);
      setUser(User);
    } catch (err) {
      console.error(err);
      navigate('/notfound');
    }
  }

  useWebsocket(diaryId, (event) => {
    (async () => {
      if (event.data == 'POSTS') {
        await setDiaryPosts();
      } else {
        await getDiaryDetails();
      }
    })();
  });

  useEffect(() => {
    (async () => {
      await getDiaryDetails();
    })();
  }, []);

  useEffect(() => {
    (async () => {
      await setDiaryPosts();
    })();
  }, [diaryDetails?.Id]);

  const textRef = useRef();
  const fileRef = useRef();

  function handleSubmit(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('TextContent', formData.get('TextContent').trim());
    if (
      formData.get('TextContent').length <= 0 &&
      formData.get('ImageContent').name.length <= 0
    ) {
      textRef.current.focus();
      return;
    }
    textRef.current.value = '';
    fileRef.current.value = '';
    createDiaryPost(diaryDetails.Id, formData);
  }

  function handleChangeDiary(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);

    formData.set('Name', formData.get('Name').trim());
    if (formData.get('Name').length <= 0) {
      return;
    }
    if (formData.get('Priv') === 'true') {
      if (
        !confirm(
          'Setting a diary private will cancel any challenge participation. Are you sure?'
        )
      ) {
        return;
      }
    }
    changeDiary(diaryDetails.Id, formData);
    setEditing(false);
  }

  function handleDelete() {
    (async () => {
      await deleteDiary(diaryDetails.Id);
      navigate('/');
    })();
  }

  function renderDetails() {
    if (!editing) {
      return (
        <div className="forum-details">
          <div className="forum-main">
            <h1>{diaryDetails.Name}</h1>
            <div>{diaryDetails.Priv ? 'Private' : 'Public'}</div>
          </div>
          <div>
            <div className="owner-details">
              <NavLink to={`/users/${user.Id}`}>
                <UserImage className="owner-image" imageContent={user.Image} />
                <div>{user.Name}</div>
              </NavLink>
            </div>
            {user.Id === currentUser.Id && (
              <div className="owner-actions">
                <button className="icon" onClick={() => setEditing(true)}>
                  <EditIcon />
                </button>
                <button className="icon" onClick={handleDelete}>
                  <DeleteIcon />
                </button>
              </div>
            )}
          </div>
        </div>
      );
    }
    return (
      <form
        onSubmit={handleChangeDiary}
        className="forum-changer forum-details"
      >
        <div className="forum-changer-inputs">
          <TextField
            name="Name"
            label="Title of your diary"
            variant="outlined"
            required
            defaultValue={diaryDetails.Name}
          />
          <select
            name="Priv"
            defaultValue={diaryDetails.Priv}
            onChange={() => {}}
          >
            <option value={false}>Public</option>
            <option value={true}>Private</option>
          </select>
        </div>
        <div className="forum-changer-buttons">
          <button onClick={() => setEditing(false)}>Cancel</button>
          <button type="submit">Change</button>
        </div>
      </form>
    );
  }

  if (!diaryDetails) {
    return <CenteredProgess />;
  }

  return (
    <div className="forum">
      <div className="forum-scrollable">
        {renderDetails()}
        <PostList posts={posts} users={{ [user.Id]: user }} ownerId={user.Id} />
      </div>

      {diaryDetails.UserId == currentUser.Id && (
        <form onSubmit={handleSubmit}>
          <PostInput fileRef={fileRef} textRef={textRef} />
        </form>
      )}
    </div>
  );
}

export default Diary;
