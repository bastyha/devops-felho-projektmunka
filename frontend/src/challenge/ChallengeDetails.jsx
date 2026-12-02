import { useState } from 'react';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import { Button, IconButton, TextField } from '@mui/material';
import { useUserContext } from '../context/useUserContext';
import { deleteChallenge, updateChallenge } from '../rest/challenge';

import 'dayjs/locale/hu';
import dayjs from 'dayjs';
import { MobileDateTimePicker } from '@mui/x-date-pickers/MobileDateTimePicker';
import { LocalizationProvider } from '@mui/x-date-pickers/LocalizationProvider';
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import { useNavigate } from 'react-router';

function ChallengeDetails({ challenge }) {
  const navigate = useNavigate();
  const { user } = useUserContext();
  const [editing, setEditing] = useState(false);

  function handleChangeChallenge(e) {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    formData.set('Title', formData.get('Title').trim());
    formData.set('Description', formData.get('Description').trim());
    formData.set('DueDate', new Date(formData.get('DueDate')).toISOString());
    const formObject = Object.fromEntries(formData);
    (async () => {
      try {
        await updateChallenge(challenge.Id, formObject);
        setEditing(false);
      } catch {
        console.error('Could not update');
      }
    })();
  }

  if (!editing) {
    return (
      <div className="challenge-details">
        <div>
          <h1>{challenge.Title}</h1>
          <div>{challenge.Description}</div>
        </div>
        {user.Admin && (
          <div className="actions">
            <button className="icon" onClick={() => setEditing(true)}>
              <EditIcon />
            </button>
            <button
              className="icon"
              onClick={() => {
                (async () => {
                  await deleteChallenge(challenge.Id);
                })();
                navigate('/');
              }}
            >
              <DeleteIcon />
            </button>
          </div>
        )}
      </div>
    );
  }

  return (
    <form
      className="challenge-details challenge-change"
      onSubmit={handleChangeChallenge}
    >
      <TextField
        label="Title"
        name="Title"
        defaultValue={challenge.Title}
        required
      />
      <LocalizationProvider dateAdapter={AdapterDayjs} adapterLocale="hu">
        <MobileDateTimePicker
          label="Deadline"
          name="DueDate"
          defaultValue={dayjs(challenge.DueDate)}
        />
      </LocalizationProvider>
      <button type="submit">Save</button>
      <button type="button" onClick={() => setEditing(false)}>
        Cancel
      </button>
      <TextField
        label="Description"
        name="Description"
        className="description"
        multiline
        rows={5}
        defaultValue={challenge.Description}
      />
    </form>
  );
}

export default ChallengeDetails;
