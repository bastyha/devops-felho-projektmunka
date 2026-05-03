import { NavLink, useLoaderData } from 'react-router';
import { categories } from '../constants';
import { useEffect, useState } from 'react';
import { TextField } from '@mui/material';

function ContributedForums() {
  const { forums } = useLoaderData();
  const [filtered, setFiltered] = useState(forums);
  const [search, setSearch] = useState('');

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setFiltered(
      forums.filter((item) =>
        item.Name.toLowerCase().includes(search.toLowerCase())
      )
    );
  }, [search, forums]);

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
      <div>
        {filtered.length <= 0 ? (
          <h1 className="not-found">No such forum found</h1>
        ) : (
          <div className="own-line-header own-forum">
            <div>Forum name</div>
            <div>Forum category</div>
          </div>
        )}
        {filtered.map((item) => (
          <NavLink
            to={`/forums/${item.Id}`}
            key={item.Id}
            className="own-line own-forum"
          >
            <div>{item.Name}</div>
            <div>{categories[item.Category]}</div>
          </NavLink>
        ))}
      </div>
    </div>
  );
}

export default ContributedForums;
