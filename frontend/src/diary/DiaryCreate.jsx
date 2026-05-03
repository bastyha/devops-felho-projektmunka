import { Button, NativeSelect, TextField } from '@mui/material';
import PostInput from '../post/PostInput';
import { useRef } from 'react';
import { createDiary } from '../rest/diary';
import { useNavigate } from 'react-router';

function DiaryCreate() {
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
        const diaryId = await createDiary(formData);
        navigate(`/diaries/${diaryId}`);
      } catch {
        console.error('An error occured while creating diary');
      }
    })();
  }

  return (
    <div className="form-backdrop">
      <form className="form-front forum-form" onSubmit={handleSubmit}>
        <label htmlFor="Name">Title of your diary:</label>
        <TextField name="Name" variant="outlined" required />
        <label htmlFor="Priv">Privacy setting:</label>
        <select name="Priv" id="Priv" defaultValue={false} onChange={() => {}}>
          <option value={false}>Public</option>
          <option value={true}>Private</option>
        </select>
        <div>Make your first post in this diary!</div>
        <PostInput textRef={textRef} hideSend />
        <button type="submit">Create</button>
      </form>
    </div>
  );
}

export default DiaryCreate;
