import { NavLink } from 'react-router';
import UserImage from '../UserImage';
import CheckIcon from '@mui/icons-material/Check';
import { useUserContext } from '../context/useUserContext';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import { changePost, deletePost } from '../rest/post';
import { solveForum } from '../rest/forum';
import { useState } from 'react';
import PostInput from './PostInput';

function Post({ post, user, ownerId, className = '' }) {
  const { user: currentUser } = useUserContext();
  const postByCurrentUser = currentUser.Id === user.Id;
  const [editing, setEditing] = useState(false);
  const [deleteCurrentImage, setDeleteCurrentImage] = useState(false);

  function handleDelete() {
    deletePost(post.Id);
  }

  function handleSolve() {
    solveForum(post.ForumId, post.Id);
  }
  const postDate = new Date(post.PostDate);

  function handleChange(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('KeepImage', !deleteCurrentImage);
    (async () => {
      try {
        changePost(post.Id, formData);
        setEditing(false);
        setDeleteCurrentImage(false);
        return;
      } catch {
        console.error('Failed to change post');
      }
    })();
  }

  return (
    <div
      className={`post ${postByCurrentUser ? 'flipped' : ''} ${user.Id == ownerId ? 'owner-post' : ''}  ${className} `}
    >
      <div className="user-details">
        <NavLink to={`/users/${user.Id}`}>
          <UserImage imageContent={user.Image} />
          <div className="ellipsis">{user.Name}</div>
        </NavLink>
        {post.Solution && <CheckIcon />}
        <div className="postdate">
          {postDate.getFullYear() < new Date().getFullYear()
            ? Intl.DateTimeFormat('hu-HU', {
                year: 'numeric',
                month: '2-digit',
                day: '2-digit',
                hour: '2-digit',
                minute: '2-digit',
              }).format(postDate)
            : Intl.DateTimeFormat('hu-HU', {
                month: '2-digit',
                day: '2-digit',
                hour: '2-digit',
                minute: '2-digit',
              }).format(postDate)}
        </div>

        <div className="post-actions">
          {post.ForumId && ownerId == currentUser.Id && (
            <button className="icon" onClick={handleSolve}>
              <CheckIcon />
            </button>
          )}
          {postByCurrentUser && (
            <>
              <button
                className="icon"
                onClick={() => setEditing((prev) => !prev)}
              >
                <EditIcon />
              </button>
              <button className="icon" onClick={handleDelete}>
                <DeleteIcon />
              </button>
            </>
          )}
        </div>
      </div>
      <div className="content">
        {!editing ? (
          <>
            {!!post.TextContent && <div>{post.TextContent}</div>}
            {post.ImageContent && (
              <img
                className="post-image"
                src={`data:image/jpeg;base64,${post.ImageContent}`}
                alt="post image"
              />
            )}
          </>
        ) : (
          <form onSubmit={handleChange}>
            <PostInput
              defaultTextValue={post.TextContent}
              defaultImageValue={post.ImageContent && { name: 'UploadedImage' }}
              setDeleteCurrentImage={(v) => setDeleteCurrentImage(v)}
              buttonClassName="alternative"
              inputClassName={user.Id != ownerId ? 'non-owner-input' : ''}
            />
          </form>
        )}
      </div>
    </div>
  );
}

export default Post;
