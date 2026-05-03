import { Button, NativeSelect, TextField } from '@mui/material';
import { categories } from '../constants';
import PostInput from '../post/PostInput';
import { useRef } from 'react';
import { useNavigate } from 'react-router';
import { createForum } from '../rest/forum';

function ForumCreate() {
  const textRef = useRef();
  const navigate = useNavigate();

  function handleSubmit(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('TextContent', formData.get('TextContent').trim());
    formData.set('Name', formData.get('Name').trim());
    if (
      formData.get('TextContent').length <= 0 &&
      formData.get('ImageContent').name.length <= 0
    ) {
      textRef.current.focus();
      return;
    }

    (async () => {
      try {
        const forumId = await createForum(formData);
        navigate(`/forums/${forumId}`);
      } catch {
        console.error('An error occured while creating Forum');
      }
    })();
  }

  return (
    <div className="form-backdrop">
      <form className="form-front forum-form" onSubmit={handleSubmit}>
        <label htmlFor="Name">Title of the forum:</label>
        <TextField name="Name" id="Name" variant="outlined" required />
        <label htmlFor="Category">The goal of this forum:</label>
        <select
          onChange={() => {}}
          id="Category"
          name="Category"
          defaultValue={Object.keys(categories)[0]}
        >
          {Object.entries(categories).map((k) => {
            return (
              <option key={k[0]} value={k[0]}>
                {k[1]}
              </option>
            );
          })}
        </select>
        <div>Make your first post in this forum!</div>
        <PostInput textRef={textRef} hideSend />
        <button type="submit">Create</button>
      </form>
    </div>
  );
}

export default ForumCreate;
