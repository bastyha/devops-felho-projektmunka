import { TextField } from '@mui/material';
import { useEffect, useState } from 'react';
import { NavLink, useLoaderData } from 'react-router';

function Diaries() {
  const { diaries } = useLoaderData();

  const [filtered, setFiltered] = useState(diaries);
  const [search, setSearch] = useState('');

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setFiltered(
      diaries.filter((item) =>
        item.Name.toLowerCase().includes(search.toLowerCase())
      )
    );
  }, [search, diaries]);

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
        <h1 className="not-found">No such diary found</h1>
      ) : (
        <div className="own-line-header own-forum">
          <div>Diary name</div>
          <div>Diary visibility</div>
        </div>
      )}
      <div>
        {filtered.map((item) => (
          <NavLink
            to={`/diaries/${item.Id}`}
            key={item.Id}
            className="own-line own-forum"
          >
            <div>{item.Name}</div>
            <div>{item.Priv ? 'Private' : 'Public'}</div>
          </NavLink>
        ))}
      </div>
    </div>
  );
}

export default Diaries;
