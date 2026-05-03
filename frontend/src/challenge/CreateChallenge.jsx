import { MobileDateTimePicker } from '@mui/x-date-pickers/MobileDateTimePicker';
import { LocalizationProvider } from '@mui/x-date-pickers/LocalizationProvider';
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import { Button, FormHelperText, TextField } from '@mui/material';
import { createChallenge } from '../rest/challenge';
import { createSearchParams, useNavigate } from 'react-router';
import { useState } from 'react';
import 'dayjs/locale/hu';

function CreateChallenge() {
  const navigate = useNavigate();
  const [error, setError] = useState();

  function onSubmit(e) {
    e.preventDefault();
    setError();
    const formData = new FormData(e.currentTarget);
    formData.set('Title', formData.get('Title').trim());
    formData.set('Description', formData.get('Description').trim());
    if (formData.get('DueDate') == '') {
      setError('DueDate');
      return;
    }
    try {
      formData.set('DueDate', new Date(formData.get('DueDate')).toISOString());
    } catch {
      setError('DueDate');
      return;
    }
    const formObject = Object.fromEntries(formData);
    (async () => {
      try {
        await createChallenge(formObject);
        navigate({
          pathname: '/search/challenges',
          search: createSearchParams({
            q: formObject.Title,
          }).toString(),
        });
      } catch {
        console.error('Could not update');
      }
    })();
  }
  return (
    <div className="form-backdrop">
      <form className="form-front challenge-form" onSubmit={onSubmit}>
        <TextField label="Title" name="Title" required />
        <TextField label="Description" name="Description" multiline rows={5} />
        <LocalizationProvider dateAdapter={AdapterDayjs} adapterLocale="hu">
          <MobileDateTimePicker label="Deadline" name="DueDate" />
        </LocalizationProvider>
        {error == 'DueDate' && (
          <FormHelperText error>Deadline is required</FormHelperText>
        )}
        <button type="submit" variant="contained">
          Save
        </button>
      </form>
    </div>
  );
}

export default CreateChallenge;
