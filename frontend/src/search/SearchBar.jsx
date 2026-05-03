import {
  Button,
  InputAdornment,
  NativeSelect,
  OutlinedInput,
  TextField,
} from '@mui/material';
import { useState } from 'react';
import SearchIcon from '@mui/icons-material/Search';
import { SEARCH_TYPES } from '../constants';

function Searchbar({ search, defaultSearched, defaultQuery }) {
  const [searched, setSearched] = useState(defaultSearched);
  const [query, setQuery] = useState(defaultQuery);

  function handleSearchedChange(type) {
    if (Object.values(SEARCH_TYPES).includes(type)) {
      setSearched(type);
      return;
    }
  }

  return (
    <div className="searchbar">
      <select value={searched} className="search-select" onChange={() => {}}>
        <option
          onClick={() => handleSearchedChange(SEARCH_TYPES.FORUMS)}
          value={SEARCH_TYPES.FORUMS}
        >
          Forums
        </option>
        <option
          onClick={() => handleSearchedChange(SEARCH_TYPES.DIARIES)}
          value={SEARCH_TYPES.DIARIES}
        >
          Diaries
        </option>
        <option
          onClick={() => handleSearchedChange(SEARCH_TYPES.POSTS)}
          value={SEARCH_TYPES.POSTS}
        >
          Posts
        </option>
        <option
          onClick={() => handleSearchedChange(SEARCH_TYPES.CHALLENGES)}
          value={SEARCH_TYPES.CHALLENGES}
        >
          Challenges
        </option>
      </select>
      <TextField
        label="Search"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={(e) => {
          if (e.code == 'Enter') {
            search(searched, query);
          }
        }}
      />
      <button className="search-button" onClick={() => search(searched, query)}>
        <SearchIcon />
      </button>
    </div>
  );
}

export default Searchbar;
