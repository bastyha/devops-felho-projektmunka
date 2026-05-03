import { TextField } from '@mui/material';
import { useEffect, useState } from 'react';
import { NavLink, useLoaderData } from 'react-router';

function Challenges() {
  const { challenges } = useLoaderData();
  const [filtered, setFiltered] = useState(challenges);
  const [search, setSearch] = useState('');

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setFiltered(
      challenges.filter((item) =>
        item.Challenge.Title.toLowerCase().includes(search.toLowerCase())
      )
    );
  }, [search, challenges]);

  function formatDate(date) {
    const dateObj = new Date(date);
    if (dateObj.getFullYear() < new Date().getFullYear()) {
      return Intl.DateTimeFormat('hu-HU', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
      }).format(dateObj);
    }

    return Intl.DateTimeFormat('hu-HU', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    }).format(dateObj);
  }

  return (
    <div>
      <div className="own-search">
        <TextField
          className="search-field"
          label="Search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>
      {filtered.length <= 0 ? (
        <h1 className="not-found">No such challenge found</h1>
      ) : (
        <div className="own-line-header own-challenge">
          <div>Challenge title</div>
          <div>Diary Title</div>
          <div className="centered">Submission date</div>
          <div className="centered">Deadline</div>
          <div className="centered">Score</div>
        </div>
      )}
      <div>
        {filtered.map((item) => (
          <div
            className="own-line own-challenge"
            key={`${item.Challenge.Id}:${item.Diary.Id}`}
          >
            <NavLink
              className="hoverable"
              to={`/challenges/${item.Challenge.Id}`}
            >
              {item.Challenge.Title}
            </NavLink>
            <NavLink className="hoverable" to={`/diaries/${item.Diary.Id}`}>
              {item.Diary.Name}
            </NavLink>
            <span>{formatDate(item.ChallengeDate)}</span>
            <span>{formatDate(item.Challenge.DueDate)}</span>
            <span>{item.Score ?? 'Not scored yet'}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

export default Challenges;
